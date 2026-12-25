package discovery

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"testing"

	"MrRSS/internal/models"
	"MrRSS/internal/utils/httputil"
)

func TestDiscoverFromStoredArticlesRanksAcrossLanguages(t *testing.T) {
	var mu sync.Mutex
	var visited []string
	articlePages := map[string]string{
		"https://sql.example/execution-plans": `<link type="application/rss+xml" href="/rss.xml">`,
		"https://sql.example/rss.xml": `<?xml version="1.0"?><rss version="2.0"><channel><title>SQL Performance Notes</title>
			<link>https://sql.example/</link><description>Query performance and indexing</description>
			<item><title>Reading execution plans and understanding transaction isolation</title></item>
			</channel></rss>`,
		"https://rail.example/rss.xml": `<?xml version="1.0"?><rss version="2.0"><channel><title>Plane and Train</title>
			<link>https://rail.example/</link><description>Railroad timetables, travel tips and low-cost flights</description>
			<item><title>Three days in Japan by train</title></item></channel></rss>`,
	}
	client := &http.Client{Transport: httputil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		mu.Lock()
		visited = append(visited, r.URL.String())
		mu.Unlock()
		body, found := articlePages[r.URL.String()]
		status := http.StatusOK
		if !found {
			status = http.StatusNotFound
		}
		return &http.Response{
			Body: io.NopCloser(strings.NewReader(body)), StatusCode: status, Header: http.Header{}, Request: r,
		}, nil
	})}
	s := NewService()
	s.articleClient = client
	blogs, err := s.Discover(t.Context(), models.Feed{URL: "script://reader", Title: "开源数据库与查询优化",
		Description: "索引、执行计划和事务隔离。"}, []models.DiscoveryArticle{{
		Title: "如何判断查询优化是否奏效",
		URL:   "https://source.example/article",
		HTML: `<nav><a href="https://navigation.example/">Nav</a></nav>
			<a href="https://rail.example/rss.xml">Travel blog</a>
			<a href="https://sql.example/execution-plans?utm_source=reader">SQL notes</a>
			<a href="https://sql.example/execution-plans#intro">Duplicate SQL notes</a>
			<a href="http://127.0.0.1/rss">Local</a>`,
	}}, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(blogs) != 2 || blogs[0].Name != "SQL Performance Notes" || !blogs[0].FromArticle ||
		blogs[0].MatchedFeed != "开源数据库与查询优化" {
		t.Fatalf("unexpected results: %+v", blogs)
	}
	mu.Lock()
	defer mu.Unlock()
	for _, target := range visited {
		if strings.Contains(target, "utm_") || strings.Contains(target, "navigation.example") || strings.Contains(target, "127.0.0.1") {
			t.Errorf("unexpected probe: %s", target)
		}
	}
}

func TestCachedArticleCandidatesAreBounded(t *testing.T) {
	var html strings.Builder
	for i := range 30 {
		fmt.Fprintf(&html, `<a href="https://topic%d.example/">Candidate</a>`, i)
	}
	got := NewService().cachedArticleCandidates([]models.DiscoveryArticle{{
		URL: "https://source.example/post", HTML: html.String(),
	}}, "", map[string]bool{})
	if len(got) != maxArticleLinks {
		t.Fatalf("collected %d candidates, want %d", len(got), maxArticleLinks)
	}
}

func TestArticleProbeRejectsLocalDestinations(t *testing.T) {
	for _, literal := range []string{"127.0.0.1", "192.168.1.5", "100.64.0.1", "169.254.169.254", "::1", "::ffff:10.0.0.1", "64:ff9b::a00:1"} {
		if httputil.IsPublicIP(netip.MustParseAddr(literal)) {
			t.Errorf("accepted non-public IP %s", literal)
		}
	}
	client := articleLinkClient()
	for _, target := range []string{
		"http://127.0.0.1/feed", "http://host.local/feed", "http://user@example.org/feed", "http://example.org:8080/feed",
	} {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, target, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = client.Transport.RoundTrip(req); err == nil || !strings.Contains(err.Error(), "public website") {
			t.Errorf("unexpected result for %s: %v", target, err)
		}
	}
}

func TestVerifiedFeedDedupRetainsDistinctQueryFeeds(t *testing.T) {
	feeds := []DiscoveredBlog{
		{RSSFeed: "https://Example.org:443/rss?topic=go#top", Relevance: .8},
		{RSSFeed: "https://example.org/rss?topic=go"},
		{RSSFeed: "https://example.org/rss?topic=rust", Relevance: .5},
		{RSSFeed: "https://example.org/rss?topic=news", Relevance: .4},
	}
	result := UniqueDiscoveredFeeds(feeds, map[string]bool{"https://example.org/rss?topic=news": true})
	if len(result) != 2 || result[0].Relevance != .8 || result[1].Relevance != .5 {
		t.Fatalf("unexpected results: %+v", result)
	}
}
