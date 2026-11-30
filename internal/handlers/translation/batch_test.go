package translation

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"MrRSS/internal/ai"
	"MrRSS/internal/handlers/core"
	"MrRSS/internal/models"
	transpkg "MrRSS/internal/translation"
)

func TestTranslateArticleBatchUsesContextRepairsOnlyInvalidSegmentAndCaches(t *testing.T) {
	db := setupDB(t)
	var requests atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Messages []struct{ Content string } `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Error(err)
			return
		}
		prompt := payload.Messages[1].Content
		if !strings.Contains(prompt, "Release notes") || !strings.Contains(prompt, "Deployment") {
			t.Errorf("missing article context: %s", prompt)
		}
		answer := `{"segments":[{"id":0,"text":"保持旧配置。"},{"id":1,"text":"运行命令。"}]}`
		if requests.Add(1) == 2 {
			if strings.Contains(prompt, "Keep the old settings") || !strings.Contains(prompt, `"id":1`) {
				t.Errorf("retry included a valid segment: %s", prompt)
			}
			answer = `{"segments":[{"id":1,"text":"运行 ⟦0⟧。"}]}`
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]string{"content": answer}}},
			"usage":   map[string]int{"total_tokens": 13},
		})
	}))
	defer provider.Close()
	if _, err := db.CreateAIProfile(&models.AIProfile{Endpoint: provider.URL + "/v1/chat/completions", Model: "test", Name: "test", IsDefault: true}); err != nil {
		t.Fatal(err)
	}
	if err := db.SetSetting("translation_provider", "ai"); err != nil {
		t.Fatal(err)
	}
	profiles := ai.NewProfileProvider(db)
	translator := transpkg.NewDynamicTranslatorWithCache(db, db)
	translator.SetProfileProvider(profiles)
	h := core.NewHandler(db, nil, translator, profiles)
	h.AITracker.SetMinInterval(0)
	post := func(cacheOnly bool) *httptest.ResponseRecorder {
		t.Helper()
		payload, _ := json.Marshal(map[string]any{
			"segments": []string{"Keep the old settings.", "Run ⟦0⟧."}, "target_language": "zh",
			"force": true, "cache_only": cacheOnly,
			"article_context": transpkg.BatchContext{Title: "Release notes", Heading: "Deployment"},
		})
		w := httptest.NewRecorder()
		HandleTranslateText(h, w, httptest.NewRequest(http.MethodPost, "/api/articles/translate-text", bytes.NewReader(payload)))
		return w
	}
	if w := post(true); w.Code != http.StatusAccepted || requests.Load() != 0 {
		t.Fatalf("cache probe: %d, %d calls", w.Code, requests.Load())
	}
	for _, cacheOnly := range []bool{false, true} {
		w := post(cacheOnly)
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "运行 ⟦0⟧。") || !strings.Contains(w.Body.String(), "保持旧配置。") || requests.Load() != 2 {
			t.Fatalf("batch response: %d, %d calls: %s", w.Code, requests.Load(), w.Body)
		}
	}
	if usage, err := h.AITracker.GetCurrentUsage(); err != nil || usage != 26 {
		t.Fatalf("provider calls should be counted once, cache hits never: %d, %v", usage, err)
	}
}
