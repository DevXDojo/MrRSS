package discovery

import (
	"cmp"
	"slices"
	"strings"

	"MrRSS/internal/localtext"
)

func rankCandidates(source localtext.FeedSample, feeds []DiscoveredBlog) {
	profile, err := localtext.EmbedFeed(source)
	if err == nil && profile != (localtext.Vector{}) {
		for i := range feeds {
			feed := &feeds[i]
			var titles []string
			for _, article := range feed.RecentArticles {
				titles = append(titles, article.Title)
			}
			candidate, err := localtext.EmbedFeed(localtext.FeedSample{
				Title: feed.Name, Description: feed.description, RecentTitles: strings.Join(titles, " "),
			})
			if err != nil || candidate == (localtext.Vector{}) {
				continue
			}
			feed.Relevance = max(0, profile.Dot(candidate))
			if feed.Relevance >= 0.42 {
				feed.MatchedFeed = source.Title
			}
		}
	}
	SortDiscoveredFeeds(feeds)
}

// SortDiscoveredFeeds orders verified results by topic relevance with stable
// tie-breaking, independent of HTTP request completion and map iteration.
func SortDiscoveredFeeds(feeds []DiscoveredBlog) {
	slices.SortStableFunc(feeds, func(a, b DiscoveredBlog) int {
		if order := cmp.Compare(b.Relevance, a.Relevance); order != 0 {
			return order
		}
		return cmp.Compare(FeedURLKey(a.RSSFeed), FeedURLKey(b.RSSFeed))
	})
}

// UniqueDiscoveredFeeds keeps the highest-ranked entry for each unsubscribed feed.
// Feed candidates must already have been verified before they reach this step.
func UniqueDiscoveredFeeds(feeds []DiscoveredBlog, subscribed map[string]bool) []DiscoveredBlog {
	seen := make(map[string]bool, len(feeds))
	result := make([]DiscoveredBlog, 0, len(feeds))
	for _, feed := range feeds {
		key := FeedURLKey(feed.RSSFeed)
		if !subscribed[key] && !seen[key] {
			result = append(result, feed)
			seen[key] = true
		}
	}
	return result
}
