package summary

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"MrRSS/internal/ai"
)

func TestAISummaryUsesReadableEvidenceAndRejectsEmptyAnswers(t *testing.T) {
	answer := "Key result: latency fell by 20%."
	custom := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Messages []map[string]string `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Error(err)
		}
		if len(payload.Messages) != 2 {
			t.Error("missing prompt")
			return
		}
		if strings.Contains(payload.Messages[1]["content"], "doEvil") || !strings.Contains(payload.Messages[1]["content"], "20% &") {
			t.Error("HTML noise or entity not handled")
		}
		if custom && payload.Messages[0]["content"] != "Custom format" {
			t.Error("overwrote custom prompt")
		}
		if !custom && !strings.Contains(payload.Messages[0]["content"], "uncertainty") {
			t.Error("legacy default prompt not upgraded")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": answer}}}})
	}))
	defer server.Close()
	s := NewAISummarizer("", server.URL+"/v1/chat/completions", "fixture")
	defer s.Close()
	s.SetSystemPrompt("You are a summarizer. Generate a concise summary of the given text. Output ONLY the summary, nothing else.")
	content := "<script>doEvil()</script><style>doEvil</style><p>" + strings.Repeat("Latency fell 20% &amp; reliability improved. ", 10) + "</p>"
	if result, err := s.SummarizeContext(context.Background(), content, Medium); err != nil || result.Summary != answer {
		t.Fatal(result, err)
	}
	custom = true
	s.SetSystemPrompt("Custom format")
	answer = "<think>Only reasoning</think>"
	if _, err := s.SummarizeContext(context.Background(), content, Medium); err == nil {
		t.Fatal("thinking-only answer accepted")
	}
}

func TestLongAISummaryPreservesSectionsWithinThreeCalls(t *testing.T) {
	var requests atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Messages []struct{ Content string } `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Error(err)
			return
		}
		input := payload.Messages[1].Content
		if ai.EstimateTokens(input) > 5800 {
			t.Errorf("request exceeded the input budget: %d", ai.EstimateTokens(input))
		}
		var answer string
		switch requests.Add(1) {
		case 1:
			if !strings.Contains(input, "Metric | Change") || !strings.Contains(input, "Latency | -20%") {
				t.Error("lost structured table evidence")
			}
			answer = "The average latency fell by 20%."
		case 2:
			if !strings.Contains(input, "Limitations") || !strings.Contains(input, "single region") {
				t.Error("lost end-of-article evidence")
			}
			answer = "The test covered a single region."
		case 3:
			if !strings.Contains(input, "The average latency fell by 20%") || !strings.Contains(input, "The test covered a single region") {
				t.Error("final summary lost facts from one extraction pass")
			}
			answer = "Average latency fell by 20% in a single-region test."
		default:
			t.Error("unexpected extra model call")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": answer}}}})
	}))
	defer provider.Close()
	s := NewAISummarizer("", provider.URL+"/v1/chat/completions", "fixture")
	defer s.Close()
	article := "<h2>Results</h2><table><tr><th>Metric</th><th>Change</th></tr><tr><td>Latency</td><td>-20%</td></tr></table>"
	article += strings.Repeat("<p>"+strings.Repeat("This paragraph describes the measurements and experiment protocol. ", 12)+"</p>", 95)
	article += "<h2>Limitations</h2><p>The test covered a single region.</p>"
	got, err := s.SummarizeContext(context.Background(), article, Medium)
	if err != nil || got.Summary != "Average latency fell by 20% in a single-region test." || requests.Load() != 3 {
		t.Fatalf("summary = %q, calls = %d, err = %v", got.Summary, requests.Load(), err)
	}
}
