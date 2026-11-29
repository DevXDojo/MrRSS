package translation

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"unicode/utf8"

	"MrRSS/internal/ai"
	"MrRSS/internal/handlers/core"
	"MrRSS/internal/handlers/response"
	"MrRSS/internal/translation"
)

func handleTranslateBatch(h *core.Handler, w http.ResponseWriter, r *http.Request, article translation.BatchContext, texts []string, target string, force, cacheOnly bool) {
	const maxContextRunes = 1100
	total := ai.EstimateTokens(article.Title + article.Heading + article.Previous + article.PreviousTranslation)
	for _, text := range texts {
		if strings.TrimSpace(text) == "" {
			response.Error(w, nil, http.StatusBadRequest)
			return
		}
		total += ai.EstimateTokens(text)
	}
	if len(texts) == 0 || len(texts) > translation.MaxBatchSegments || target == "" || len(target) > 40 ||
		utf8.RuneCountInString(article.Title+article.Heading+article.Previous+article.PreviousTranslation) > maxContextRunes ||
		total > translation.MaxBatchTokens {
		response.Error(w, nil, http.StatusBadRequest)
		return
	}

	translator, ok := h.Translator.(*translation.DynamicTranslator)
	if !ok {
		response.JSON(w, map[string]bool{"use_single": true})
		return
	}
	results, complete, err := translator.TranslateArticleBatch(r.Context(), article, texts, target, force, cacheOnly, h.AITracker)
	switch {
	case errors.Is(err, translation.ErrBatchUnavailable):
		response.JSON(w, map[string]bool{"use_single": true})
		return
	case r.Context().Err() != nil:
		return
	case translation.IsRateLimited(err):
		translationError(w, err)
		return
	case cacheOnly && !complete:
		w.WriteHeader(http.StatusAccepted)
		response.JSON(w, map[string]bool{"cache_miss": true})
		return
	case err != nil:
		// Match the single-paragraph path's fallback once per missing segment,
		// without repeating the failed AI request for each one.
		log.Printf("Batch AI translation fallback code=%s", ai.ClassifyUserFacingError(err).Code)
		google := translation.NewGoogleFreeTranslatorWithDB(h.DB)
		if results == nil {
			results = make([]translation.BatchResult, len(texts))
		}
		for i, text := range texts {
			if results[i].Text != "" {
				continue
			}
			if !force && !translation.GetLanguageDetector().ShouldTranslateFullText(text, target) {
				results[i] = translation.BatchResult{Text: text, Skipped: true}
				continue
			}
			value, fallbackErr := translation.TranslateMarkdownPreservingStructureContext(r.Context(), text, google, target)
			if r.Context().Err() != nil {
				return
			}
			if translation.IsRateLimited(fallbackErr) {
				translationError(w, fallbackErr)
				return
			}
			if fallbackErr != nil || !translation.ValidTranslatedSegment(text, value) {
				results[i] = translation.BatchResult{Failed: true}
				continue
			}
			results[i] = translation.BatchResult{Text: value}
		}
	}
	response.JSON(w, map[string][]translation.BatchResult{"segments": results})
}
