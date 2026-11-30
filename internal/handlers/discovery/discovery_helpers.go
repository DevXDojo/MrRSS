package discovery

import (
	"context"
	"log"
	"time"

	"MrRSS/internal/discovery"
	"MrRSS/internal/handlers/core"
	"MrRSS/internal/models"
)

func discoverSubscription(ctx context.Context, h *core.Handler, feed models.Feed, progress discovery.ProgressCallback) ([]discovery.DiscoveredBlog, error) {
	articles, err := h.DB.ListDiscoveryArticles(ctx, feed.ID)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		log.Printf("Could not load stored articles for discovery: %v", err)
	}
	// Cached links need a direct, address-verified probe. If the user requires
	// a proxy, keep discovery on the existing site and friend-link path.
	enabled, _ := h.DB.GetSetting("proxy_enabled")
	followArticleLinks := !(feed.ProxyEnabled && (feed.ProxyURL != "" || enabled == "true"))
	return h.DiscoveryService.Discover(ctx, feed, articles, followArticleLinks, progress)
}

func subscribedFeedKeys(h *core.Handler) map[string]bool {
	urls, err := h.DB.GetAllFeedURLs()
	if err != nil {
		log.Printf("Could not load subscribed URLs for discovery: %v", err)
	}
	keys := make(map[string]bool, len(urls))
	for url := range urls {
		keys[discovery.FeedURLKey(url)] = true
	}
	return keys
}

func newDiscoveryRun(h *core.Handler, timeout time.Duration) (context.Context, *core.DiscoveryState) {
	parent := h.BackgroundContext
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	return ctx, &core.DiscoveryState{
		IsRunning: true,
		Cancel:    cancel,
		Progress:  discovery.Progress{Stage: "starting", Message: "Starting discovery"},
	}
}

type batchMatch struct {
	source string
	blog   discovery.DiscoveredBlog
}

type batchMatches map[string]batchMatch

func (matches batchMatches) add(source string, blogs []discovery.DiscoveredBlog, subscribed map[string]bool) {
	for _, blog := range blogs {
		key := discovery.FeedURLKey(blog.RSSFeed)
		previous, found := matches[key]
		if !subscribed[key] && (!found || blog.Relevance > previous.blog.Relevance) {
			matches[key] = batchMatch{source: source, blog: blog}
		}
	}
}

func (matches batchMatches) sorted() []discovery.DiscoveredBlog {
	blogs := make([]discovery.DiscoveredBlog, 0, len(matches))
	for _, match := range matches {
		blogs = append(blogs, match.blog)
	}
	discovery.SortDiscoveredFeeds(blogs)
	return blogs
}
