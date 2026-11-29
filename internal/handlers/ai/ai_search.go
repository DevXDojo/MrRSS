package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"MrRSS/internal/ai"
	"MrRSS/internal/config"
	"MrRSS/internal/database"
	"MrRSS/internal/handlers/core"
	"MrRSS/internal/handlers/response"
	"MrRSS/internal/localtext"
	"MrRSS/internal/models"
)

// AISearchRequest represents the request for AI-powered search
type AISearchRequest struct {
	Query string `json:"query"`
}

// AISearchResponse represents the response from AI search
type AISearchResponse struct {
	Success       bool              `json:"success"`
	Articles      []aiSearchArticle `json:"articles"`
	Local         bool              `json:"local,omitempty"`
	FallbackCode  string            `json:"fallback_code,omitempty"`
	SearchTerms   string            `json:"search_terms,omitempty"`
	ExpandedTerms *SearchTerms      `json:"expanded_terms,omitempty"`
	Error         string            `json:"error,omitempty"`
	ErrorCode     string            `json:"error_code,omitempty"`
	TotalCount    int               `json:"total_count"`
}

type aiSearchArticle struct {
	models.Article
	RelevanceScore float64  `json:"relevance_score,omitempty"`
	MatchedTerms   []string `json:"matched_terms,omitempty"`
	MatchedFields  []string `json:"matched_fields,omitempty"`
	Excerpt        string   `json:"excerpt,omitempty"`
}

// extractSearchTerms extracts the search terms from AI response
func extractSearchTerms(response string) string {
	response = strings.TrimSpace(response)

	// Remove markdown code blocks if present
	codeBlockPattern := regexp.MustCompile("(?s)```(?:json)?\\s*(.+?)\\s*```")
	matches := codeBlockPattern.FindStringSubmatch(response)
	if len(matches) > 1 {
		response = strings.TrimSpace(matches[1])
	}

	return response
}

// SearchTerms represents parsed search terms with required and optional categories
type SearchTerms struct {
	Required []string `json:"required"` // Must match at least one
	Optional []string `json:"optional"` // Boost relevance if matched
	Patterns []string `json:"patterns"` // LIKE patterns like "详解%llm"
}

// parseSearchTermsAdvanced parses JSON object with required/optional/patterns from AI response
func parseSearchTermsAdvanced(response string) (*SearchTerms, error) {
	cleaned := extractSearchTerms(response)

	// Try to parse as structured JSON object
	var terms SearchTerms
	if err := json.Unmarshal([]byte(cleaned), &terms); err != nil {
		// Fallback: try parsing as simple array and treat all as required
		var simpleTerms []string
		if err := json.Unmarshal([]byte(cleaned), &simpleTerms); err != nil {
			return nil, fmt.Errorf("invalid search expansion: %w", err)
		} else {
			terms.Required = simpleTerms
		}
	}

	terms.Required = normalizeTerms(terms.Required, 8)
	terms.Optional = normalizeTerms(terms.Optional, 12)
	terms.Patterns = normalizeSearchPatterns(terms.Patterns, 4)
	if len(terms.Required) == 0 && len(terms.Patterns) == 0 {
		return nil, fmt.Errorf("no core search terms extracted")
	}
	return &terms, nil
}

func normalizeSearchPatterns(values []string, max int) []string {
	result := make([]string, 0, len(values))
	for _, value := range normalizeTerms(values, max) {
		plain := strings.Join(strings.Fields(strings.ReplaceAll(value, "%", " ")), " ")
		if plain == "" {
			continue
		}
		result = append(result, value)
	}
	return result
}

func normalizeTerms(values []string, max int) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{})
	for _, value := range values {
		value = strings.TrimSpace(value)
		key := strings.ToLower(value)
		if value == "" || len([]rune(value)) > 80 {
			continue
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, value)
		if len(result) >= max {
			break
		}
	}
	return result
}

// buildAISearchPrompt creates a concise system prompt for keyword expansion
func buildAISearchPrompt() string {
	return `Expand search query into structured search terms. Output ONLY a JSON object:
{
  "required": ["must-match keywords - core topic"],
  "optional": ["nice-to-have keywords - related/synonyms"],
  "patterns": ["SQL LIKE patterns with % wildcards"]
}

Rules:
- required: A match on any one term can admit an article. Use specific aliases, translations, or short phrases that stand on their own. Keep terms that distinguish the intent. Avoid broad words like news, Python (when searching for Python web frameworks), or guide.
- optional: Related terms for better ranking (3-8 terms)
- patterns: Specific phrase patterns using % as wildcard (0-3 patterns)
- Include English and Chinese terms where applicable

Examples:
Input: "llm详解"
Output: {"required":["LLM","大语言模型","large language model"],"optional":["GPT","Claude","transformer","神经网络","深度学习"],"patterns":["详解%LLM","LLM%详解","LLM%教程"]}

Input: "Python web框架"
Output: {"required":["Python web framework","Python Web 框架","Django","Flask","FastAPI"],"optional":["后端","backend"],"patterns":["Python%web%framework","Python%框架"]}`
}

// HandleAISearch handles POST /api/ai/search for AI-powered article search
// @Summary      AI-powered article search
// @Description  Expand search terms with AI and rank locally. When AI is unavailable or over quota, return local matches with a fallback code.
// @Tags         ai
// @Accept       json
// @Produce      json
// @Param        request  body      AISearchRequest  true  "Search query"
// @Success      200  {object}  AISearchResponse  "Search results"
// @Failure      400  {object}  map[string]string  "Bad request"
// @Failure      403  {object}  AISearchResponse  "AI search is disabled"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /ai/search [post]
func HandleAISearch(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	var req AISearchRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		writeSearchError(w, http.StatusBadRequest, ai.ErrorCodeProviderRejectedRequest, "Invalid search request")
		return
	}
	query := strings.TrimSpace(req.Query)
	if query == "" || utf8.RuneCountInString(query) > 300 {
		writeSearchError(w, http.StatusBadRequest, ai.ErrorCodeProviderRejectedRequest, "Search query must contain 1 to 300 characters")
		return
	}
	enabled, _ := h.DB.GetSetting("ai_search_enabled")
	if enabled != "true" {
		writeSearchError(w, http.StatusForbidden, "search_disabled", "AI search is disabled")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	scope := localtext.ParseQuery(query, time.Now())
	if scope.Text == "" {
		writeLocalSearch(ctx, h, w, scope, "")
		return
	}
	if h.AITracker.IsLimitReached() {
		writeLocalSearch(ctx, h, w, scope, ai.ErrorCodeUsageLimitReached)
		return
	}

	cfg, err := searchConfig(h)
	if err != nil {
		writeLocalSearch(ctx, h, w, scope, ai.ErrorCodeConfigurationInvalid)
		return
	}
	httpClient, err := createHTTPClientWithProxy(h)
	if err != nil {
		writeLocalSearch(ctx, h, w, scope, ai.ClassifyUserFacingError(err).Code)
		return
	}
	defer httpClient.CloseIdleConnections()
	httpClient.Timeout = 25 * time.Second

	modelCtx, finish := context.WithTimeout(ctx, 25*time.Second)
	defer finish()
	if err := h.AITracker.WaitForRateLimitContext(modelCtx); err != nil {
		if ctx.Err() == nil {
			writeLocalSearch(ctx, h, w, scope, ai.ClassifyUserFacingError(err).Code)
		}
		return
	}
	if h.AITracker.IsLimitReached() {
		writeLocalSearch(ctx, h, w, scope, ai.ErrorCodeUsageLimitReached)
		return
	}

	client := ai.NewClientWithHTTPClient(*cfg, httpClient)
	result, err := client.RequestWithConfigContext(ai.WithUsageTracking(modelCtx, h.AITracker), ai.RequestConfig{
		Model: cfg.Model, SystemPrompt: buildAISearchPrompt(), UserPrompt: scope.Text, Temperature: 0.2, MaxTokens: 512,
	})
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		writeLocalSearch(ctx, h, w, scope, ai.ClassifyUserFacingError(err).Code)
		return
	}
	searchTerms, err := parseSearchTermsAdvanced(ai.RemoveThinkingTags(result.Content))
	if err != nil {
		writeLocalSearch(ctx, h, w, scope, ai.ErrorCodeInvalidResponse)
		return
	}

	results, err := h.DB.SearchArticlesWithTermsContext(ctx, database.AISearchQuery{
		Original: scope.Text, Required: searchTerms.Required, Optional: searchTerms.Optional,
		Patterns: searchTerms.Patterns, Unread: scope.Unread, Since: scope.Since, Limit: 100,
	})
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("AI search could not rank articles: %v", err)
			writeLocalSearch(ctx, h, w, scope, ai.ErrorCodeRequestFailed)
		} else if ctx.Err() == context.DeadlineExceeded {
			writeSearchError(w, http.StatusGatewayTimeout, ai.ErrorCodeTimeout, "Article search timed out")
		}
		return
	}

	articles := make([]aiSearchArticle, 0, len(results))
	for _, result := range results {
		articles = append(articles, aiSearchArticle{
			Article: result.Article, RelevanceScore: result.RelevanceScore, MatchedTerms: result.MatchedTerms,
			MatchedFields: result.MatchedFields, Excerpt: result.Excerpt,
		})
	}
	allTerms := strings.Join(slices.Concat(searchTerms.Required, searchTerms.Optional, searchTerms.Patterns), ", ")
	response.JSON(w, AISearchResponse{
		Success: true, Articles: articles, SearchTerms: allTerms,
		ExpandedTerms: searchTerms, TotalCount: len(articles),
	})
}

func searchConfig(h *core.Handler) (*ai.ClientConfig, error) {
	if h.AIProfileProvider != nil {
		profile, err := h.AIProfileProvider.GetProfileForFeature(ai.FeatureSearch)
		if err != nil {
			return nil, err
		}
		if profile != nil {
			if profile.Endpoint == "" || profile.Model == "" {
				return nil, fmt.Errorf("missing endpoint or model")
			}
			return &ai.ClientConfig{APIKey: profile.APIKey, Endpoint: profile.Endpoint, Model: profile.Model, CustomHeaders: profile.CustomHeaders}, nil
		}
	}
	key, _ := h.DB.GetEncryptedSetting("ai_api_key")
	endpoint, _ := h.DB.GetSetting("ai_endpoint")
	model, _ := h.DB.GetSetting("ai_model")
	headers, _ := h.DB.GetSetting("ai_custom_headers")
	defaults := config.Get()
	if endpoint == "" {
		endpoint = defaults.AIEndpoint
	}
	if model == "" {
		model = defaults.AIModel
	}
	if endpoint == defaults.AIEndpoint && key == "" && headers == "" {
		return nil, fmt.Errorf("AI search is not configured")
	}
	return &ai.ClientConfig{APIKey: key, Endpoint: endpoint, Model: model, CustomHeaders: headers}, nil
}

func writeLocalSearch(ctx context.Context, h *core.Handler, w http.ResponseWriter, query localtext.Query, reason string) {
	results, err := h.DB.SearchLocalArticles(ctx, query)
	if err != nil {
		switch ctx.Err() {
		case context.Canceled:
			return
		case context.DeadlineExceeded:
			writeSearchError(w, http.StatusGatewayTimeout, ai.ErrorCodeTimeout, "Article search timed out")
		default:
			log.Printf("Local fallback for AI search failed: %v", err)
			writeSearchError(w, http.StatusInternalServerError, ai.ErrorCodeRequestFailed, "The article search could not be completed")
		}
		return
	}
	articles := make([]aiSearchArticle, 0, len(results))
	for _, result := range results {
		articles = append(articles, aiSearchArticle{Article: result.Article, Excerpt: result.Excerpt})
	}
	response.JSON(w, AISearchResponse{Success: true, Articles: articles, Local: true, FallbackCode: reason, TotalCount: len(articles)})
}

func writeSearchError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	response.JSON(w, AISearchResponse{Articles: []aiSearchArticle{}, Error: message, ErrorCode: code})
}
