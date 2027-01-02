package middleware

import (
	"crypto/subtle"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// ServerAccess protects the entire browser application, including static files.
// Only an explicitly local listener may run without credentials.
func ServerAccess(host, password string) (Middleware, error) {
	if password == "" && !loopbackHost(host) {
		return nil, errors.New("set MRRSS_SERVER_PASSWORD before listening on a network interface")
	}
	if strings.TrimSpace(password) != password || strings.ContainsAny(password, "\r\n") {
		return nil, errors.New("MRRSS_SERVER_PASSWORD must not contain line breaks or surrounding whitespace")
	}
	return func(next http.Handler) http.Handler {
		protected := http.NewCrossOriginProtection().Handler(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Container probes need only a liveness signal, never API data.
			if r.URL.Path == "/healthz" && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			if password == "" {
				// Reject DNS rebinding even on a local-only listener.
				if !loopbackAuthority(r.Host) {
					http.Error(w, "Local access only", http.StatusForbidden)
					return
				}
			} else if !serverAuthorized(r, password) {
				w.Header().Set("WWW-Authenticate", "Basic realm=\"MrRSS\", charset=\"UTF-8\"")
				http.Error(w, "Authentication required", http.StatusUnauthorized)
				return
			}
			r.Header.Del("Authorization")
			protected.ServeHTTP(w, r)
		})
	}, nil
}

func serverAuthorized(r *http.Request, password string) bool {
	user, value, ok := r.BasicAuth()
	if ok {
		if user != "mrrss" {
			return false
		}
	} else {
		scheme, token, found := strings.Cut(r.Header.Get("Authorization"), " ")
		if !found || !strings.EqualFold(scheme, "Bearer") {
			return false
		}
		value = token
	}
	return subtle.ConstantTimeCompare([]byte(value), []byte(password)) == 1
}

func loopbackHost(host string) bool {
	ip, err := netip.ParseAddr(host)
	return err == nil && ip.IsLoopback()
}

func loopbackAuthority(authority string) bool {
	host, _, err := net.SplitHostPort(authority)
	if err != nil {
		host = strings.Trim(authority, "[]")
	}
	return strings.EqualFold(host, "localhost") || loopbackHost(host)
}
