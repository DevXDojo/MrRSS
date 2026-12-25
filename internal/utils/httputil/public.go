package httputil

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/proxy"
)

var nonPublicNetworks = []netip.Prefix{
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2001::/32"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2002::/16"),
}

func IsPublicIP(ip netip.Addr) bool {
	if ip.Zone() != "" {
		return false
	}
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	for _, network := range nonPublicNetworks {
		if network.Contains(ip) {
			return false
		}
	}
	return true
}

func IsPublicWebURL(u *url.URL) bool {
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if (u.Scheme != "http" && u.Scheme != "https") || u.User != nil ||
		(u.Port() != "" && !(u.Scheme == "http" && u.Port() == "80") && !(u.Scheme == "https" && u.Port() == "443")) {
		return false
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		return IsPublicIP(ip)
	}
	return strings.Contains(host, ".") && !strings.HasSuffix(host, ".localhost") && !strings.HasSuffix(host, ".local")
}

type dialContext func(context.Context, string, string) (net.Conn, error)

// PublicDialContext passes only verified numeric addresses to the next dialer.
// Never resolve a hostname a second time, including at a configured proxy.
func PublicDialContext(dial dialContext) dialContext {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, err
		}
		ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
		if err != nil {
			return nil, err
		}
		for _, ip := range ips {
			if !IsPublicIP(ip) {
				return nil, errors.New("non-public destination")
			}
		}
		err = errors.New("no public destination")
		for _, ip := range ips {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			var conn net.Conn
			conn, err = dial(ctx, network, net.JoinHostPort(ip.Unmap().String(), port))
			if err == nil {
				return conn, nil
			}
		}
		return nil, err
	}
}

// PublicClient limits untrusted previews and media to public web destinations.
// The URL check runs on every round trip, including redirects and retries.
func PublicClient(settings ProxySettingsProvider, timeout time.Duration) (*http.Client, error) {
	client, err := CreateHTTPClientWithProxySettings(settings, timeout)
	if err != nil {
		return nil, err
	}
	tr := client.Transport.(*http.Transport)
	dial := tr.DialContext
	if tr.Proxy != nil {
		u, err := tr.Proxy(nil)
		if err != nil {
			return nil, err
		}
		tr.Proxy = nil
		switch u.Scheme {
		case "socks5":
			d, err := proxy.FromURL(u, &net.Dialer{Timeout: timeout})
			if err != nil {
				return nil, err
			}
			cd, ok := d.(proxy.ContextDialer)
			if !ok {
				return nil, errors.New("unsupported proxy dialer")
			}
			dial = cd.DialContext
		case "http", "https":
			dial = connectDialer(u, dial)
		default:
			return nil, errors.New("unsupported proxy scheme")
		}
	}
	tr.DialContext = PublicDialContext(dial)
	client.Transport = publicTransport{tr}
	return client, nil
}

type publicTransport struct{ *http.Transport }

func (t publicTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if !IsPublicWebURL(req.URL) {
		return nil, errors.New("expected public web URL")
	}
	return t.Transport.RoundTrip(req)
}

// A normal forwarding proxy resolves hostnames again. CONNECT to the approved
// IP instead, keeping the origin Host header and TLS verification intact.
func connectDialer(u *url.URL, dial dialContext) dialContext {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		conn, err := dial(ctx, network, u.Host)
		if err != nil {
			return nil, err
		}
		raw := conn
		stop := context.AfterFunc(ctx, func() { raw.Close() })
		defer stop()
		success := false
		defer func() {
			if !success {
				raw.Close()
			}
		}()
		if err := conn.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
			return nil, err
		}
		if u.Scheme == "https" {
			secure := tls.Client(conn, &tls.Config{ServerName: u.Hostname(), MinVersion: tls.VersionTLS12})
			if err := secure.HandshakeContext(ctx); err != nil {
				return nil, err
			}
			conn = secure
		}
		req := &http.Request{Method: http.MethodConnect, URL: &url.URL{Opaque: address}, Host: address, Header: make(http.Header)}
		if u.User != nil {
			password, _ := u.User.Password()
			req.Header.Set("Proxy-Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(u.User.Username()+":"+password)))
		}
		if err := req.Write(conn); err != nil {
			return nil, err
		}
		resp, err := http.ReadResponse(bufio.NewReader(conn), req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, fmt.Errorf("proxy CONNECT returned %d", resp.StatusCode)
		}
		if err := conn.SetDeadline(time.Time{}); err != nil {
			return nil, err
		}
		success = true
		return conn, nil
	}
}
