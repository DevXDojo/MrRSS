package translation

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"MrRSS/internal/ai"
	"MrRSS/internal/handlers/core"
	"MrRSS/internal/handlers/response"
	"MrRSS/internal/translation"
	"MrRSS/internal/utils/textutil"
)

// TestCustomTranslationRequest represents a request to test custom translation configuration
type TestCustomTranslationRequest struct {
	Text   string                             `json:"text" example:"Hello, world!"`
	Target string                             `json:"target_lang" example:"zh"`
	Config translation.CustomTranslatorConfig `json:"config"`
}

// TestCustomTranslationResponse represents the response from a custom translation test
type TestCustomTranslationResponse struct {
	Success   bool   `json:"success"`
	Result    string `json:"result,omitempty"`
	Error     string `json:"error,omitempty"`
	ErrorCode string `json:"error_code,omitempty"`
}

// HandleTranslateArticle translates an article's title.
// @Summary      Translate article title
// @Description  Translate an article's title to the target language (uses AI or Google based on settings)
// @Tags         translation
// @Accept       json
// @Produce      json
// @Param        request  body      object  true  "Translation request (article_id, title, target_language)"
// @Success      200  {object}  map[string]interface{}  "Translation result (translated_title, limit_reached)"
// @Failure      400  {object}  map[string]string  "Bad request (missing required fields)"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /articles/translate [post]
func HandleTranslateArticle(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ArticleID  int64  `json:"article_id"`
		Title      string `json:"title"`
		TargetLang string `json:"target_language"`
		CacheOnly  bool   `json:"cache_only"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, err, http.StatusBadRequest)
		return
	}

	if req.Title == "" || req.TargetLang == "" {
		response.Error(w, nil, http.StatusBadRequest)
		return
	}

	// Step 0: Check if article already has a translation in database
	// This prevents re-translating already translated content
	article, err := h.DB.GetArticleByID(req.ArticleID)
	if err == nil && article != nil {
		if article.TranslatedTitle != "" && article.TranslatedTitle != article.Title {
			// Translation already exists and is different from original
			response.JSON(w, map[string]interface{}{
				"translated_title": article.TranslatedTitle,
				"limit_reached":    false,
				"skipped":          true, // Indicate translation was skipped (from cache)
				"cached":           true,
			})
			return
		}
	}

	// Step 1: Pre-translation language detection to avoid unnecessary API calls
	detector := translation.GetLanguageDetector()
	shouldTranslate := detector.ShouldTranslate(req.Title, req.TargetLang)

	if !shouldTranslate {
		// Text is already in target language, return original title
		if updateErr := h.DB.UpdateArticleTranslation(req.ArticleID, req.Title); updateErr != nil {
			response.Error(w, updateErr, http.StatusInternalServerError)
			return
		}
		response.JSON(w, map[string]interface{}{
			"translated_title": req.Title,
			"limit_reached":    false,
			"skipped":          true, // Indicate translation was skipped
			"reason":           "already_target_language",
		})
		return
	}

	if req.CacheOnly {
		cached, found, err := translation.LookupCachedMarkdown(r.Context(), h.Translator, req.Title, req.TargetLang)
		if err != nil {
			translationError(w, err)
			return
		}
		if !found {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusAccepted)
			response.JSON(w, map[string]bool{"cache_miss": true})
			return
		}
		if err := h.DB.UpdateArticleTranslation(req.ArticleID, cached); err != nil {
			translationError(w, err)
			return
		}
		response.JSON(w, map[string]interface{}{"translated_title": cached, "cached": true})
		return
	}

	// Step 2: Proceed with translation
	// Check if we should use AI translation or fallback to Google
	provider, _ := h.DB.GetSetting("translation_provider")
	isAIProvider := provider == "ai"

	var translatedTitle string
	var translateErr error
	var limitReached = false

	if isAIProvider {
		// Check if AI usage limit is reached
		if h.AITracker.IsLimitReached() {
			limitReached = true
			// Fallback to Google Translate
			googleTranslator := translation.NewGoogleFreeTranslatorWithDB(h.DB)
			translatedTitle, translateErr = translation.TranslateMarkdownPreservingStructureContext(r.Context(), req.Title, googleTranslator, req.TargetLang)
		} else {
			// Apply rate limiting for AI requests
			if err := h.AITracker.WaitForRateLimitContext(r.Context()); err != nil {
				translationError(w, err)
				return
			}

			// Use markdown-preserving translation for better list structure
			translatedTitle, translateErr = translation.TranslateMarkdownPreservingStructureContext(ai.WithUsageTracking(r.Context(), h.AITracker), req.Title, h.Translator, req.TargetLang)

			// If AI fails, fallback to Google Translate
			if translateErr != nil && r.Context().Err() == nil && !translation.IsRateLimited(translateErr) {
				googleTranslator := translation.NewGoogleFreeTranslatorWithDB(h.DB)
				translatedTitle, translateErr = translation.TranslateMarkdownPreservingStructureContext(r.Context(), req.Title, googleTranslator, req.TargetLang)
			}
		}
	} else {
		// Non-AI provider, use markdown-preserving translation
		translatedTitle, translateErr = translation.TranslateMarkdownPreservingStructureContext(r.Context(), req.Title, h.Translator, req.TargetLang)
	}

	if translateErr != nil {
		translationError(w, translateErr)
		return
	}

	// Step 3: Post-translation check - if translation equals original, it was already in target language
	// This provides a safety net in case pre-translation detection was inaccurate
	if translatedTitle == req.Title {
		// Still update DB with the "translated" text (which is the original)
		if updateErr := h.DB.UpdateArticleTranslation(req.ArticleID, translatedTitle); updateErr != nil {
			response.Error(w, updateErr, http.StatusInternalServerError)
			return
		}
		response.JSON(w, map[string]interface{}{
			"translated_title": translatedTitle,
			"limit_reached":    limitReached,
			"skipped":          true, // Indicate no actual translation was performed
			"reason":           "translation_equals_original",
		})
		return
	}

	// Update the article with the translated title
	if updateErr := h.DB.UpdateArticleTranslation(req.ArticleID, translatedTitle); updateErr != nil {
		response.Error(w, updateErr, http.StatusInternalServerError)
		return
	}

	response.JSON(w, map[string]interface{}{
		"translated_title": translatedTitle,
		"limit_reached":    limitReached,
		"skipped":          false, // Translation was performed
	})
}

func translationError(w http.ResponseWriter, err error) {
	var limited *translation.RateLimitError
	if errors.As(err, &limited) {
		w.Header().Set("Retry-After", limited.RetryAfterHeader())
		response.Error(w, limited, http.StatusTooManyRequests)
		return
	}
	response.Error(w, err, http.StatusInternalServerError)
}

// HandleClearTranslations clears all translated titles from the database.
// @Summary      Clear all translations
// @Description  Clear all translated article titles from the database
// @Tags         translation
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]bool  "Success status"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /articles/clear-translations [post]
func HandleClearTranslations(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	if err := h.DB.ClearAllTranslations(); err != nil {
		log.Printf("Error clearing translations: %v", err)
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	response.JSON(w, map[string]bool{"success": true})
}

// HandleTranslateText translates any text to the target language.
// This is used for translating content, summaries, etc.
// @Summary      Translate text
// @Description  Translate any text to the target language (uses AI or Google based on settings)
// @Tags         translation
// @Accept       json
// @Produce      json
// @Param        request  body      object  true  "Translation request (text, target_language)"
// @Success      200  {object}  map[string]string  "Translation result (translated_text, html)"
// @Failure      400  {object}  map[string]string  "Bad request (missing required fields)"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /articles/translate-text [post]
func HandleTranslateText(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Text       string                   `json:"text"`
		TargetLang string                   `json:"target_language"`
		Force      bool                     `json:"force"`
		CacheOnly  bool                     `json:"cache_only"`
		Segments   []string                 `json:"segments,omitempty"`
		Article    translation.BatchContext `json:"article_context,omitempty"`
	}

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20)).Decode(&req); err != nil {
		log.Printf("Error decoding translation request: %v", err)
		response.Error(w, err, http.StatusBadRequest)
		return
	}

	if req.Segments != nil {
		handleTranslateBatch(h, w, r, req.Article, req.Segments, req.TargetLang, req.Force, req.CacheOnly)
		return
	}

	if req.Text == "" || req.TargetLang == "" {
		log.Printf("Missing required fields in translation request")
		response.Error(w, nil, http.StatusBadRequest)
		return
	}

	// Step 1: Pre-translation language detection to avoid unnecessary API calls
	detector := translation.GetLanguageDetector()
	// Use full-text analysis for better accuracy on longer content
	// Skip language detection if force flag is set
	shouldTranslate := req.Force || detector.ShouldTranslateFullText(req.Text, req.TargetLang)

	if !shouldTranslate {
		// Text is already in target language, return original text
		htmlText := textutil.ConvertMarkdownToHTML(req.Text)
		response.JSON(w, map[string]interface{}{
			"translated_text": req.Text,
			"html":            htmlText,
			"skipped":         "true", // Indicate translation was skipped
			"reason":          "already_target_language",
		})
		return
	}

	if req.CacheOnly {
		cached, found, err := translation.LookupCachedMarkdown(r.Context(), h.Translator, req.Text, req.TargetLang)
		if err != nil {
			translationError(w, err)
			return
		}
		if !found {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusAccepted)
			response.JSON(w, map[string]bool{"cache_miss": true})
			return
		}
		response.JSON(w, map[string]interface{}{
			"translated_text": cached, "html": textutil.ConvertMarkdownToHTML(cached), "cached": true,
		})
		return
	}

	// Step 2: Proceed with translation
	// Check if we should use AI translation or fallback to Google
	provider, _ := h.DB.GetSetting("translation_provider")
	isAIProvider := provider == "ai"

	var translatedText string
	var err error

	if isAIProvider {
		// Check if AI usage limit is reached
		if h.AITracker.IsLimitReached() {
			log.Printf("AI usage limit reached, falling back to Google Translate")
			// Fallback to Google Translate
			googleTranslator := translation.NewGoogleFreeTranslatorWithDB(h.DB)
			translatedText, err = translation.TranslateMarkdownPreservingStructureContext(r.Context(), req.Text, googleTranslator, req.TargetLang)
		} else {
			// Apply rate limiting for AI requests
			if err := h.AITracker.WaitForRateLimitContext(r.Context()); err != nil {
				translationError(w, err)
				return
			}

			// Use markdown-preserving translation for better list structure
			translatedText, err = translation.TranslateMarkdownPreservingStructureContext(ai.WithUsageTracking(r.Context(), h.AITracker), req.Text, h.Translator, req.TargetLang)

			// If AI fails, fallback to Google Translate
			if err != nil && r.Context().Err() == nil && !translation.IsRateLimited(err) {
				publicErr := ai.ClassifyUserFacingError(err)
				log.Printf("AI translation failed code=%s status=%d; using Google Translate fallback", publicErr.Code, publicErr.HTTPStatus)
				googleTranslator := translation.NewGoogleFreeTranslatorWithDB(h.DB)
				translatedText, err = translation.TranslateMarkdownPreservingStructureContext(r.Context(), req.Text, googleTranslator, req.TargetLang)
			}
		}
	} else {
		// Non-AI provider, use markdown-preserving translation
		translatedText, err = translation.TranslateMarkdownPreservingStructureContext(r.Context(), req.Text, h.Translator, req.TargetLang)
	}

	if err != nil {
		log.Printf("Error translating text: %v", err)
		translationError(w, err)
		return
	}

	// Step 3: Post-translation check - if translation equals original, it was already in target language
	// This provides a safety net in case pre-translation detection was inaccurate
	if translatedText == req.Text {
		htmlText := textutil.ConvertMarkdownToHTML(translatedText)
		response.JSON(w, map[string]string{
			"translated_text": translatedText,
			"html":            htmlText,
			"skipped":         "true", // Indicate no actual translation was performed
		})
		return
	}

	// Convert translated markdown to HTML
	htmlText := textutil.ConvertMarkdownToHTML(translatedText)

	response.JSON(w, map[string]string{
		"translated_text": translatedText,
		"html":            htmlText,
		"skipped":         "false", // Translation was performed
	})
}

// HandleResetAIUsage resets the AI usage counter.
// @Summary      Reset AI usage counter
// @Description  Reset the AI usage token counter to zero
// @Tags         translation
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]bool  "Success status"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /ai-usage/reset [post]
func HandleResetAIUsage(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	if err := h.AITracker.ResetUsage(); err != nil {
		log.Printf("Error resetting AI usage: %v", err)
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	response.JSON(w, map[string]bool{"success": true})
}

// HandleGetAIUsage returns the current AI usage statistics.
// @Summary      Get AI usage statistics
// @Description  Get tracked AI tokens, the configured limit, and whether it has been reached. Uses provider counts when available.
// @Tags         translation
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "AI usage stats (usage, limit, limit_reached)"
// @Router       /ai-usage [get]
func HandleGetAIUsage(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	usage, _ := h.AITracker.GetCurrentUsage()
	limit, _ := h.AITracker.GetUsageLimit()

	response.JSON(w, map[string]interface{}{
		"usage":         usage,
		"limit":         limit,
		"limit_reached": h.AITracker.IsLimitReached(),
	})
}

// EstimateTokens exposes the token estimation function for testing/display.
func EstimateTokens(text string) int64 {
	return ai.EstimateTokens(text)
}

// HandleTestCustomTranslation tests a custom translation configuration.
// @Summary      Test custom translation
// @Description  Test a custom translation API configuration
// @Tags         translation
// @Accept       json
// @Produce      json
// @Param        request  body      TestCustomTranslationRequest  true  "Test request"
// @Success      200  {object}  TestCustomTranslationResponse  "Test result"
// @Failure      400  {object}  map[string]string  "Bad request"
// @Router       /translation/test-custom [post]
func HandleTestCustomTranslation(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Text   string                             `json:"text"`
		Target string                             `json:"target_lang"`
		Config translation.CustomTranslatorConfig `json:"config"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, err, http.StatusBadRequest)
		return
	}

	// Set defaults
	if req.Text == "" {
		req.Text = "Hello, world!"
	}
	if req.Target == "" {
		req.Target = "zh"
	}

	// Create custom translator
	customTranslator := translation.NewCustomTranslatorWithDB(&req.Config, h.DB)

	// Test translation
	result, err := customTranslator.TranslateContext(r.Context(), req.Text, req.Target)

	resp := map[string]interface{}{
		"success": err == nil,
	}

	if err != nil {
		publicErr := ai.ClassifyUserFacingError(err)
		resp["error"] = publicErr.Message
		resp["error_code"] = publicErr.Code
		w.WriteHeader(http.StatusBadRequest)
	} else {
		resp["translation"] = result
	}

	response.JSON(w, resp)
}
