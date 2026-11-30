package ai

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type usageTestSettings map[string]string

func (s usageTestSettings) GetSetting(key string) (string, error) { return s[key], nil }
func (s usageTestSettings) SetSetting(key, value string) error {
	s[key] = value
	return nil
}

func TestProviderTokenCounts(t *testing.T) {
	for _, tt := range []struct {
		body string
		want int64
	}{
		{`{"usage":{"total_tokens":41,"prompt_tokens":29,"completion_tokens":12,"completion_tokens_details":{"reasoning_tokens":7}}}`, 41},
		{`{"usage":{"prompt_tokens":19,"completion_tokens":6}}`, 25},
		{`{"usage":{"input_tokens":5,"cache_creation_input_tokens":10,"cache_read_input_tokens":30,"output_tokens":9}}`, 54},
		{`{"usageMetadata":{"totalTokenCount":50,"cachedContentTokenCount":10,"thoughtsTokenCount":20}}`, 50},
		{`{"usageMetadata":{"promptTokenCount":11,"candidatesTokenCount":12,"thoughtsTokenCount":4,"toolUsePromptTokenCount":2}}`, 29},
		{`{"prompt_eval_count":31,"eval_count":4,"prompt_eval_cached_count":10}`, 35},
		{`{"usage":{"total_tokens":0}}`, 0},
	} {
		if got, ok := providerTokenCount([]byte(tt.body)); !ok || got != tt.want {
			t.Errorf("usage of %s = %d, supported = %v, want %d", tt.body, got, ok, tt.want)
		}
	}
}

func TestClientAccountsOnceForActualAndEstimatedResponses(t *testing.T) {
	const valid = `{"choices":[{"message":{"content":"OK"}}]}`
	for _, tt := range []struct {
		name, response string
		status         int
		want           int64
	}{
		{"reported", `{"choices":[{"message":{"content":"OK"}}],"usage":{"total_tokens":42}}`, 200, 42},
		{"no text but reported", `{"choices":[],"usage":{"total_tokens":9}}`, 200, 9},
		{"estimated", valid, 200, EstimateTokens("System") + EstimateTokens("Question") + EstimateTokens("OK")},
		{"provider rejection", `{"error":{"message":"malformed input"}}`, 400, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tracker := NewUsageTracker(usageTestSettings{})
			client := NewClientWithHTTPClient(ClientConfig{Endpoint: "https://example.org/v1/chat/completions", Model: "fixture"}, &http.Client{
				Transport: protocolTransport(func(*http.Request) (*http.Response, error) {
					return &http.Response{StatusCode: tt.status, Body: io.NopCloser(strings.NewReader(tt.response))}, nil
				}),
			})
			_, _ = client.RequestContext(WithUsageTracking(context.Background(), tracker), "System", "Question")
			if got, err := tracker.GetCurrentUsage(); err != nil || got != tt.want {
				t.Fatalf("recorded = %d, err = %v, want %d", got, err, tt.want)
			}
		})
	}
}
