package settings

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"MrRSS/internal/database"
	"MrRSS/internal/handlers/core"
	"MrRSS/internal/utils/fileutil"
)

func setupHandlerWithDB(t *testing.T) *core.Handler {
	t.Helper()
	db, err := database.NewDB(":memory:")
	if err != nil {
		t.Fatalf("NewDB error: %v", err)
	}
	if err := db.Init(); err != nil {
		t.Fatalf("db Init error: %v", err)
	}
	return core.NewHandler(db, nil, nil, nil)
}

func TestServerVaultIsOperatorControlled(t *testing.T) {
	h := setupHandlerWithDB(t)
	defer h.DB.Close()
	old := fileutil.IsServerMode()
	fileutil.SetServerMode(true)
	defer fileutil.SetServerMode(old)
	dir := t.TempDir()
	t.Setenv("MRRSS_OBSIDIAN_VAULT", dir)
	if err := h.DB.SetSetting("obsidian_vault_path", "desktop"); err != nil {
		t.Fatal(err)
	}
	for _, method := range []string{"POST", "GET"} {
		w := httptest.NewRecorder()
		HandleSettings(h, w, httptest.NewRequest(method, "/api/settings", bytes.NewBufferString(`{"obsidian_vault_path":"other"}`)))
		var data map[string]string
		if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &data) != nil || data["obsidian_vault_path"] != dir {
			t.Fatal("server did not return the configured vault")
		}
	}
	if path, err := h.DB.GetSetting("obsidian_vault_path"); err != nil || path != "desktop" {
		t.Fatal("overwrote stored vault")
	}
}

type invalidatingTranslator struct{ invalidations int }

func (t *invalidatingTranslator) Translate(text, targetLang string) (string, error) {
	return text, nil
}

func (t *invalidatingTranslator) InvalidateCache() { t.invalidations++ }

func TestSettingsSaveCannotOverwriteAIUsage(t *testing.T) {
	h := setupHandlerWithDB(t)
	defer h.DB.Close()
	if err := h.AITracker.AddUsage(42); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	HandleSettings(h, w, httptest.NewRequest(http.MethodPost, "/api/settings", bytes.NewBufferString(`{"ai_usage_tokens":"0","ai_usage_limit":"100"}`)))
	usage, err := h.AITracker.GetCurrentUsage()
	if w.Code != http.StatusOK || err != nil || usage != 42 {
		t.Fatalf("status = %d usage = %d error = %v", w.Code, usage, err)
	}
}

func TestSettingsIgnoreRemovedAISearchOptions(t *testing.T) {
	h := setupHandlerWithDB(t)
	defer h.DB.Close()
	w := httptest.NewRecorder()
	body := bytes.NewBufferString(`{"ai_search_enabled":"true","ai_search_profile_id":"1","ai_chat_enabled":"true"}`)
	HandleSettings(h, w, httptest.NewRequest(http.MethodPost, "/api/settings", body))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
	var settings map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &settings); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"ai_search_enabled", "ai_search_profile_id"} {
		if _, exists := settings[key]; exists {
			t.Errorf("retired setting %q was returned", key)
		}
		if _, err := h.DB.GetSetting(key); !errors.Is(err, sql.ErrNoRows) {
			t.Errorf("retired setting %q: want missing row, got %v", key, err)
		}
	}
	if settings["ai_chat_enabled"] != "true" {
		t.Errorf("AI chat setting was not saved: %q", settings["ai_chat_enabled"])
	}
}

func TestTranslationSettingsInvalidateProvider(t *testing.T) {
	for _, tc := range []struct {
		key, value string
		want       int
	}{
		{"proxy_enabled", "true", 1},
		{"google_translate_endpoint", "clients5.google.com", 1},
		{"microsoft_api_key", "test-key", 1},
		{"ai_translation_prompt", "Translate clearly", 1},
		{"theme", "dark", 0},
	} {
		t.Run(tc.key, func(t *testing.T) {
			h := setupHandlerWithDB(t)
			defer h.DB.Close()
			translator := &invalidatingTranslator{}
			h.Translator = translator
			body, _ := json.Marshal(map[string]string{tc.key: tc.value})
			w := httptest.NewRecorder()
			HandleSettings(h, w, httptest.NewRequest(http.MethodPost, "/api/settings", bytes.NewReader(body)))
			if w.Code != http.StatusOK || translator.invalidations != tc.want {
				t.Fatalf("status = %d, invalidations = %d, want %d", w.Code, translator.invalidations, tc.want)
			}
		})
	}
}

func TestHandleSettings_GET(t *testing.T) {
	h := setupHandlerWithDB(t)

	// Set a custom value
	h.DB.SetSetting("language", "xx-YY")

	req := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	w := httptest.NewRecorder()

	HandleSettings(h, w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
	}

	var data map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if data["language"] != "xx-YY" {
		t.Fatalf("expected language xx-YY, got %s", data["language"])
	}
}

func TestRelatedArticlesRoundTrip(t *testing.T) {
	h := setupHandlerWithDB(t)
	defer h.DB.Close()
	if got := GetAllSettings(h)["related_articles_enabled"]; got != "true" {
		t.Fatalf("expected related articles to be enabled by default, got %q", got)
	}
	for _, next := range []string{"false", "true"} {
		w := httptest.NewRecorder()
		body := bytes.NewBufferString(`{"related_articles_enabled":"` + next + `"}`)
		HandleSettings(h, w, httptest.NewRequest(http.MethodPost, "/api/settings", body))
		if w.Code != http.StatusOK {
			t.Fatalf("save related_articles_enabled: status %d", w.Code)
		}
		if got := GetAllSettings(h)["related_articles_enabled"]; got != next {
			t.Fatalf("related_articles_enabled = %q, want %q", got, next)
		}
	}
}

func TestThemeColorRoundTrip(t *testing.T) {
	h := setupHandlerWithDB(t)
	defer h.DB.Close()

	check := func(method, body, wantTheme, wantColor string) {
		t.Helper()
		w := httptest.NewRecorder()
		HandleSettings(h, w, httptest.NewRequest(method, "/api/settings", bytes.NewBufferString(body)))
		if w.Code != http.StatusOK {
			t.Fatalf("%s settings: status = %d, body = %s", method, w.Code, w.Body.String())
		}
		var data map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
			t.Fatal(err)
		}
		if data["theme"] != wantTheme || data["theme_color"] != wantColor {
			t.Fatalf("%s settings: got theme %q and color %q, want %q and %q", method, data["theme"], data["theme_color"], wantTheme, wantColor)
		}
	}

	check(http.MethodGet, "", "auto", "blue")
	check(http.MethodPost, `{"theme_color":"orange"}`, "auto", "orange")
	check(http.MethodPost, `{"theme":"dark"}`, "dark", "orange")
	check(http.MethodGet, "", "dark", "orange")
	check(http.MethodPost, `{"theme_color":"blue"}`, "dark", "blue")
}

func TestTickerPreferencesRoundTrip(t *testing.T) {
	h := setupHandlerWithDB(t)
	defer h.DB.Close()
	w := httptest.NewRecorder()
	HandleSettings(h, w, httptest.NewRequest(http.MethodGet, "/api/settings", nil))
	var defaults map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &defaults); err != nil {
		t.Fatal(err)
	}
	if defaults["ticker_speed"] != "60" || defaults["ticker_font_size"] != "18" || defaults["ticker_feed_id"] != "0" {
		t.Fatalf("unexpected ticker defaults: %v", defaults)
	}
	values := map[string]string{"ticker_feed_id": "4", "ticker_speed": "80", "ticker_font_size": "22", "ticker_text_color": "#abcdef", "ticker_background_color": "#123456", "ticker_background_color_end": "#654321", "ticker_enabled": "true", "ticker_only_unread": "true", "ticker_pause_on_hover": "false", "ticker_position": "floating", "ticker_width": "720", "ticker_screen_id": "second-display"}
	body, err := json.Marshal(values)
	if err != nil {
		t.Fatal(err)
	}
	w = httptest.NewRecorder()
	HandleSettings(h, w, httptest.NewRequest(http.MethodPost, "/api/settings", bytes.NewReader(body)))
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	HandleSettings(h, w, httptest.NewRequest(http.MethodGet, "/api/settings", nil))
	var saved map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &saved); err != nil {
		t.Fatal(err)
	}
	for key, want := range values {
		if saved[key] != want {
			t.Errorf("%s=%q want %q", key, saved[key], want)
		}
	}
}

func TestHandleSettings_POST(t *testing.T) {
	h := setupHandlerWithDB(t)

	payload := map[string]string{
		"update_interval":     "15",
		"translation_enabled": "true",
		"deepl_api_key":       "deadbeef",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/settings", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	HandleSettings(h, w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
	}

	// Verify settings saved
	v, _ := h.DB.GetSetting("update_interval")
	if v != "15" {
		t.Fatalf("expected update_interval 15, got %s", v)
	}

	v2, _ := h.DB.GetSetting("translation_enabled")
	if v2 != "true" {
		t.Fatalf("expected translation_enabled true, got %s", v2)
	}

	// Encrypted key should be retrievable via GetEncryptedSetting
	dec, err := h.DB.GetEncryptedSetting("deepl_api_key")
	if err != nil {
		t.Fatalf("GetEncryptedSetting error: %v", err)
	}
	if dec != "deadbeef" {
		t.Fatalf("expected deepl_api_key decrypted to be deadbeef, got %s", dec)
	}
}

func TestHandleSettings_POSTUpdatesSystemStartupIntegration(t *testing.T) {
	h := setupHandlerWithDB(t)

	var enabled bool
	var calls int
	h.SetStartupOnBoot = func(value bool) error {
		enabled = value
		calls++
		return nil
	}

	body, _ := json.Marshal(map[string]string{"startup_on_boot": "true"})
	req := httptest.NewRequest(http.MethodPost, "/api/settings", bytes.NewReader(body))
	w := httptest.NewRecorder()

	HandleSettings(h, w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", w.Code, w.Body.String())
	}
	if calls != 1 || !enabled {
		t.Fatalf("expected startup integration to be enabled once, calls=%d enabled=%v", calls, enabled)
	}
	value, err := h.DB.GetSetting("startup_on_boot")
	if err != nil || value != "true" {
		t.Fatalf("expected startup preference to be saved, value=%q err=%v", value, err)
	}
}

func TestHandleSettings_POSTDoesNotSaveStartupPreferenceWhenIntegrationFails(t *testing.T) {
	h := setupHandlerWithDB(t)
	h.SetStartupOnBoot = func(bool) error { return errors.New("registry unavailable") }

	body, _ := json.Marshal(map[string]string{"startup_on_boot": "true"})
	req := httptest.NewRequest(http.MethodPost, "/api/settings", bytes.NewReader(body))
	w := httptest.NewRecorder()

	HandleSettings(h, w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 Internal Server Error, got %d: %s", w.Code, w.Body.String())
	}
	value, _ := h.DB.GetSetting("startup_on_boot")
	if value == "true" {
		t.Fatal("startup preference was saved even though OS integration failed")
	}
}

func TestHandleSettings_POSTDisablingFreshRSSCleansSyncedData(t *testing.T) {
	h := setupHandlerWithDB(t)

	if err := h.DB.SetSetting("freshrss_enabled", "true"); err != nil {
		t.Fatalf("SetSetting freshrss_enabled: %v", err)
	}

	res, err := h.DB.Exec(`
		INSERT INTO feeds (title, url, is_freshrss_source, freshrss_stream_id)
		VALUES (?, ?, 1, ?)
	`, "FreshRSS Feed", "https://example.com/freshrss.xml", "feed/1")
	if err != nil {
		t.Fatalf("insert FreshRSS feed: %v", err)
	}
	feedID, _ := res.LastInsertId()

	res, err = h.DB.Exec(`
		INSERT INTO articles (feed_id, title, url, published_at, unique_id)
		VALUES (?, ?, ?, datetime('now'), ?)
	`, feedID, "FreshRSS Article", "https://example.com/article", "fresh-article")
	if err != nil {
		t.Fatalf("insert FreshRSS article: %v", err)
	}
	articleID, _ := res.LastInsertId()

	if err := h.DB.SetArticleContent(articleID, "<p>cached</p>"); err != nil {
		t.Fatalf("SetArticleContent: %v", err)
	}
	if err := h.DB.EnqueueSyncChange(articleID, "https://example.com/article", database.SyncActionMarkRead); err != nil {
		t.Fatalf("EnqueueSyncChange: %v", err)
	}

	payload := map[string]string{"freshrss_enabled": "false"}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/settings", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	HandleSettings(h, w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", resp.StatusCode, w.Body.String())
	}

	assertCount := func(query string, want int, args ...any) {
		t.Helper()
		var got int
		if err := h.DB.QueryRow(query, args...).Scan(&got); err != nil {
			t.Fatalf("count query failed %q: %v", query, err)
		}
		if got != want {
			t.Fatalf("query %q got %d, want %d", query, got, want)
		}
	}

	assertCount("SELECT COUNT(*) FROM feeds WHERE is_freshrss_source = 1", 0)
	assertCount("SELECT COUNT(*) FROM articles WHERE feed_id = ?", 0, feedID)
	assertCount("SELECT COUNT(*) FROM article_contents WHERE article_id = ?", 0, articleID)
	assertCount("SELECT COUNT(*) FROM freshrss_sync_queue", 0)

	enabled, err := h.DB.GetSetting("freshrss_enabled")
	if err != nil {
		t.Fatalf("GetSetting freshrss_enabled: %v", err)
	}
	if enabled != "false" {
		t.Fatalf("expected freshrss_enabled false, got %q", enabled)
	}
}

func TestSettingsCannotSelectCSSFile(t *testing.T) {
	h := setupHandlerWithDB(t)
	defer h.DB.Close()
	if err := h.DB.SetSetting("custom_css_file", "custom_article.css"); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	body, _ := json.Marshal(map[string]string{"custom_css_file": "../other"})
	HandleSettings(h, w, httptest.NewRequest(http.MethodPost, "/api/settings", bytes.NewReader(body)))
	if name, err := h.DB.GetSetting("custom_css_file"); err != nil || name != "custom_article.css" {
		t.Fatalf("stylesheet marker changed: %q, %v", name, err)
	}
}

func TestReaderSubscriptionTarget(t *testing.T) {
	h := setupHandlerWithDB(t)
	defer h.DB.Close()
	if got, _ := h.DB.GetSetting("reader_subscription_target"); got != "local" {
		t.Fatal(got)
	}
	for _, tc := range []struct {
		target string
		status int
	}{{"freshrss", 200}, {"miniflux", 200}, {"both", 400}, {"local", 200}} {
		body, _ := json.Marshal(map[string]string{"reader_subscription_target": tc.target})
		w := httptest.NewRecorder()
		HandleSettings(h, w, httptest.NewRequest(http.MethodPost, "/api/settings", bytes.NewReader(body)))
		if w.Code != tc.status {
			t.Fatalf("unexpected status for %s: %d", tc.target, w.Code)
		}
		if got, _ := h.DB.GetSetting("reader_subscription_target"); tc.status == 200 && got != tc.target {
			t.Fatal(got)
		}
	}
}
