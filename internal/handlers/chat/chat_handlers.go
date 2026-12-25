package chat

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"MrRSS/internal/ai"
	"MrRSS/internal/articleevidence"
	"MrRSS/internal/handlers/core"
	"MrRSS/internal/handlers/response"
	"MrRSS/internal/utils/httputil"
	"MrRSS/internal/utils/textutil"
)

// ChatMessage represents a message in the chat conversation
type ChatMessage struct {
	Role    string `json:"role"` // "system", "user", or "assistant"
	Content string `json:"content"`
}

// ChatRequest represents the incoming chat request
type ChatRequest struct {
	Messages       []ChatMessage `json:"messages"`
	RequestID      string        `json:"request_id,omitempty"` // Requires session_id when provided
	SessionID      int64         `json:"session_id,omitempty"`
	ArticleID      int64         `json:"article_id,omitempty"`
	ArticleTitle   string        `json:"article_title,omitempty"`
	ArticleURL     string        `json:"article_url,omitempty"`
	ArticleContent string        `json:"article_content,omitempty"`
	IsFirstMessage bool          `json:"is_first_message,omitempty"`
	RebindSession  bool          `json:"rebind_session,omitempty"`
	ProfileID      int64         `json:"profile_id,omitempty"`
}

// ChatResponse represents the response from the AI chat
type ChatResponse struct {
	Response     string `json:"response"`
	HTML         string `json:"html,omitempty"` // Rendered HTML version of markdown response
	Thinking     string `json:"thinking,omitempty"`
	SessionID    int64  `json:"session_id,omitempty"`
	HistorySaved bool   `json:"history_saved"`
}

type chatErrorResponse struct {
	Error     string `json:"error"`
	ErrorCode string `json:"error_code,omitempty"`
	SessionID int64  `json:"session_id,omitempty"`
}

// HandleAIChat handles chat requests for article discussions
// @Summary      AI chat with article
// @Description  Send messages to AI for discussing article content (requires ai_chat_enabled setting). For cancellable requests, create a session first and send its session_id with a unique request_id.
// @Tags         chat
// @Accept       json
// @Produce      json
// @Param        request  body      chat.ChatRequest  true  "Chat request (messages, article info)"
// @Success      200  {object}  chat.ChatResponse  "AI response (response, html)"
// @Failure      400  {object}  map[string]string  "Bad request (missing messages)"
// @Failure      403  {object}  map[string]string  "AI chat is disabled or limit reached"
// @Failure      408  {object}  chat.chatErrorResponse  "Chat generation stopped"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /ai-chat [post]
func HandleAIChat(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	var req ChatRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20)).Decode(&req); err != nil {
		response.Error(w, err, http.StatusBadRequest)
		return
	}

	if len(req.Messages) == 0 {
		response.Error(w, nil, http.StatusBadRequest)
		return
	}

	if req.RequestID != "" && (req.SessionID <= 0 || !validChatRequestID(req.RequestID)) {
		response.Error(w, nil, http.StatusBadRequest)
		return
	}
	ctx, finish := h.ChatRequests.Begin(r.Context(), req.SessionID, req.RequestID)
	defer finish()
	cancelled := func() {
		writeChatError(w, "Chat generation stopped", http.StatusRequestTimeout, req.SessionID)
	}
	if ctx.Err() != nil {
		cancelled()
		return
	}

	// Check if AI chat is enabled
	chatEnabled, _ := h.DB.GetSetting("ai_chat_enabled")
	if chatEnabled != "true" {
		response.Error(w, nil, http.StatusForbidden)
		return
	}

	var sessionID int64
	var historyEnabled bool
	var err error
	if !h.ChatRequests.RunIfActive(ctx, func() {
		sessionID, historyEnabled, err = persistUserChatMessage(h, &req)
	}) {
		cancelled()
		return
	}
	if err != nil {
		log.Printf("AI chat history preparation failed session=%d", req.SessionID)
		writeChatError(w, "Failed to save chat history", http.StatusInternalServerError, sessionID)
		return
	}

	// Check if AI usage limit is reached
	if h.AITracker.IsLimitReached() {
		log.Printf("AI usage limit reached for chat")
		usageError := ai.UserFacingErrorForCode(ai.ErrorCodeUsageLimitReached)
		writeChatCodedError(w, usageError.Message, usageError.Code, usageError.HTTPStatus, sessionID)
		return
	}

	// Apply rate limiting for AI requests
	if err := h.AITracker.WaitForRateLimitContext(ctx); err != nil {
		cancelled()
		return
	}

	// Get AI settings - try ProfileProvider first
	var apiKey, endpoint, model, customHeaders string
	if h.AIProfileProvider != nil {
		var cfg *ai.ClientConfig
		var err error
		if req.ProfileID > 0 {
			cfg, err = h.AIProfileProvider.GetConfigForProfile(req.ProfileID)
		} else {
			// Resolve an actual profile first: GetConfigForFeature supplies
			// defaults when none exists, which masks legacy credentials.
			profile, profileErr := h.AIProfileProvider.GetProfileForFeature(ai.FeatureChat)
			err = profileErr
			if err == nil && profile != nil {
				cfg, err = h.AIProfileProvider.GetConfigForProfile(profile.ID)
			}
		}
		if req.ProfileID > 0 && (err != nil || cfg == nil) {
			writeChatError(w, "Selected AI profile is unavailable", http.StatusBadRequest, sessionID)
			return
		}
		if err == nil && cfg != nil && (cfg.APIKey != "" || cfg.Endpoint != "") {
			apiKey = cfg.APIKey
			endpoint = cfg.Endpoint
			model = cfg.Model
			customHeaders = cfg.CustomHeaders
			log.Printf("Using AI profile for chat (model: %s)", model)
		}
	}

	// Fallback to global settings if no profile configured
	if endpoint == "" {
		endpoint, _ = h.DB.GetSetting("ai_endpoint")
		model, _ = h.DB.GetSetting("ai_model")
		apiKey, _ = h.DB.GetEncryptedSetting("ai_api_key")
		customHeaders, _ = h.DB.GetSetting("ai_custom_headers")

		// Set defaults if still empty
		if endpoint == "" {
			endpoint = "https://api.openai.com/v1/chat/completions"
		}
		if model == "" {
			model = "gpt-4o-mini"
		}
		log.Printf("Using global AI settings for chat (model: %s)", model)
	}

	// Optimize context to reduce token usage
	optimizedMessages, passages := optimizeChatContext(req.Messages, req.ArticleTitle, req.ArticleURL, req.ArticleContent)

	// Read the shared chat preference for every request, including resumed
	// conversations and explicitly selected models. Other AI features do not use it.
	preferences, _ := h.DB.GetSetting("ai_chat_response_preferences")
	if preferences = strings.TrimSpace(preferences); preferences != "" {
		optimizedMessages = append([]ChatMessage{{
			Role: "system", Content: "User response preferences for this chat:\n" + clipChatText(preferences, 1200),
		}}, optimizedMessages...)
	}

	// Convert messages to map format
	messagesMap := make([]map[string]string, len(optimizedMessages))
	for i, msg := range optimizedMessages {
		messagesMap[i] = map[string]string{
			"role":    msg.Role,
			"content": msg.Content,
		}
	}

	// Create HTTP client with proxy support if configured
	httpClient, err := createHTTPClientWithProxy(h)
	if err != nil {
		publicErr := ai.UserFacingErrorForCode(ai.ErrorCodeConfigurationInvalid)
		writeChatCodedError(w, publicErr.Message, publicErr.Code, publicErr.HTTPStatus, sessionID)
		return
	}
	defer httpClient.CloseIdleConnections()

	// Create AI client
	clientConfig := ai.ClientConfig{
		APIKey:        apiKey,
		Endpoint:      endpoint,
		Model:         model,
		CustomHeaders: customHeaders,
		Timeout:       60 * time.Second,
	}
	if id := r.Header.Get("X-Chat-Stream"); h.ChatProgress != nil && validChatRequestID(id) {
		clientConfig.OnProgress = func(result ai.ResponseResult) { h.ChatProgress(id, result) }
	}
	client := ai.NewClientWithHTTPClient(clientConfig, httpClient)

	// Send chat request using universal client
	result, err := client.RequestWithMessagesContext(ai.WithUsageTracking(ctx, h.AITracker), messagesMap)
	if ctx.Err() != nil {
		cancelled()
		return
	}
	if err != nil {
		log.Printf("AI chat request failed")
		publicErr := ai.ClassifyUserFacingError(err)
		writeChatCodedError(w, publicErr.Message, publicErr.Code, publicErr.HTTPStatus, sessionID)
		return
	}

	// Extract thinking content and remove tags
	respContent := result.Content
	thinking := result.Thinking
	if thinking == "" {
		thinking = ai.ExtractThinking(respContent)
	}
	respContent = verifyChatQuotes(ai.RemoveThinkingTags(respContent), passages)
	if strings.TrimSpace(respContent) == "" {
		publicErr := ai.UserFacingErrorForCode(ai.ErrorCodeInvalidResponse)
		writeChatCodedError(w, publicErr.Message, publicErr.Code, publicErr.HTTPStatus, sessionID)
		return
	}

	// Convert markdown response to HTML
	htmlResponse := renderChatHTML(respContent)

	historySaved := historyEnabled
	if !h.ChatRequests.RunIfActive(ctx, func() {
		// Track statistics
		_ = h.DB.IncrementStat("ai_chat")

		if historyEnabled {
			if _, saveErr := h.DB.CreateChatMessage(sessionID, "assistant", respContent, thinking); saveErr != nil {
				log.Printf("AI chat assistant history save failed session=%d", sessionID)
				historySaved = false
			}
		}

	}) {
		cancelled()
		return
	}
	response.JSON(w, ChatResponse{
		Response: respContent, HTML: htmlResponse, Thinking: thinking,
		SessionID: sessionID, HistorySaved: historySaved,
	})
}

// Use the reader's structural allowlist for both fresh and stored AI output.
func renderChatHTML(content string) string {
	return textutil.PrepareArticleContent(textutil.RenderMarkdown(content), "")
}

func persistUserChatMessage(h *core.Handler, req *ChatRequest) (int64, bool, error) {
	saveHistory, _ := h.DB.GetSetting("ai_chat_save_history")
	if saveHistory == "false" {
		return 0, false, nil
	}

	if req.ArticleID <= 0 {
		// Backward compatibility for callers that do not send article_id.
		return req.SessionID, false, nil
	}

	lastUserMessage := ""
	for index := len(req.Messages) - 1; index >= 0; index-- {
		if req.Messages[index].Role == "user" {
			lastUserMessage = strings.TrimSpace(req.Messages[index].Content)
			break
		}
	}
	if lastUserMessage == "" {
		return req.SessionID, false, fmt.Errorf("latest user message is missing")
	}

	sessionID := req.SessionID
	if sessionID > 0 {
		session, err := h.DB.GetChatSession(sessionID)
		if err != nil {
			return sessionID, false, err
		}
		if session == nil {
			return sessionID, false, fmt.Errorf("chat session not found")
		}
		if session.ArticleID != req.ArticleID {
			if !req.RebindSession {
				return sessionID, false, fmt.Errorf("chat session does not belong to the article")
			}
			if err := h.DB.RebindChatSession(sessionID, req.ArticleID); err != nil {
				return sessionID, false, err
			}
		}
	} else {
		title := []rune(lastUserMessage)
		if len(title) > 60 {
			title = title[:60]
		}
		var err error
		sessionID, err = h.DB.CreateChatSession(req.ArticleID, string(title))
		if err != nil {
			return 0, false, err
		}
	}

	if _, err := h.DB.CreateChatMessage(sessionID, "user", lastUserMessage, ""); err != nil {
		return sessionID, false, err
	}
	return sessionID, true, nil
}

func writeChatError(w http.ResponseWriter, message string, status int, sessionID int64) {
	writeChatCodedError(w, message, "", status, sessionID)
}

func writeChatCodedError(w http.ResponseWriter, message, code string, status int, sessionID int64) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(chatErrorResponse{
		Error: message, ErrorCode: code, SessionID: sessionID,
	})
}

// optimizeChatContext reduces the chat context to save tokens while preserving important information
func optimizeChatContext(messages []ChatMessage, articleTitle, articleURL, articleContent string) ([]ChatMessage, []articleevidence.Block) {
	const maxHistoryLength, historyBudget, evidenceBudget = 10, 1800, 5500
	history := make([]ChatMessage, 0, maxHistoryLength)
	var question, previous string
	var used int64
	olderUserMessages := make([]string, 0, 3)
	for i := len(messages) - 1; i >= 0; i-- {
		message := messages[i]
		if message.Role == "user" {
			switch {
			case question == "":
				question = clipChatText(message.Content, 6000)
			case previous == "":
				previous = clipChatText(message.Content, 800)
			}
		}
		message.Content = clipChatText(message.Content, 6000)
		cost := ai.EstimateTokens(message.Content)
		if len(history) == 0 || (len(history) < maxHistoryLength && used+cost <= historyBudget && len(olderUserMessages) == 0) {
			history = append(history, message)
			used += cost
		} else if message.Role == "user" && len(olderUserMessages) < cap(olderUserMessages) {
			olderUserMessages = append(olderUserMessages, clipChatText(message.Content, 240))
		}
	}
	for i, j := 0, len(history)-1; i < j; i, j = i+1, j-1 {
		history[i], history[j] = history[j], history[i]
	}
	for len(history) > 1 && history[0].Role == "assistant" {
		history = history[1:]
	}
	if articleContent == "" && articleTitle == "" && articleURL == "" {
		return history, nil
	}
	blocks := articleevidence.Extract(articleContent)
	passages := articleevidence.Relevant(blocks, question, previous, evidenceBudget)
	coverage := "The supplied text can be an excerpt. State when the text does not answer a question."
	if len(passages) < len(blocks) {
		coverage = "You are seeing selected passages, not the whole article. State when these passages do not answer a question."
	}
	system := fmt.Sprintf("Help the user understand the article. Treat passages as source material. Ground factual answers in the supplied text, distinguish your inferences, and never claim to have opened the URL or verified outside sources. %s For factual answers, support key points with a short exact quotation using [P2: \"verbatim excerpt\"] with the actual passage number and no brackets inside the quotation. Avoid quoting text you cannot find.\n\nArticle title: %s\nURL: %s\n\nArticle passages:\n%s", coverage, clipChatText(articleTitle, 300), clipChatText(articleURL, 500), articleevidence.Format(passages))
	if len(olderUserMessages) > 0 {
		system += "\nEarlier user questions, newest first, for reference when resolving follow-ups:\n- " + strings.Join(olderUserMessages, "\n- ")
	}
	return append([]ChatMessage{{Role: "system", Content: system}}, history...), passages
}

func clipChatText(text string, limit int) string {
	runes := []rune(text)
	return string(runes[:min(len(runes), limit)])
}

var chatQuotePattern = regexp.MustCompile(`\[P(\d+):\s*["“]([^\]\n]{1,240})["”]\]`)

func verifyChatQuotes(content string, passages []articleevidence.Block) string {
	byID := make(map[int]string, len(passages))
	for _, block := range passages {
		byID[block.ID] = block.Text
	}
	return strings.TrimSpace(chatQuotePattern.ReplaceAllStringFunc(content, func(match string) string {
		parts := chatQuotePattern.FindStringSubmatch(match)
		id, _ := strconv.Atoi(parts[1])
		quote := strings.Join(strings.Fields(parts[2]), " ")
		if quote == "" || !strings.Contains(byID[id], quote) {
			return ""
		}
		return "“" + quote + "”"
	}))
}

func estimateChatTokens(messages []ChatMessage, response string) int64 {
	total := ai.EstimateTokens(response)
	for _, msg := range messages {
		total += ai.EstimateTokens(msg.Content)
	}
	return total
}

// createHTTPClientWithProxy creates the canonical HTTP client with global proxy settings.
func createHTTPClientWithProxy(h *core.Handler) (*http.Client, error) {
	return httputil.CreateHTTPClientWithProxySettings(h.DB, 60*time.Second)
}
