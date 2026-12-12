package discovery

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"

	"MrRSS/internal/models"
	"MrRSS/internal/utils/httputil"
	"github.com/PuerkitoBio/goquery"
)

const maxArticleLinks = 12

type discoveryCandidate struct {
	URL         string
	fromArticle bool
}

// FeedURLKey removes presentation-only URL differences while preserving paths
// and query parameters, which can distinguish two feeds on the same site.
func FeedURLKey(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Host == "" {
		return strings.TrimSpace(raw)
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	host := strings.TrimSuffix(strings.ToLower(parsed.Hostname()), ".")
	port := parsed.Port()
	if port == "80" && parsed.Scheme == "http" || port == "443" && parsed.Scheme == "https" {
		port = ""
	}
	switch {
	case port != "":
		parsed.Host = net.JoinHostPort(host, port)
	case strings.Contains(host, ":"):
		parsed.Host = "[" + host + "]"
	default:
		parsed.Host = host
	}
	if parsed.Path == "" {
		parsed.Path = "/"
	}
	parsed.Fragment, parsed.RawFragment = "", ""
	return parsed.String()
}

func (s *Service) cachedArticleCandidates(articles []models.DiscoveryArticle, homepage string, seen map[string]bool) []discoveryCandidate {
	var candidates []discoveryCandidate
	sites := make(map[string]int)
	home, _ := url.Parse(homepage)
	for _, article := range articles {
		if len(candidates) == maxArticleLinks {
			break
		}
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(article.HTML))
		if err != nil {
			continue
		}
		doc.Find("nav, header, footer, aside, script, style, template").Remove()
		for _, link := range s.extractExternalLinks(doc, article.URL) {
			parsed, err := url.Parse(link)
			if err != nil || !isPublicWebURL(parsed) {
				continue
			}
			host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
			if home != nil && strings.EqualFold(host, strings.TrimSuffix(home.Hostname(), ".")) || sites[host] >= 2 {
				continue
			}
			// A homepage or article path is enough to find the feed. Do not
			// forward query values from saved links, such as tracking tokens.
			parsed.RawQuery, parsed.Fragment = "", ""
			parsed.ForceQuery = false
			key := FeedURLKey(parsed.String())
			if seen[key] {
				continue
			}
			seen[key] = true
			sites[host]++
			candidates = append(candidates, discoveryCandidate{URL: key, fromArticle: true})
			if len(candidates) == maxArticleLinks {
				break
			}
		}
	}
	return candidates
}

var nonPublicNetworks = []netip.Prefix{
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2002::/16"),
}

func isPublicIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.Zone() != "" {
		return false
	}
	for _, network := range nonPublicNetworks {
		if network.Contains(ip) {
			return false
		}
	}
	return true
}

func isPublicWebURL(u *url.URL) bool {
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if (u.Scheme != "http" && u.Scheme != "https") || u.User != nil ||
		(u.Port() != "" && !(u.Scheme == "http" && u.Port() == "80") && !(u.Scheme == "https" && u.Port() == "443")) {
		return false
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		return isPublicIP(ip)
	}
	return strings.Contains(host, ".") && !strings.HasSuffix(host, ".localhost") && !strings.HasSuffix(host, ".local")
}

// Public article-link probes use a dedicated transport. Dialing resolved public
// addresses directly keeps redirects and DNS changes from crossing into local
// networks. Skip these optional probes if an environment proxy would be used.
func articleLinkClient() *http.Client {
	client, _ := httputil.CreateHTTPClient("", HTTPClientTimeout)
	transport := client.Transport.(*http.Transport)
	dial := transport.DialContext
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, err
		}
		addresses, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
		if err != nil {
			return nil, err
		}
		dialErr := fmt.Errorf("no public destination for article link")
		for _, ip := range addresses {
			if isPublicIP(ip) {
				conn, err := dial(ctx, network, net.JoinHostPort(ip.String(), port))
				if err == nil {
					return conn, nil
				}
				dialErr = err
			}
		}
		return nil, dialErr
	}
	client.Transport = httputil.RoundTripFunc(func(req *http.Request) (*http.Response, error) {
		if !isPublicWebURL(req.URL) {
			return nil, fmt.Errorf("article link does not point to a public website")
		}
		if proxy, err := http.ProxyFromEnvironment(req); err != nil || proxy != nil {
			return nil, fmt.Errorf("article link cannot be verified through the proxy")
		}
		return transport.RoundTrip(req)
	})
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		req.Header.Del("Referer")
		if len(via) >= 5 {
			return errTooManyRedirects
		}
		return nil
	}
	return client
}
