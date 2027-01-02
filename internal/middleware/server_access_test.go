package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServerAccess(t *testing.T) {
	for _, host := range []string{"", "0.0.0.0", "::", "example.org", "192.168.1.2"} {
		if _, err := ServerAccess(host, ""); err == nil {
			t.Errorf("unexpected anonymous listener on %s", host)
		}
	}
	for _, tt := range []struct {
		name, host, password, method, url, auth, origin string
		want                                            int
	}{
		{"loopback", "127.0.0.1", "", "GET", "http://localhost:1234/", "", "", 200},
		{"ipv6", "::1", "", "GET", "http://[::1]:1234/api/settings", "", "", 200},
		{"foreign host", "127.0.0.1", "", "GET", "http://example.org/api/settings", "", "", 403},
		{"reader", "0.0.0.0", "test", "GET", "http://example.org/", "", "", 401},
		{"settings", "0.0.0.0", "test", "GET", "http://example.org/api/settings", "", "", 401},
		{"wrong token", "0.0.0.0", "test", "POST", "http://example.org/api/settings", "Bearer wrong", "", 401},
		{"password on loopback", "127.0.0.1", "test", "GET", "http://localhost/", "", "", 401},
		{"basic", "0.0.0.0", "test", "GET", "http://example.org/", "basic", "", 200},
		{"token", "0.0.0.0", "test", "POST", "http://example.org/api/settings", "Bearer test", "", 200},
		{"cross origin", "0.0.0.0", "test", "POST", "http://example.org/api/settings", "basic", "https://other.example.org", 403},
		{"probe", "0.0.0.0", "test", "HEAD", "http://example.org/healthz", "", "", 204},
		{"probe write", "0.0.0.0", "test", "POST", "http://example.org/healthz", "", "", 401},
	} {
		t.Run(tt.name, func(t *testing.T) {
			access, err := ServerAccess(tt.host, tt.password)
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(tt.method, tt.url, nil)
			if tt.auth == "basic" {
				req.SetBasicAuth("mrrss", "test")
			} else if tt.auth != "" {
				req.Header.Set("Authorization", tt.auth)
			}
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			w := httptest.NewRecorder()
			access(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "" {
					t.Error("credential reached app handler")
				}
				w.WriteHeader(200)
			})).ServeHTTP(w, req)
			if w.Code != tt.want || (w.Code == 401 && w.Header().Get("WWW-Authenticate") == "") {
				t.Errorf("got %d, want %d with appropriate challenge", w.Code, tt.want)
			}
		})
	}
}
