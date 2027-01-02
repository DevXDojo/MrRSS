package translation

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"
)

func edgeResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestEdgeTranslationWithoutAzureCredentials(t *testing.T) {
	settings := &mockSettingsProvider{settings: map[string]string{"translation_provider": "microsoft_edge"}}
	dynamic := NewDynamicTranslator(settings)
	provider, err := dynamic.getProvider()
	if err != nil {
		t.Fatal(err)
	}
	edge, ok := provider.(*edgeProvider)
	if !ok || !provider.IsAvailable() || provider.Name() != "microsoft_edge" {
		t.Fatalf("wrong provider: %T", provider)
	}
	if again, err := dynamic.getProvider(); err != nil || again != edge {
		t.Fatal("provider must be reused to send one request at a time")
	}
	calls := 0
	edge.client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.Method != http.MethodPost || req.URL.String() != "https://edge.microsoft.com/translate/translatetext?to=zh-Hans" {
			t.Errorf("invalid translation request: %s %v", req.Method, req.URL)
		}
		if req.Header.Get("Ocp-Apim-Subscription-Key") != "" || req.Header.Get("Authorization") != "" {
			t.Error("unexpected credentials")
		}
		if agent := req.Header.Get("User-Agent"); agent == "" || strings.Contains(agent, "Edg/") {
			t.Errorf("user agent %q can be refused as an outdated Edge version", agent)
		}
		var payload []string
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil || len(payload) != 1 || payload[0] != "Hello" {
			t.Errorf("wrong payload: %#v, %v", payload, err)
		}
		return edgeResponse(200, `[{"detectedLanguage":{"language":"en","score":1.0},"translations":[{"text":"你好","to":"zh-Hans"}]}]`), nil
	})
	for i := 0; i < 2; i++ {
		got, err := dynamic.TranslateContext(context.Background(), " Hello\n", "zh")
		if err != nil || got != " 你好\n" {
			t.Fatalf("translation = %q, %v", got, err)
		}
	}
	if calls != 2 {
		t.Fatalf("expected one request per translation, got %d", calls)
	}
}

func TestEdgeFailuresAreNotRetried(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusTooManyRequests} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			provider, err := newEdgeProvider(nil)
			if err != nil {
				t.Fatal(err)
			}
			calls := 0
			provider.client.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
				calls++
				return edgeResponse(status, "private article text"), nil
			})
			result, err := provider.Translate(context.Background(), "hello", "zh")
			if err == nil || result != nil || strings.Contains(err.Error(), "private") {
				t.Fatalf("unsafe failure: %v, %v", result, err)
			}
			if calls != 1 {
				t.Fatalf("unexpected retry count: %d", calls)
			}
		})
	}
}

func TestEdgeRejectsMalformedResponseAndRedirects(t *testing.T) {
	for _, body := range []string{"<html>private error details</html>", "[]", `[{"translations":[]}]`, strings.Repeat("x", (2<<20)+1)} {
		provider, err := newEdgeProvider(nil)
		if err != nil {
			t.Fatal(err)
		}
		provider.client.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
			return edgeResponse(200, body), nil
		})
		if _, err := provider.Translate(context.Background(), "hello", "zh"); err == nil || strings.Contains(err.Error(), "private") {
			t.Fatalf("malformed response was accepted or leaked: %v", err)
		}
	}
	provider, err := newEdgeProvider(nil)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	provider.client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.URL.Host != "edge.microsoft.com" {
			t.Error("redirect followed")
		}
		response := edgeResponse(http.StatusTemporaryRedirect, "")
		response.Header.Set("Location", "https://unrelated.example/collect")
		return response, nil
	})
	if _, err := provider.Translate(context.Background(), "hello", "zh"); err == nil {
		t.Error("redirect accepted")
	}
	if calls != 1 {
		t.Fatalf("redirect leaked a request: %d", calls)
	}
}

func TestEdgeCancellationWhileWaitingAndInFlight(t *testing.T) {
	provider, err := newEdgeProvider(nil)
	if err != nil {
		t.Fatal(err)
	}
	provider.gate <- struct{}{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := provider.Translate(ctx, "hello", "zh"); !errors.Is(err, context.Canceled) {
		t.Fatalf("queued cancellation: %v", err)
	}
	<-provider.gate
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	provider.client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		cancel()
		return nil, req.Context().Err()
	})
	if _, err := provider.Translate(ctx, "hello", "zh"); !errors.Is(err, context.Canceled) {
		t.Fatalf("request cancellation: %v", err)
	}
}

func TestEdgeLongTextSplittingPreservesUnicodeAndWhitespace(t *testing.T) {
	for _, text := range []string{
		strings.Repeat("😀", 6000),
		strings.Repeat("word ", 3000),
		strings.Repeat("中", 5001),
		strings.Repeat(" ", 10001),
		strings.Repeat("a", 4999) + "😀 end",
	} {
		chunks := splitEdgeText(text)
		if strings.Join(chunks, "") != text {
			t.Fatal("text was lost during splitting")
		}
		for _, chunk := range chunks {
			if chunk == "" || !utf8.ValidString(chunk) || len(utf16.Encode([]rune(chunk))) > 5000 {
				t.Fatal("invalid chunk boundary")
			}
		}
	}
}

func TestContextMarkdownDoesNotReportPartialSuccess(t *testing.T) {
	calls := 0
	failure := errors.New("provider temporarily unavailable")
	translator := &TestTranslator{TranslateFunc: func(text, _ string) (string, error) {
		calls++
		if calls == 2 {
			return "", failure
		}
		return "translated " + text, nil
	}}
	result, err := TranslateMarkdownPreservingStructureContext(context.Background(), "- one\n- two\n- three", translator, "zh")
	if !errors.Is(err, failure) || result != "" || calls != 2 {
		t.Fatalf("partial success returned: %q, %v, calls=%d", result, err, calls)
	}
}
