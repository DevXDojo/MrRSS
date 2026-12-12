package database

import (
	"context"

	"MrRSS/internal/localtext"
	"MrRSS/internal/utils/textutil"
)

func (db *DB) SuggestFeedCategory(ctx context.Context, source localtext.FeedSample) (string, error) {
	select {
	case <-db.ready:
	case <-ctx.Done():
		return "", ctx.Err()
	}
	rows, err := db.QueryContext(ctx, `
		SELECT f.category, COALESCE(f.title, ''), substr(COALESCE(f.description, ''), 1, 700),
			COALESCE((SELECT group_concat(sample.title, ' ') FROM (
				SELECT substr(a.title, 1, 250) AS title FROM articles a
				WHERE a.feed_id = f.id AND COALESCE(a.is_hidden, 0) = 0
				ORDER BY a.published_at DESC, a.id DESC LIMIT 5
			) sample), '')
		FROM feeds f WHERE trim(COALESCE(f.category, '')) <> ''
		ORDER BY f.id`)
	if err != nil {
		return "", err
	}
	var feeds []localtext.ClassifiedFeed
	for rows.Next() {
		var feed localtext.ClassifiedFeed
		if err := rows.Scan(&feed.Category, &feed.Title, &feed.Description, &feed.RecentTitles); err != nil {
			rows.Close()
			return "", err
		}
		feed.Description = textutil.ArticlePlainText(feed.Description)
		feeds = append(feeds, feed)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return "", err
	}
	return localtext.SuggestCategory(ctx, source, feeds)
}
