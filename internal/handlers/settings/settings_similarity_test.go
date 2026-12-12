package settings

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandleSettingSimilarity(t *testing.T) {
	for _, tc := range []struct {
		name       string
		body       string
		statusCode int
		match      string
	}{
		{
			name:       "clear similarity match",
			body:       `{"query":"Switch to dark mode","candidates":[{"id":"theme","phrases":["switch to dark mode"]},{"id":"proxy","phrases":["proxy host"]}]}`,
			statusCode: http.StatusOK,
			match:      "theme",
		},
		{
			name:       "clashing candidates are withheld",
			body:       `{"query":"proxy address","candidates":[{"id":"first","phrases":["proxy address"]},{"id":"second","phrases":["proxy address"]}]}`,
			statusCode: http.StatusOK,
		},
		{
			name:       "missing text",
			body:       `{"query":"   ","candidates":[{"id":"theme","phrases":["dark mode"]}]}`,
			statusCode: http.StatusBadRequest,
		},
		{
			name:       "duplicate candidates",
			body:       `{"query":"dark mode","candidates":[{"id":"theme","phrases":["dark mode"]},{"id":"theme","phrases":["dark mode"]}]}`,
			statusCode: http.StatusBadRequest,
		},
		{
			name:       "oversized body",
			body:       `{"query":"` + strings.Repeat("a", 64<<10) + `","candidates":[]}`,
			statusCode: http.StatusBadRequest,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/api/settings/search/similarity", strings.NewReader(tc.body))
			recorder := httptest.NewRecorder()
			HandleSettingSimilarity(recorder, request)

			if recorder.Code != tc.statusCode {
				t.Fatalf("status = %d, want %d; body: %s", recorder.Code, tc.statusCode, recorder.Body)
			}
			if recorder.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("settings search response is cacheable")
			}
			if tc.statusCode != http.StatusOK {
				return
			}
			var result struct {
				Match *string
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if tc.match == "" && result.Match != nil {
				t.Fatalf("got %q for an ambiguous match", *result.Match)
			}
			if tc.match != "" && (result.Match == nil || *result.Match != tc.match) {
				t.Fatalf("match response = %s, want %q", recorder.Body, tc.match)
			}
		})
	}
}
