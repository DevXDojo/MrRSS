package discovery

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"MrRSS/internal/localtext"
	"MrRSS/internal/models"
	"MrRSS/internal/utils/textutil"

	"github.com/PuerkitoBio/goquery"
)

// DiscoverFromFeed discovers blogs from a feed's homepage
func (s *Service) DiscoverFromFeed(ctx context.Context, feedURL string) ([]DiscoveredBlog, error) {
	return s.DiscoverFromFeedWithProgress(ctx, feedURL, nil)
}

// DiscoverFromFeedWithProgress discovers blogs from a feed's homepage with progress updates
func (s *Service) DiscoverFromFeedWithProgress(ctx context.Context, feedURL string, progressCb ProgressCallback) ([]DiscoveredBlog, error) {
	return s.Discover(ctx, models.Feed{URL: feedURL}, nil, false, progressCb)
}

// Discover combines homepage links and a bounded set of public links already
// present in visible, locally stored articles for the source.
func (s *Service) Discover(ctx context.Context, source models.Feed, articles []models.DiscoveryArticle, followArticleLinks bool, progressCb ProgressCallback) ([]DiscoveredBlog, error) {
	// Report progress: fetching homepage
	if progressCb != nil {
		progressCb(Progress{
			Stage:   "fetching_homepage",
			Message: "Fetching homepage from feed",
			Detail:  source.URL,
		})
	}

	homepage, profile, sourceErr := s.discoveryProfile(ctx, source, articles)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	// Report progress: finding friend links
	if progressCb != nil && homepage != "" {
		progressCb(Progress{
			Stage:   "finding_friend_links",
			Message: "Searching for friend links",
			Detail:  homepage,
		})
	}

	var friendLinks []string
	var pageErr error
	if homepage != "" {
		friendLinks, pageErr = s.findFriendLinksWithProgress(ctx, homepage, progressCb)
	}
	seen := make(map[string]bool)
	candidates := make([]discoveryCandidate, 0, len(friendLinks))
	for _, link := range friendLinks {
		key := FeedURLKey(link)
		if !seen[key] {
			seen[key] = true
			candidates = append(candidates, discoveryCandidate{URL: link})
		}
	}
	if followArticleLinks {
		candidates = append(candidates, s.cachedArticleCandidates(articles, homepage, seen)...)
	}
	if len(candidates) == 0 {
		if pageErr != nil {
			return nil, fmt.Errorf("failed to find links on homepage: %w", pageErr)
		}
		if homepage == "" && sourceErr != nil {
			return nil, fmt.Errorf("failed to get homepage from feed: %w", sourceErr)
		}
		return []DiscoveredBlog{}, nil
	}

	// Report progress: checking RSS feeds
	if progressCb != nil {
		progressCb(Progress{
			Stage:   "checking_rss",
			Message: "Checking RSS feeds",
			Total:   len(candidates),
		})
	}

	// Discover RSS feeds from friend links (concurrent)
	discovered := s.discoverRSSFeedsWithProgress(ctx, candidates, progressCb)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rankCandidates(profile, discovered)
	discovered = UniqueDiscoveredFeeds(discovered, nil)

	return discovered, nil
}

func (s *Service) discoveryProfile(ctx context.Context, source models.Feed, articles []models.DiscoveryArticle) (string, localtext.FeedSample, error) {
	title := source.Title
	description := source.Description
	homepage := s.resolveURL(source.URL, source.Link)
	var titles []string
	for _, article := range articles {
		titles = append(titles, localtext.Limit(article.Title, 220))
	}
	var parseErr error
	if u, err := url.Parse(source.URL); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.User == nil {
		feed, err := s.feedParser.ParseURLWithContext(source.URL, ctx)
		parseErr = err
		if err == nil {
			if title == "" {
				title = feed.Title
			}
			if description == "" {
				description = feed.Description
			}
			if resolved := s.resolveURL(source.URL, feed.Link); resolved != "" {
				homepage = resolved
			}
			if homepage == "" {
				homepage = u.Scheme + "://" + u.Host
			}
			if len(titles) == 0 {
				for _, article := range recentFeedItems(feed.Items, 8) {
					titles = append(titles, localtext.Limit(article.Title, 220))
				}
			}
		}
	}
	return homepage, localtext.FeedSample{
		Title: title, Description: textutil.ArticlePlainText(localtext.Limit(description, 4096)),
		RecentTitles: strings.Join(titles, " "),
	}, parseErr
}

// fetchHTML fetches and parses HTML from a URL
func (s *Service) fetchHTML(ctx context.Context, urlStr string) (*goquery.Document, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", urlStr, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "MrRSS (Blog Discovery Bot)")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP error: %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, err
	}

	return doc, nil
}
