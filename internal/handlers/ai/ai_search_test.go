package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"MrRSS/internal/ai"
	"MrRSS/internal/database"
	"MrRSS/internal/handlers/core"
	"MrRSS/internal/models"
)

func TestAISearchConfigurationScopesUsageAndFallback(t *testing.T) {
	db, err := database.NewDB(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Init(); err != nil {
		t.Fatal(err)
	}
	feed, err := db.AddFeed(&models.Feed{Title: "Release feed", URL: "https://example.org/feed"})
	if err != nil {
		t.Fatal(err)
	}
	articles := []struct {
		path string
		date time.Time
		read bool
	}{
		{"new", time.Now(), false}, {"read", time.Now(), true}, {"old", time.Now().AddDate(0, 0, -10), false},
	}
	for _, item := range articles {
		url := "https://example.org/" + item.path
		if err := db.SaveArticle(&models.Article{FeedID: feed, Title: "Stable version", URL: url, TranslatedTitle: "组件发布", PublishedAt: item.date}); err != nil {
			t.Fatal(err)
		}
		var id int64
		if err := db.QueryRow("SELECT id FROM articles WHERE url = ?", url).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if err := db.UpdateArticleTranslation(id, "组件发布"); err != nil {
			t.Fatal(err)
		}
		if item.read {
			if err := db.MarkArticleRead(id, true); err != nil {
				t.Fatal(err)
			}
		}
	}

	var calls atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("X-Search-Fixture") != "selected" {
			t.Error("lost search profile headers")
		}
		var req struct {
			Messages  []struct{ Content string } `json:"messages"`
			MaxTokens int                        `json:"max_tokens"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			return
		}
		if req.MaxTokens != 512 {
			t.Errorf("output budget = %d", req.MaxTokens)
		}
		query := req.Messages[1].Content
		var expansion string
		switch query {
		case "组件发布":
			expansion = `{"required":["组件发布"]}`
		case "unknown fixture":
			expansion = `{"required":["unknown fixture"]}`
		default:
			t.Errorf("unexpected provider query %q", query)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]string{"content": expansion}}},
			"usage":   map[string]int{"total_tokens": 17},
		})
	}))
	defer provider.Close()
	profileID, err := db.CreateAIProfile(&models.AIProfile{Name: "Search", Endpoint: provider.URL + "/v1/chat/completions", Model: "fixture", CustomHeaders: `{"X-Search-Fixture":"selected"}`})
	if err != nil {
		t.Fatal(err)
	}
	for key, value := range map[string]string{"ai_search_enabled": "false", "ai_search_profile_id": fmt.Sprint(profileID)} {
		if err := db.SetSetting(key, value); err != nil {
			t.Fatal(err)
		}
	}
	h := core.NewHandler(db, nil, nil, ai.NewProfileProvider(db))
	h.AITracker.SetMinInterval(0)
	post := func(query string) *httptest.ResponseRecorder {
		body, _ := json.Marshal(AISearchRequest{Query: query})
		w := httptest.NewRecorder()
		HandleAISearch(h, w, httptest.NewRequest(http.MethodPost, "/api/ai/search", bytes.NewReader(body)))
		return w
	}
	if w := post("组件发布"); w.Code != http.StatusForbidden || calls.Load() != 0 {
		t.Fatalf("disabled AI search: %d, %s", w.Code, w.Body)
	}
	if err := db.SetSetting("ai_search_enabled", "true"); err != nil {
		t.Fatal(err)
	}
	w := post("unread 最近一周的组件发布")
	var found AISearchResponse
	if err := json.Unmarshal(w.Body.Bytes(), &found); err != nil {
		t.Fatal(err)
	}
	if w.Code != http.StatusOK || !found.Success || len(found.Articles) != 1 || !strings.HasSuffix(found.Articles[0].URL, "/new") {
		t.Fatalf("search lost scope or translated title: %d %s", w.Code, w.Body)
	}
	w = post("unknown fixture")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"articles":[]`) {
		t.Fatalf("empty search: %d %s", w.Code, w.Body)
	}
	if err := db.SetSetting("ai_usage_limit", "34"); err != nil {
		t.Fatal(err)
	}
	w = post("unread")
	if w.Code != http.StatusOK || calls.Load() != 2 || !strings.Contains(w.Body.String(), `"local":true`) {
		t.Fatalf("filter-only search should stay local: %d %s", w.Code, w.Body)
	}
	w = post("stable version")
	if w.Code != http.StatusOK || calls.Load() != 2 || !strings.Contains(w.Body.String(), `"fallback_code":"usage_limit_reached"`) {
		t.Fatalf("quota search did not fall back: %d %s", w.Code, w.Body)
	}
	if usage, _ := h.AITracker.GetCurrentUsage(); usage != 34 {
		t.Fatalf("usage = %d", usage)
	}
}
