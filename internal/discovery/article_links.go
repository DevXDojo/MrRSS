package discovery

import (
	"fmt"
	"net"
	"net/http"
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
			if err != nil || !httputil.IsPublicWebURL(parsed) {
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

// Public article-link probes use a dedicated transport. Dialing resolved public
// addresses directly keeps redirects and DNS changes from crossing into local
// networks. Skip these optional probes if an environment proxy would be used.
func articleLinkClient() *http.Client {
	client, _ := httputil.CreateHTTPClient("", HTTPClientTimeout)
	transport := client.Transport.(*http.Transport)
	transport.DialContext = httputil.PublicDialContext(transport.DialContext)
	client.Transport = httputil.RoundTripFunc(func(req *http.Request) (*http.Response, error) {
		if !httputil.IsPublicWebURL(req.URL) {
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
