package database

import (
	"context"

	"MrRSS/internal/models"
)

// ListDiscoveryArticles reads a small sample of visible, already-stored articles.
func (db *DB) ListDiscoveryArticles(ctx context.Context, feedID int64) ([]models.DiscoveryArticle, error) {
	select {
	case <-db.ready:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	rows, err := db.QueryContext(ctx, `
		SELECT COALESCE(a.title, ''), COALESCE(a.url, ''),
		       substr(COALESCE(NULLIF(c.content, ''), a.original_summary, ''), 1, 65536)
		FROM articles a
		LEFT JOIN article_contents c ON c.article_id = a.id
		WHERE a.feed_id = ? AND COALESCE(a.is_hidden, 0) = 0
		ORDER BY a.published_at DESC, a.id DESC
		LIMIT 8`, feedID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []models.DiscoveryArticle
	for rows.Next() {
		var article models.DiscoveryArticle
		if err := rows.Scan(&article.Title, &article.URL, &article.HTML); err != nil {
			return nil, err
		}
		articles = append(articles, article)
	}
	return articles, rows.Err()
}
