package discovery

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"MrRSS/internal/utils/httputil"
	"github.com/PuerkitoBio/goquery"
	"github.com/mmcdole/gofeed"
)

func (s *Service) discoverArticleLinkRSS(ctx context.Context, link string) (DiscoveredBlog, error) {
	ctx, cancel := context.WithTimeout(ctx, HTTPClientTimeout)
	defer cancel()

	data, pageURL, err := s.readArticleLink(ctx, link)
	if err != nil {
		pageURL = link
	}
	if feed := parseLinkedFeed(data); feed != nil {
		blog := buildDiscoveredBlog(feed, s.linkedFeedHomepage(feed, pageURL), pageURL, "")
		blog.FromArticle = true
		return blog, nil
	}

	page, err := url.Parse(pageURL)
	if err != nil || !httputil.IsPublicWebURL(page) {
		return DiscoveredBlog{}, errRSSFeedNotFound
	}
	origin := page.Scheme + "://" + page.Host
	seen := map[string]bool{FeedURLKey(pageURL): true}
	probe := func(candidate string) (DiscoveredBlog, bool) {
		key := FeedURLKey(candidate)
		if candidate == "" || seen[key] || ctx.Err() != nil {
			return DiscoveredBlog{}, false
		}
		seen[key] = true
		body, feedURL, err := s.readArticleLink(ctx, candidate)
		if err != nil {
			return DiscoveredBlog{}, false
		}
		feed := parseLinkedFeed(body)
		if feed == nil {
			return DiscoveredBlog{}, false
		}
		blog := buildDiscoveredBlog(feed, s.linkedFeedHomepage(feed, origin), feedURL, "")
		blog.FromArticle = true
		return blog, true
	}
	if blog, found := probe(s.linkedFeedURL(data, pageURL)); found {
		return blog, nil
	}
	if page.Path != "" && page.Path != "/" {
		if home, homeURL, err := s.readArticleLink(ctx, origin); err == nil {
			if blog, found := probe(s.linkedFeedURL(home, homeURL)); found {
				return blog, nil
			}
		}
	}
	for _, path := range []string{"/feed", "/rss.xml", "/atom.xml"} {
		if blog, found := probe(origin + path); found {
			return blog, nil
		}
	}
	return DiscoveredBlog{}, errRSSFeedNotFound
}

func (s *Service) linkedFeedHomepage(feed *gofeed.Feed, base string) string {
	if link := s.resolveURL(base, feed.Link); link != "" {
		if parsed, err := url.Parse(link); err == nil && httputil.IsPublicWebURL(parsed) {
			return link
		}
	}
	return base
}

func (s *Service) linkedFeedURL(body []byte, base string) string {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return ""
	}
	f := doc.Find("link[type='application/rss+xml'][href], link[type='application/atom+xml'][href]").First()
	href, _ := f.Attr("href")
	return s.resolveURL(base, href)
}

func parseLinkedFeed(data []byte) *gofeed.Feed {
	feed, err := gofeed.NewParser().Parse(bytes.NewReader(data))
	if err != nil || (feed.FeedType != "rss" && feed.FeedType != "atom") {
		return nil
	}
	return feed
}

func (s *Service) readArticleLink(ctx context.Context, link string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return nil, "", err
	}
	if !httputil.IsPublicWebURL(req.URL) {
		return nil, "", fmt.Errorf("invalid public article link")
	}
	req.Header.Set("User-Agent", "MrRSS (Blog Discovery Bot)")
	resp, err := s.articleClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("unexpected article link response status %d", resp.StatusCode)
	}
	const maxArticleLinkBody = 2 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxArticleLinkBody+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) > maxArticleLinkBody {
		return nil, "", fmt.Errorf("article link response is too large")
	}
	return data, resp.Request.URL.String(), nil
}
