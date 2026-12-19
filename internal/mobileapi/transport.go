// Package mobileapi adapts Android WebView fetch requests to the existing HTTP mux.
// WebViewAssetLoader only passes paths to its handlers, without queries or bodies.
package mobileapi

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
)

type Transport struct {
	handler http.Handler
	key     string
}

func New(handler http.Handler) *Transport {
	return &Transport{handler: handler, key: rand.Text()}
}

// Assets gives only the bundled reader a per-launch capability. Wails exposes
// JS interfaces to child frames as well, including sandboxed article previews.
func Assets(t *Transport, index []byte, fallback http.Handler) http.Handler {
	meta := `<meta name="mrrss-mobile" content="ios">`
	if t != nil {
		meta = `<meta name="mrrss-mobile" content="android"><meta name="mrrss-android" content="` + t.key + `">`
	}
	html := bytes.Replace(index, []byte("</head>"), []byte(meta+"</head>"), 1)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			fallback.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(html)
	})
}

type Response struct {
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers"`
	Body    []byte            `json:"body"`
}

// Resources limits direct WebView requests to the embedded media and preview
// endpoints. Other API calls must pass through the reader's fetch adapter.
func Resources(api http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/media/proxy", "/api/webpage/proxy", "/api/webpage/resource":
			if r.Method == http.MethodGet {
				api.ServeHTTP(w, r)
				return
			}
		}
		http.NotFound(w, r)
	})
}

// Fetch runs in-process. Never dial a URL or forward caller-supplied credentials.
func (t *Transport) Fetch(ctx context.Context, key, method, path, contentType string, body []byte) (*Response, error) {
	u, err := url.ParseRequestURI(path)
	if key != t.key || err != nil || u.IsAbs() || !strings.HasPrefix(u.Path, "/api/") {
		return nil, errors.New("invalid mobile API request")
	}
	req, err := http.NewRequestWithContext(ctx, method, path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	w := httptest.NewRecorder()
	t.handler.ServeHTTP(w, req)
	headers := make(map[string]string)
	for name := range w.Header() {
		headers[name] = w.Header().Get(name)
	}
	return &Response{Status: w.Code, Headers: headers, Body: w.Body.Bytes()}, nil
}
