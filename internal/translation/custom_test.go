package translation

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"MrRSS/internal/utils/fileutil"
)

func TestCustomTranslatorReplacePlaceholdersAcceptsQuotedTextPlaceholder(t *testing.T) {
	translator := &CustomTranslator{}
	body := translator.replacePlaceholders(`{"q":"{{text}}","target":"{{target_lang}}"}`, `Hello "MrRSS"`, "zh")

	var payload map[string]string
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("body is not valid JSON: %v\n%s", err, body)
	}
	if payload["q"] != `Hello "MrRSS"` {
		t.Fatalf("q = %q", payload["q"])
	}
	if payload["target"] != "zh" {
		t.Fatalf("target = %q", payload["target"])
	}
}

func TestCustomTranslatorReplacePlaceholdersAcceptsRawTextPlaceholder(t *testing.T) {
	translator := &CustomTranslator{}
	body := translator.replacePlaceholders(`{"q":{{text}},"target":"{{target_lang}}"}`, "Hello", "tr")

	var payload map[string]string
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("body is not valid JSON: %v\n%s", err, body)
	}
	if payload["q"] != "Hello" {
		t.Fatalf("q = %q", payload["q"])
	}
	if payload["target"] != "tr" {
		t.Fatalf("target = %q", payload["target"])
	}
}

func TestServerCustomTranslationPolicy(t *testing.T) {
	old := fileutil.IsServerMode()
	fileutil.SetServerMode(true)
	defer fileutil.SetServerMode(old)
	for _, endpoint := range []string{"http://127.0.0.1", "http://[::1]", "http://10.0.0.1", "https://example.org:8080"} {
		cfg := &CustomTranslatorConfig{Endpoint: endpoint, Method: "GET", ResponsePath: "text"}
		for _, tr := range []*CustomTranslator{NewCustomTranslator(cfg), NewCustomTranslatorWithDB(cfg, &mockSettingsProvider{})} {
			if _, err := tr.Translate("hello", "zh"); err == nil || !strings.Contains(err.Error(), "expected public web URL") {
				t.Errorf("invalid destination: %v", err)
			}
			if tr.client.Timeout <= 0 || tr.client.Timeout > 120*time.Second {
				t.Fatal("unbounded timeout")
			}
		}
	}
}

func TestCustomTranslatorStopsRedirectsAndPropagatesCancellation(t *testing.T) {
	tr := NewCustomTranslator(&CustomTranslatorConfig{Endpoint: "https://example.org", Method: "GET", ResponsePath: "text"})
	if !errors.Is(tr.client.CheckRedirect(nil, nil), http.ErrUseLastResponse) {
		t.Fatal("redirect allowed")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := tr.TranslateContext(ctx, "hello", "zh"); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
