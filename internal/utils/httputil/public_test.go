package httputil

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestPublicTransportRejectsRedirectsAndLocalAddresses(t *testing.T) {
	c, err := PublicClient(nil, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.CloseIdleConnections()
	tr := c.Transport.(publicTransport)
	calls := 0
	tr.DialContext = PublicDialContext(func(ctx context.Context, network, address string) (net.Conn, error) {
		calls++
		if address != "1.1.1.1:80" {
			t.Fatalf("unexpected target %q", address)
		}
		return nil, errors.New("test dial")
	})
	for _, address := range []string{"http://127.0.0.1", "http://[::ffff:10.0.0.1]", "http://169.254.169.254", "https://user@example.org", "http://host.local", "http://100.64.0.1", "file:///x"} {
		if _, err := c.Get(address); err == nil || calls != 0 {
			t.Fatalf("accepted %q", address)
		}
	}
	if _, err := c.Get("http://1.1.1.1"); err == nil || calls != 1 {
		t.Fatal("expected one public dial")
	}
	c.Transport = RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "example.org" {
			return &http.Response{StatusCode: 302, Header: http.Header{"Location": {"http://127.0.0.1/"}}, Body: http.NoBody, Request: r}, nil
		}
		return tr.RoundTrip(r)
	})
	if _, err := c.Get("https://example.org"); err == nil || calls != 1 {
		t.Fatal("followed private redirect")
	}
}
