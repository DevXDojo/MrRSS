package mobileapi

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTransport(t *testing.T) {
	bridge := New(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil || r.URL.Query().Get("category") != "A/B+C" || r.Method != "POST" || string(data) != "标签" || r.Header.Get("Content-Type") != "text/plain" {
			t.Error("lost API request details")
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.WriteHeader(http.StatusConflict)
		w.Write([]byte{0, 255})
	}))
	w := httptest.NewRecorder()
	Assets(bridge, []byte("<head></head>"), http.NotFoundHandler()).ServeHTTP(w, httptest.NewRequest("GET", "/index.html", nil))
	if !strings.Contains(w.Body.String(), bridge.key) || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("missing bootstrap capability")
	}
	for _, tc := range []struct{ key, path string }{{"", "/api/test"}, {bridge.key, "https://example.org/api/test"}, {bridge.key, "/wails/runtime"}} {
		if _, err := bridge.Fetch(t.Context(), tc.key, "GET", tc.path, "", nil); err == nil {
			t.Fatal("unexpected dispatch")
		}
	}
	r, err := bridge.Fetch(t.Context(), bridge.key, "POST", "/api/test?category=A%2FB%2BC", "text/plain", []byte("标签"))
	if err != nil || r.Status != 409 || r.Headers["Content-Type"] != "application/octet-stream" || string(r.Body) != "\x00\xff" {
		t.Fatalf("unexpected response %+v %v", r, err)
	}
}

func TestResources(t *testing.T) {
	handler := Resources(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{"GET", "/api/settings", 404},
		{"GET", "/api/feeds/delete?id=1", 404},
		{"GET", "/api/media/proxy?url_b64=test", 200},
		{"POST", "/api/media/proxy", 404},
		{"GET", "/api/webpage/proxy", 200},
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.status {
			t.Fatalf("%s %s returned %d", tc.method, tc.path, w.Code)
		}
	}
}
