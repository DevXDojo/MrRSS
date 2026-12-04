package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"MrRSS/internal/models"

	"modernc.org/sqlite"
)

const saveArticlesMaxAttempts = 3

var saveArticlesRetryDelays = [...]time.Duration{
	100 * time.Millisecond,
	250 * time.Millisecond,
}

// SaveArticle saves a single article to the database.
func (db *DB) SaveArticle(article *models.Article) error {
	db.WaitForReady()

	// Generate unique_id for deduplication
	uniqueID := articleUniqueID(article)
	query := `INSERT OR IGNORE INTO articles (feed_id, title, url, image_url, audio_url, video_url, published_at, translated_title, is_read, is_favorite, is_hidden, is_read_later, summary, original_summary, unique_id, author, freshrss_item_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := db.Exec(query, article.FeedID, article.Title, article.URL, article.ImageURL, article.AudioURL, article.VideoURL, article.PublishedAt, article.TranslatedTitle, article.IsRead, article.IsFavorite, article.IsHidden, article.IsReadLater, article.Summary, article.OriginalSummary, uniqueID, article.Author, article.FreshRSSItemID)
	if err == nil {
		if changed, countErr := result.RowsAffected(); countErr == nil && changed > 0 {
			db.articleRevision.Add(1)
		}
	}
	return err
}

// SaveArticles saves multiple articles in a transaction.
// Cleanup is scheduled by the fetcher after refresh tasks, never by individual saves.
func (db *DB) SaveArticles(ctx context.Context, articles []*models.Article) error {
	db.WaitForReady()

	for attempt := 1; attempt <= saveArticlesMaxAttempts; attempt++ {
		err := db.saveArticlesOnce(ctx, articles)
		if err == nil {
			return nil
		}
		if !isRetryableSQLiteWriteError(err) || attempt == saveArticlesMaxAttempts {
			return fmt.Errorf("save %d articles after %d attempt(s): %w", len(articles), attempt, err)
		}

		delay := saveArticlesRetryDelays[attempt-1]
		log.Printf(
			"SaveArticles write contention on attempt %d/%d; retrying in %s: %v",
			attempt,
			saveArticlesMaxAttempts,
			delay,
			err,
		)
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return fmt.Errorf("save %d articles while waiting to retry: %w", len(articles), ctx.Err())
		case <-timer.C:
		}
	}

	return fmt.Errorf("save %d articles: retry attempts exhausted", len(articles))
}

// saveArticlesOnce performs one all-or-nothing transaction. Any error aborts
// the batch so callers never observe a successful partial refresh.
func (db *DB) saveArticlesOnce(ctx context.Context, articles []*models.Article) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Use DO UPDATE instead of INSERT OR REPLACE because REPLACE deletes the
	// existing row before inserting a new one. With foreign keys enabled, that
	// implicit delete would cascade to article contents and chat history.
	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO articles (
			feed_id, title, url, image_url, audio_url, video_url, published_at,
			translated_title, is_read, is_favorite, is_hidden, is_read_later,
			summary, original_summary, unique_id, author, freshrss_item_id
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(unique_id) DO UPDATE SET
			feed_id = excluded.feed_id,
			title = excluded.title,
			url = excluded.url,
			image_url = excluded.image_url,
			audio_url = excluded.audio_url,
			video_url = excluded.video_url,
			published_at = CASE WHEN ? THEN excluded.published_at ELSE articles.published_at END,
			translated_title = COALESCE(NULLIF(excluded.translated_title, ''), articles.translated_title),
			is_read = excluded.is_read,
			is_favorite = excluded.is_favorite,
			is_hidden = excluded.is_hidden,
			is_read_later = excluded.is_read_later,
			original_summary = excluded.original_summary,
			author = excluded.author,
			freshrss_item_id = COALESCE(NULLIF(excluded.freshrss_item_id, ''), articles.freshrss_item_id)
	`)
	if err != nil {
		return fmt.Errorf("prepare article upsert: %w", err)
	}
	defer stmt.Close()

	// When multiple new identities share a link, use a unique title match
	// before adopting an older row that did not distinguish their GUIDs.
	type linkTitle struct{ linkKey, title string }
	linkOwners := make(map[string]string)
	titleOwners := make(map[linkTitle]string)
	batchKeys := make([]articleKeys, len(articles))
	for i, article := range articles {
		keys := keysForArticle(article)
		batchKeys[i] = keys
		if keys.urlKey == "" {
			continue
		}
		if owner, exists := linkOwners[keys.urlKey]; !exists || owner == keys.current {
			linkOwners[keys.urlKey] = keys.current
		} else {
			linkOwners[keys.urlKey] = ""
		}
		entry := linkTitle{keys.urlKey, article.Title}
		if owner, exists := titleOwners[entry]; !exists || owner == keys.current {
			titleOwners[entry] = keys.current
		} else {
			titleOwners[entry] = ""
		}
	}

	for index, article := range articles {
		// Check context before each insert
		select {
		case <-ctx.Done():
			return fmt.Errorf("article %d/%d: %w", index+1, len(articles), ctx.Err())
		default:
		}

		keys := batchKeys[index]
		uniqueID := keys.current

		// Fetch the existing row to preserve user-controlled status fields and to
		// detect whether the article actually changed (for no-pubDate feeds).
		var existingIsRead, existingIsFavorite, existingIsHidden, existingIsReadLater int
		var existingTitle, existingURL, existingImageURL, existingAudioURL, existingVideoURL, existingOriginalSummary, existingAuthor string
		loadExisting := func() error {
			return tx.QueryRowContext(ctx, `
				SELECT is_read, is_favorite, is_hidden, is_read_later,
					COALESCE(title, ''), COALESCE(url, ''), COALESCE(image_url, ''),
					COALESCE(audio_url, ''), COALESCE(video_url, ''),
					COALESCE(original_summary, ''), COALESCE(author, '')
				FROM articles WHERE unique_id = ?`, uniqueID).Scan(
				&existingIsRead, &existingIsFavorite, &existingIsHidden, &existingIsReadLater,
				&existingTitle, &existingURL, &existingImageURL, &existingAudioURL, &existingVideoURL,
				&existingOriginalSummary, &existingAuthor)
		}
		err := loadExisting()
		if errors.Is(err, sql.ErrNoRows) && keys.urlKey != "" && (uniqueID != keys.urlKey || uniqueID != keys.oldKey) {
			sharedLink := linkOwners[keys.urlKey] != uniqueID
			// Even if the current batch has one entry at this URL, a
			// different GUID may have used it in an earlier refresh.
			matchTitle := sharedLink || strings.TrimSpace(article.FeedItemGUID) != ""
			if !sharedLink || titleOwners[linkTitle{keys.urlKey, article.Title}] == uniqueID {
				adopted, rekeyErr := rekeyLegacyArticle(ctx, tx, article, keys, matchTitle)
				if rekeyErr != nil {
					return fmt.Errorf("article %d/%d (feed %d): adopt existing identity: %w", index+1, len(articles), article.FeedID, rekeyErr)
				}
				if adopted {
					err = loadExisting()
				}
			}
		}
		isRead := article.IsRead
		isFavorite := article.IsFavorite
		isHidden := article.IsHidden
		isReadLater := article.IsReadLater
		// Articles with a real pubDate always update their published_at.
		updatePublishedAt := article.HasValidPublishedTime
		if err == nil {
			// Article exists, preserve its status
			isRead = existingIsRead == 1
			isFavorite = existingIsFavorite == 1
			isHidden = existingIsHidden == 1
			isReadLater = existingIsReadLater == 1
			// For articles without a pubDate, only move published_at to the current
			// time when the article actually changed (e.g. edited content); otherwise
			// keep the original time so it doesn't jump to the top on every refresh.
			articleChanged := article.Title != existingTitle ||
				article.URL != existingURL ||
				article.ImageURL != existingImageURL ||
				article.AudioURL != existingAudioURL ||
				article.VideoURL != existingVideoURL ||
				article.OriginalSummary != existingOriginalSummary ||
				article.Author != existingAuthor
			updatePublishedAt = article.HasValidPublishedTime || articleChanged
		} else if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf(
				"article %d/%d (feed %d): load existing state: %w",
				index+1,
				len(articles),
				article.FeedID,
				err,
			)
		}

		updateTime := 0
		if updatePublishedAt {
			updateTime = 1
		}
		_, err = stmt.ExecContext(ctx, article.FeedID, article.Title, article.URL, article.ImageURL, article.AudioURL, article.VideoURL, article.PublishedAt, article.TranslatedTitle, isRead, isFavorite, isHidden, isReadLater, article.Summary, article.OriginalSummary, uniqueID, article.Author, article.FreshRSSItemID, updateTime)
		if err != nil {
			return fmt.Errorf(
				"article %d/%d (feed %d): upsert: %w",
				index+1,
				len(articles),
				article.FeedID,
				err,
			)
		}
	}

	if err := stmt.Close(); err != nil {
		return fmt.Errorf("close article upsert statement: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	if len(articles) > 0 {
		db.articleRevision.Add(1)
	}
	return nil
}

func isRetryableSQLiteWriteError(err error) bool {
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) {
		return false
	}

	// SQLite extended result codes retain the primary result in the low byte.
	// This covers SQLITE_BUSY (5), SQLITE_LOCKED (6), and variants such as
	// SQLITE_BUSY_SNAPSHOT (517).
	primaryCode := sqliteErr.Code() & 0xff
	return primaryCode == 5 || primaryCode == 6
}

// GetArticles retrieves articles with filtering, pagination, and sorting.
// Optimized to filter feeds first for category queries, reducing JOIN overhead.
func (db *DB) GetArticles(filter string, feedID int64, category string, showHidden bool, limit, offset int) ([]models.Article, error) {
	return db.GetArticlesWithUnreadFilterSorted(filter, feedID, category, showHidden, false, "newest", limit, offset)
}

// GetArticlesWithUnreadFilter returns articles with optional read-state filtering.
func (db *DB) GetArticlesWithUnreadFilter(filter string, feedID int64, category string, showHidden bool, onlyUnread bool, limit, offset int) ([]models.Article, error) {
	return db.GetArticlesWithUnreadFilterSorted(filter, feedID, category, showHidden, onlyUnread, "newest", limit, offset)
}

// GetArticlesWithUnreadFilterSorted returns articles in a validated publication-time order.
func (db *DB) GetArticlesWithUnreadFilterSorted(filter string, feedID int64, category string, showHidden bool, onlyUnread bool, sortOrder string, limit, offset int, groupBy ...string) ([]models.Article, error) {
	var feedIDs []int64
	if feedID > 0 {
		feedIDs = []int64{feedID}
	}
	group := ""
	if len(groupBy) > 0 {
		group = groupBy[0]
	}
	return db.ListArticles(context.Background(), filter, feedIDs, category, showHidden, onlyUnread, false, sortOrder, group, limit, offset)
}

// ListArticles filters and sorts before applying the page limit.
func (db *DB) ListArticles(ctx context.Context, filter string, feedIDs []int64, category string, showHidden, onlyUnread, includeOriginalSummary bool, sortOrder, groupBy string, limit, offset int) ([]models.Article, error) {
	select {
	case <-db.ready:
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	// Optimization: For category queries, first get the feed IDs, then query articles
	// This avoids JOINing all articles and then filtering by category
	feedIDFilter := feedIDs

	if category != "" {
		var categoryQuery string
		var categoryArgs []interface{}

		if category == "\x00" {
			// Special value "\x00" means explicit uncategorized filtering
			categoryQuery = "SELECT id FROM feeds WHERE category IS NULL OR category = ''"
		} else {
			// Simple prefix match for category hierarchy
			categoryQuery = "SELECT id FROM feeds WHERE category = ? OR category LIKE ?"
			categoryArgs = []interface{}{category, category + "/%"}
		}

		rows, err := db.QueryContext(ctx, categoryQuery, categoryArgs...)
		if err != nil {
			return nil, fmt.Errorf("failed to query feeds by category: %w", err)
		}
		defer rows.Close()
		feedIDFilter = nil

		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				log.Println("Error scanning feed ID:", err)
				continue
			}
			feedIDFilter = append(feedIDFilter, id)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}

		// If no feeds found in this category, return empty result early
		if len(feedIDFilter) == 0 {
			return []models.Article{}, nil
		}

	}

	// Build the main query
	originalSummary := "NULL"
	contentJoin := ""
	if includeOriginalSummary {
		originalSummary = "COALESCE(NULLIF(a.original_summary, ''), substr(c.content, 1, 1500), '')"
		contentJoin = "\n\t\tLEFT JOIN article_contents c ON a.id = c.article_id"
	}
	baseQuery := `
		SELECT a.id, a.feed_id, a.title, a.url, a.image_url, a.audio_url, a.video_url, a.published_at, a.is_read, a.is_favorite, a.is_hidden, a.is_read_later, a.translated_title, a.summary, a.freshrss_item_id, f.title, a.author, ` + originalSummary + `
		FROM articles a
		JOIN feeds f ON a.feed_id = f.id` + contentJoin + `
	`
	var args []interface{}
	whereClauses := []string{}

	// Always filter hidden articles unless showHidden is true
	if !showHidden {
		whereClauses = append(whereClauses, "a.is_hidden = 0")
	}

	switch filter {
	case "unread":
		whereClauses = append(whereClauses, "a.is_read = 0")
		// Exclude feeds marked as hide_from_timeline when viewing unread (unless specific feed/category selected)
		if len(feedIDFilter) == 0 {
			whereClauses = append(whereClauses, "COALESCE(f.hide_from_timeline, 0) = 0")
		}
	case "favorites":
		whereClauses = append(whereClauses, "a.is_favorite = 1")
	case "readLater":
		whereClauses = append(whereClauses, "a.is_read_later = 1")
	case "all":
		// Exclude feeds marked as hide_from_timeline when viewing all articles (unless specific feed/category selected)
		if len(feedIDFilter) == 0 {
			whereClauses = append(whereClauses, "COALESCE(f.hide_from_timeline, 0) = 0")
		}
	}

	if onlyUnread && filter != "unread" && filter != "favorites" {
		whereClauses = append(whereClauses, "a.is_read = 0")
	}

	// Apply feed ID filter
	if len(feedIDFilter) > 0 {
		// Use optimized IN clause with pre-filtered feed IDs
		placeholders := make([]string, len(feedIDFilter))
		for i, id := range feedIDFilter {
			placeholders[i] = "?"
			args = append(args, id)
		}
		whereClauses = append(whereClauses, "a.feed_id IN ("+strings.Join(placeholders, ",")+")")
	}

	query := baseQuery
	if len(whereClauses) > 0 {
		query += " WHERE " + whereClauses[0]
		for i := 1; i < len(whereClauses); i++ {
			query += " AND " + whereClauses[i]
		}
	}
	direction := "DESC"
	if sortOrder == "oldest" {
		direction = "ASC"
	}
	query += " ORDER BY "
	// Group before LIMIT/OFFSET so a feed stays contiguous across page boundaries.
	// IDs provide stable group order, independent of duplicate or renamed titles.
	if groupBy == "feed" {
		query += "a.feed_id ASC, "
	}
	query += "a.published_at " + direction + ", a.id " + direction + " LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []models.Article
	for rows.Next() {
		var a models.Article
		var imageURL, audioURL, videoURL, translatedTitle, summary, freshrssItemID, author, original sql.NullString
		var publishedAt sql.NullTime
		if err := rows.Scan(&a.ID, &a.FeedID, &a.Title, &a.URL, &imageURL, &audioURL, &videoURL, &publishedAt, &a.IsRead, &a.IsFavorite, &a.IsHidden, &a.IsReadLater, &translatedTitle, &summary, &freshrssItemID, &a.FeedTitle, &author, &original); err != nil {
			log.Println("Error scanning article:", err)
			continue
		}
		a.ImageURL = imageURL.String
		a.AudioURL = audioURL.String
		a.VideoURL = videoURL.String
		if publishedAt.Valid {
			a.PublishedAt = publishedAt.Time
		} else {
			a.PublishedAt = time.Time{}
		}
		a.TranslatedTitle = translatedTitle.String
		a.Summary = summary.String
		a.OriginalSummary = original.String
		a.FreshRSSItemID = freshrssItemID.String
		a.Author = author.String
		articles = append(articles, a)
	}
	return articles, rows.Err()
}

// GetArticleByID retrieves a single article by its ID.
// This is more efficient than GetArticles when you only need one article.
func (db *DB) GetArticleByID(id int64) (*models.Article, error) {
	return db.GetArticleByIDContext(context.Background(), id)
}

func (db *DB) GetArticleByIDContext(ctx context.Context, id int64) (*models.Article, error) {
	select {
	case <-db.ready:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	query := `
		SELECT a.id, a.feed_id, a.title, a.url, a.image_url, a.audio_url, a.video_url, a.published_at, a.is_read, a.is_favorite, a.is_hidden, a.is_read_later, a.translated_title, a.summary, a.freshrss_item_id, f.title, a.author, a.original_summary
		FROM articles a
		JOIN feeds f ON a.feed_id = f.id
		WHERE a.id = ?
	`
	row := db.QueryRowContext(ctx, query, id)

	var a models.Article
	var imageURL, audioURL, videoURL, translatedTitle, summary, freshrssItemID, author, originalSummary sql.NullString
	var publishedAt sql.NullTime
	if err := row.Scan(&a.ID, &a.FeedID, &a.Title, &a.URL, &imageURL, &audioURL, &videoURL, &publishedAt, &a.IsRead, &a.IsFavorite, &a.IsHidden, &a.IsReadLater, &translatedTitle, &summary, &freshrssItemID, &a.FeedTitle, &author, &originalSummary); err != nil {
		return nil, err
	}
	a.ImageURL = imageURL.String
	a.AudioURL = audioURL.String
	a.VideoURL = videoURL.String
	if publishedAt.Valid {
		a.PublishedAt = publishedAt.Time
	} else {
		a.PublishedAt = time.Time{}
	}
	a.TranslatedTitle = translatedTitle.String
	a.Summary = summary.String
	a.FreshRSSItemID = freshrssItemID.String
	a.Author = author.String
	a.OriginalSummary = originalSummary.String
	return &a, nil
}

// GetArticlesByIDs retrieves multiple articles by their IDs
func (db *DB) GetArticlesByIDs(ids []int64) ([]models.Article, error) {
	return db.getArticlesByIDs(context.Background(), ids, false)
}

func (db *DB) getArticlesByIDs(ctx context.Context, ids []int64, includeOriginalSummary bool) ([]models.Article, error) {
	select {
	case <-db.ready:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if len(ids) == 0 {
		return []models.Article{}, nil
	}

	// Build placeholder string for IN clause
	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}

	originalSummary := "NULL"
	if includeOriginalSummary {
		originalSummary = "a.original_summary"
	}
	query := `
		SELECT a.id, a.feed_id, a.title, a.url, a.image_url, a.audio_url, a.video_url, a.published_at, a.is_read, a.is_favorite, a.is_hidden, a.is_read_later, a.translated_title, a.summary, a.freshrss_item_id, f.title, a.author, ` + originalSummary + `
		FROM articles a
		JOIN feeds f ON a.feed_id = f.id
		WHERE a.id IN (` + strings.Join(placeholders, ",") + `)
	`

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	articles := []models.Article{}
	for rows.Next() {
		var a models.Article
		var imageURL, audioURL, videoURL, translatedTitle, summary, freshrssItemID, author, original sql.NullString
		var publishedAt sql.NullTime

		err := rows.Scan(&a.ID, &a.FeedID, &a.Title, &a.URL, &imageURL, &audioURL, &videoURL, &publishedAt, &a.IsRead, &a.IsFavorite, &a.IsHidden, &a.IsReadLater, &translatedTitle, &summary, &freshrssItemID, &a.FeedTitle, &author, &original)
		if err != nil {
			return nil, err
		}

		a.ImageURL = imageURL.String
		a.AudioURL = audioURL.String
		a.VideoURL = videoURL.String
		if publishedAt.Valid {
			a.PublishedAt = publishedAt.Time
		} else {
			a.PublishedAt = time.Time{}
		}
		a.TranslatedTitle = translatedTitle.String
		a.Summary = summary.String
		a.FreshRSSItemID = freshrssItemID.String
		a.Author = author.String
		a.OriginalSummary = original.String

		articles = append(articles, a)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return articles, nil
}
