// Package ai provides universal AI client with automatic format detection
package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"MrRSS/internal/utils/httputil"
)

// ClientConfig holds the configuration for the AI client
type ClientConfig struct {
	OnProgress    func(ResponseResult)
	APIKey        string
	Endpoint      string
	Model         string
	SystemPrompt  string
	CustomHeaders string
	Timeout       time.Duration
}

// Client represents a universal AI client that supports multiple API formats
type Client struct {
	config ClientConfig
	client *http.Client
}

// NewClient creates a new universal AI client
func NewClient(config ClientConfig) *Client {
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	httpClient, err := httputil.CreateHTTPClient("", config.Timeout)
	if err != nil {
		httpClient = &http.Client{Timeout: config.Timeout}
	}

	return &Client{
		config: config,
		client: httpClient,
	}
}

// NewClientWithHTTPClient creates a new AI client with a custom HTTP client
func NewClientWithHTTPClient(config ClientConfig, httpClient *http.Client) *Client {
	return &Client{
		config: config,
		client: httpClient,
	}
}

// Request makes an AI request with automatic format detection and fallback
func (c *Client) Request(systemPrompt, userPrompt string) (string, error) {
	return c.RequestContext(context.Background(), systemPrompt, userPrompt)
}

func (c *Client) RequestContext(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	result, err := c.requestPrompt(ctx, systemPrompt, userPrompt)
	if err != nil {
		return "", err
	}
	return result.Content, nil
}

// RequestWithThinking makes an AI request and returns both content and thinking
func (c *Client) RequestWithThinking(systemPrompt, userPrompt string) (ResponseResult, error) {
	return c.requestPrompt(context.Background(), systemPrompt, userPrompt)
}

func (c *Client) requestPrompt(ctx context.Context, systemPrompt, userPrompt string) (ResponseResult, error) {
	config := RequestConfig{
		Model:        c.config.Model,
		SystemPrompt: systemPrompt,
		UserPrompt:   userPrompt,
		Temperature:  0.3,
		MaxTokens:    2048,
	}

	return c.RequestWithConfigContext(ctx, config)
}

// RequestWithMessages makes an AI request using messages format
func (c *Client) RequestWithMessages(messages []map[string]string) (ResponseResult, error) {
	return c.RequestWithMessagesContext(context.Background(), messages)
}

// RequestWithMessagesContext propagates cancellation to the provider request.
func (c *Client) RequestWithMessagesContext(ctx context.Context, messages []map[string]string) (ResponseResult, error) {
	config := RequestConfig{
		Model:       c.config.Model,
		Messages:    messages,
		Temperature: 0.3,
		MaxTokens:   2048,
	}

	return c.RequestWithConfigContext(ctx, config)
}

// RequestWithConfig makes an AI request with full configuration
func (c *Client) RequestWithConfig(config RequestConfig) (ResponseResult, error) {
	return c.RequestWithConfigContext(context.Background(), config)
}

// RequestWithConfigContext makes a cancellable request with full configuration.
func (c *Client) RequestWithConfigContext(ctx context.Context, config RequestConfig) (ResponseResult, error) {
	provider := DetectAPIProvider(c.config.Endpoint)

	// An explicit protocol must preserve its own errors; retrying unrelated
	// formats can hide authentication/rate-limit failures and duplicate requests.
	switch provider {
	case "gemini":
		return c.tryFormat(ctx, NewGeminiHandler(), config)
	case "anthropic":
		return c.tryFormat(ctx, &AnthropicHandler{}, config)
	case "deepseek":
		return c.tryFormat(ctx, &DeepSeekHandler{}, config)
	case "ollama":
		return c.tryFormat(ctx, NewOllamaHandler(), config)
	case "openai":
		return c.tryFormat(ctx, NewOpenAIHandler(), config)
	}

	// Try OpenAI format (most common, good fallback)
	result, err := c.tryFormat(ctx, NewOpenAIHandler(), config)
	if err == nil {
		return result, nil
	}

	if ctx.Err() != nil {
		return ResponseResult{}, ctx.Err()
	}

	// Try other formats as fallback
	if provider != "gemini" {
		result, err = c.tryFormat(ctx, NewGeminiHandler(), config)
		if err == nil {
			return result, nil
		}
	}

	if provider != "ollama" {
		result, err = c.tryFormat(ctx, NewOllamaHandler(), config)
		if err == nil {
			return result, nil
		}
	}

	if ctx.Err() != nil {
		return ResponseResult{}, ctx.Err()
	}

	// All formats failed
	return ResponseResult{}, fmt.Errorf("all API formats failed")
}

// tryFormat attempts to make a request using a specific format handler
func (c *Client) tryFormat(ctx context.Context, handler FormatHandler, config RequestConfig) (ResponseResult, error) {
	if err := ctx.Err(); err != nil {
		return ResponseResult{}, err
	}
	// Build request body
	requestBody, err := handler.BuildRequest(config)
	if err != nil {
		return ResponseResult{}, fmt.Errorf("failed to build request: %w", err)
	}

	provider := DetectAPIProvider(c.config.Endpoint)
	stream := c.config.OnProgress != nil && (provider == "openai" || provider == "deepseek")
	if stream {
		requestBody["stream"] = true
		requestBody["stream_options"] = map[string]bool{"include_usage": true}
	}
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return ResponseResult{}, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Format endpoint
	model := config.Model
	if model == "" {
		model = c.config.Model
	}
	formattedEndpoint := handler.FormatEndpoint(c.config.Endpoint, model)

	// Special handling for Ollama: use /api/chat if messages are provided
	if _, ok := handler.(*OllamaHandler); ok && len(config.Messages) > 0 {
		// Replace /api/generate with /api/chat for message-based requests
		formattedEndpoint = strings.Replace(formattedEndpoint, "/api/generate", "/api/chat", 1)
	}

	// Send request with formatted endpoint and handler
	resp, err := c.sendRequestToEndpointWithHandler(ctx, jsonBody, formattedEndpoint, handler)
	if err != nil {
		return ResponseResult{}, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if stream && resp.StatusCode == http.StatusOK && strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		return c.readChatStream(ctx, resp.Body, config)
	}
	// Validate response
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return ResponseResult{}, fmt.Errorf("failed to read response body: %w", err)
	}
	// Some compatible endpoints reject stream_options or streaming itself.
	// Retry only an explicit parameter rejection, never a partial generation.
	if stream && (resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnprocessableEntity) &&
		bytes.Contains(bytes.ToLower(bodyBytes), []byte("stream")) {
		fallback := *c
		fallback.config.OnProgress = nil
		return fallback.tryFormat(ctx, handler, config)
	}
	if err := handler.ValidateResponse(resp.StatusCode, bodyBytes); err != nil {
		return ResponseResult{}, fmt.Errorf("AI API HTTP %d: %w", resp.StatusCode, err)
	}

	// Parse response
	result, err := handler.ParseResponse(bodyBytes)
	recordProviderUsage(ctx, bodyBytes, config, result, err == nil)
	if err != nil {
		return ResponseResult{}, fmt.Errorf("failed to parse response: %w", err)
	}

	return result, nil
}

// Only commit a completed stream. A broken connection must not save a partial reply.
func (c *Client) readChatStream(ctx context.Context, body io.Reader, config RequestConfig) (ResponseResult, error) {
	// Bound both individual events and the cumulative preview payload.
	scanner := bufio.NewScanner(io.LimitReader(body, 16<<20))
	scanner.Buffer(nil, 1<<20)
	var content, thinking strings.Builder
	result := ResponseResult{FormatUsed: FormatType(DetectAPIProvider(c.config.Endpoint))}
	var usage []byte
	var lastPreview time.Time
	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return ResponseResult{}, err
		}
		line, ok := strings.CutPrefix(scanner.Text(), "data:")
		if !ok {
			continue
		}
		line = strings.TrimSpace(line)
		if line == "[DONE]" {
			recordProviderUsage(ctx, usage, config, result, true)
			return result, nil
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content   string
					Reasoning string `json:"reasoning_content"`
				}
			}
			Usage *json.RawMessage
			Error *json.RawMessage
		}
		if json.Unmarshal([]byte(line), &chunk) != nil || chunk.Error != nil {
			return ResponseResult{}, fmt.Errorf("invalid AI stream response")
		}
		if chunk.Usage != nil {
			usage = []byte(line)
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		delta := chunk.Choices[0].Delta
		if delta.Content == "" && delta.Reasoning == "" {
			continue
		}
		if content.Len()+thinking.Len()+len(delta.Content)+len(delta.Reasoning) > 1<<20 {
			return ResponseResult{}, fmt.Errorf("AI response exceeds preview limit")
		}
		content.WriteString(delta.Content)
		thinking.WriteString(delta.Reasoning)
		result.Content, result.Thinking = content.String(), thinking.String()
		// Each Wails event contains the entire preview. Send the first
		// immediately and coalesce bursts until the final HTTP response.
		if time.Since(lastPreview) >= 50*time.Millisecond {
			c.config.OnProgress(result)
			lastPreview = time.Now()
		}
	}
	if err := scanner.Err(); err != nil {
		return ResponseResult{}, err
	}
	return ResponseResult{}, io.ErrUnexpectedEOF
}

// sendRequestToEndpointWithHandler sends the HTTP request to a specific endpoint with handler-specific headers
func (c *Client) sendRequestToEndpointWithHandler(ctx context.Context, jsonBody []byte, apiURL string, handler FormatHandler) (*http.Response, error) {
	// Validate endpoint URL to prevent SSRF attacks
	parsedURL, err := url.Parse(apiURL)
	if err != nil {
		return nil, fmt.Errorf("invalid API endpoint URL: %w", err)
	}

	// Both HTTP and HTTPS are allowed
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return nil, fmt.Errorf("API endpoint must use HTTP or HTTPS")
	}

	// Check if this is a Gemini endpoint that needs API key in URL
	_, isGeminiEndpoint := handler.(*GeminiHandler)

	// For Gemini API, add API key as URL query parameter instead of Authorization header
	if isGeminiEndpoint && c.config.APIKey != "" {
		// Add or update the 'key' query parameter
		query := parsedURL.Query()
		query.Set("key", c.config.APIKey)
		parsedURL.RawQuery = query.Encode()
		apiURL = parsedURL.String()
	}

	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Check if handler provides custom headers
	type HeaderProvider interface {
		GetRequiredHeaders(apiKey string) map[string]string
	}

	if handler != nil {
		if hp, ok := handler.(HeaderProvider); ok {
			// Use handler-specific headers
			requiredHeaders := hp.GetRequiredHeaders(c.config.APIKey)
			for key, value := range requiredHeaders {
				req.Header.Set(key, value)
			}
		} else {
			// Use default headers
			req.Header.Set("Content-Type", "application/json")
			// For non-Gemini endpoints, use Authorization header
			if !isGeminiEndpoint {
				// Only add Authorization header if API key is provided
				if c.config.APIKey != "" {
					req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
				}
			}
		}
	} else {
		// No handler provided, use default headers
		req.Header.Set("Content-Type", "application/json")
		// For non-Gemini endpoints, use Authorization header
		if !isGeminiEndpoint {
			// Only add Authorization header if API key is provided
			if c.config.APIKey != "" {
				req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
			}
		}
	}

	// Parse and add custom headers if provided
	if c.config.CustomHeaders != "" {
		customHeaders, err := parseCustomHeaders(c.config.CustomHeaders)
		if err != nil {
			return nil, fmt.Errorf("failed to parse custom headers: %w", err)
		}
		// Apply custom headers
		for key, value := range customHeaders {
			req.Header.Set(key, value)
		}
	}

	return c.client.Do(req)
}

// parseCustomHeaders parses the JSON string of custom headers into a map
func parseCustomHeaders(headersJSON string) (map[string]string, error) {
	// Return empty map if headers string is empty
	if headersJSON == "" {
		return make(map[string]string), nil
	}

	var headers map[string]string
	if err := json.Unmarshal([]byte(headersJSON), &headers); err != nil {
		return nil, fmt.Errorf("failed to parse custom headers JSON: %w", err)
	}
	return headers, nil
}

// ExtractThinking extracts thinking content from <thinking> tags (case-insensitive)
func ExtractThinking(content string) string {
	tagVariations := []struct {
		start string
		end   string
	}{
		{"<thinking>", "</thinking>"},
		{"<THINKING>", "</THINKING>"},
		{"<Thinking>", "</Thinking>"},
		{"<think>", "</think>"},
		{"<THINK>", "</THINK>"},
		{"<Think>", "</Think>"},
	}

	for _, tags := range tagVariations {
		startIndex := strings.Index(content, tags.start)
		if startIndex == -1 {
			continue
		}

		endIndex := strings.Index(content[startIndex:], tags.end)
		if endIndex == -1 {
			continue
		}

		// Extract the content between tags (excluding tags themselves)
		thinkingStart := startIndex + len(tags.start)
		thinkingEnd := startIndex + endIndex
		thinking := strings.TrimSpace(content[thinkingStart:thinkingEnd])

		return thinking
	}

	return ""
}

// RemoveThinkingTags removes <thinking> tags and their content from the response (case-insensitive)
func RemoveThinkingTags(content string) string {
	tagVariations := []struct {
		start string
		end   string
	}{
		{"<thinking>", "</thinking>"},
		{"<THINKING>", "</THINKING>"},
		{"<Thinking>", "</Thinking>"},
		{"<think>", "</think>"},
		{"<THINK>", "</THINK>"},
		{"<Think>", "</Think>"},
	}

	result := content
	for _, tags := range tagVariations {
		for {
			startIndex := strings.Index(result, tags.start)
			if startIndex == -1 {
				break
			}

			endIndex := strings.Index(result[startIndex:], tags.end)
			if endIndex == -1 {
				break
			}

			// Remove the entire thinking block including tags
			thinkingEnd := startIndex + endIndex + len(tags.end)
			result = result[:startIndex] + result[thinkingEnd:]
		}
	}

	return strings.TrimSpace(result)
}
