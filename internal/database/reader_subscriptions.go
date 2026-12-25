package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"MrRSS/internal/models"
)

var ErrSubscriptionConflict = errors.New("subscription changed or already linked")

// Queue only newly added feeds. Existing local feeds never become eligible
// simply because a reader was enabled or its account was changed.
func (db *DB) QueueReaderSubscription(ctx context.Context, feed *models.Feed, provider, account string) error {
	if !ValidReaderProvider(provider) || account == "" {
		return ErrSubscriptionConflict
	}
	_, err := db.ExecContext(ctx, `INSERT OR IGNORE INTO reader_local_subscriptions(feed_id,provider,account,feed_url)
 SELECT id,?,?,url FROM feeds WHERE id=? AND url=? AND is_freshrss_source=0`, provider, account, feed.ID, feed.URL)
	return err
}

func (db *DB) PendingReaderSubscriptions(ctx context.Context, provider, account string) ([]int64, error) {
	rows, err := db.QueryContext(ctx, `SELECT f.id FROM reader_local_subscriptions l JOIN feeds f ON l.feed_id=f.id
 WHERE l.provider=? AND l.account=? AND l.linked=0 AND f.is_freshrss_source=0 AND f.url=l.feed_url ORDER BY f.id`, provider, account)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (db *DB) CancelReaderUploads(ctx context.Context, provider string) error {
	_, err := db.ExecContext(ctx, "DELETE FROM reader_local_subscriptions WHERE linked=0 AND provider<>?", provider)
	return err
}

func (db *DB) ReaderSubscriptionConflict(ctx context.Context, feed *models.Feed, provider string, remote bool) (bool, error) {
	var exists bool
	err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM feeds WHERE id<>? AND url=? AND is_freshrss_source=? AND (NOT ? OR sync_provider=?))`, feed.ID, feed.URL, remote, remote, provider).Scan(&exists)
	return exists, err
}

// Link only after the server returns a matching subscription with a stream ID.
// Keep the feed ID, articles, tags, read state and feed-specific options.
func (db *DB) LinkReaderSubscription(ctx context.Context, feed *models.Feed, provider, account, stream string) error {
	if !ValidReaderProvider(provider) || stream == "" || account == "" {
		return ErrSubscriptionConflict
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE feeds SET is_freshrss_source=1, sync_provider=?, freshrss_stream_id=?
 WHERE id=? AND url=? AND is_freshrss_source=0 AND NOT EXISTS (
 SELECT 1 FROM feeds WHERE is_freshrss_source=1 AND sync_provider=? AND (url=? OR freshrss_stream_id=?))`, provider, stream, feed.ID, feed.URL, provider, feed.URL, stream)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return ErrSubscriptionConflict
	}
	if _, err = tx.ExecContext(ctx, `INSERT OR REPLACE INTO reader_local_subscriptions(feed_id,provider,account,feed_url,linked)
 VALUES(?,?,?,?,1)`, feed.ID, provider, account, feed.URL); err != nil {
		return err
	}
	return tx.Commit()
}

func (db *DB) LocalReaderLinks(ctx context.Context, provider string) (map[int64]string, error) {
	rows, err := db.QueryContext(ctx, "SELECT feed_id,account FROM reader_local_subscriptions WHERE provider=? AND linked=1", provider)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	links := make(map[int64]string)
	for rows.Next() {
		var id int64
		var account string
		if err := rows.Scan(&id, &account); err != nil {
			return nil, err
		}
		links[id] = account
	}
	return links, rows.Err()
}

// A confirmed unsubscribe keeps a readable local subscription. Never reuse
// remote item IDs or send queued article edits after switching ownership.
func (db *DB) DetachReaderSubscription(ctx context.Context, feed *models.Feed) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := detachReaderFeed(ctx, tx, feed.ID, feed.SyncProvider); err != nil {
		return err
	}
	return tx.Commit()
}

func detachReaderFeed(ctx context.Context, tx *sql.Tx, id int64, provider string) error {
	result, err := tx.ExecContext(ctx, `UPDATE feeds SET is_freshrss_source=0,sync_provider='freshrss',freshrss_stream_id=''
 WHERE id=? AND is_freshrss_source=1 AND sync_provider=? AND NOT EXISTS (
 SELECT 1 FROM feeds other WHERE other.is_freshrss_source=0 AND other.url=feeds.url)`, id, provider)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return ErrSubscriptionConflict
	}
	for _, q := range []string{
		"DELETE FROM freshrss_sync_queue WHERE article_id IN (SELECT id FROM articles WHERE feed_id=?)",
		`UPDATE OR IGNORE articles SET unique_id=(SELECT local_key FROM reader_local_article_keys WHERE article_id=articles.id)
		WHERE feed_id=? AND id IN (SELECT article_id FROM reader_local_article_keys)`,
		"DELETE FROM reader_local_article_keys WHERE article_id IN (SELECT id FROM articles WHERE feed_id=?)",
		"UPDATE articles SET freshrss_item_id='' WHERE feed_id=?",
		"DELETE FROM reader_local_subscriptions WHERE feed_id=?",
	} {
		if _, err := tx.ExecContext(ctx, q, id); err != nil {
			return fmt.Errorf("detach subscription: %w", err)
		}
	}
	return nil
}

// Adopt a single unambiguous local row, keeping its original key for detachment.
// Ambiguous links must never collapse two remote items onto the same article.
func (db *DB) AdoptReaderItem(ctx context.Context, feedID int64, itemID, link, title string) (*Article, error) {
	if itemID == "" || link == "" || title == "" {
		return nil, sql.ErrNoRows
	}
	var a Article
	var oldKey string
	err := db.QueryRowContext(ctx, `SELECT id,is_read,is_favorite,unique_id FROM articles
 WHERE feed_id=? AND url=? AND title=? AND COALESCE(freshrss_item_id,'')=''
 GROUP BY feed_id HAVING COUNT(*)=1`, feedID, link, title).Scan(&a.ID, &a.IsRead, &a.IsFavorite, &oldKey)
	if err != nil {
		return nil, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	key := articleUniqueID(&models.Article{FeedID: feedID, FreshRSSItemID: itemID})
	if _, err = tx.ExecContext(ctx, "INSERT INTO reader_local_article_keys(article_id,local_key) VALUES (?,?)", a.ID, oldKey); err != nil {
		return nil, err
	}
	result, err := tx.ExecContext(ctx, `UPDATE articles SET unique_id=?,freshrss_item_id=? WHERE id=? AND unique_id=?
 AND EXISTS(SELECT 1 FROM reader_local_subscriptions WHERE feed_id=? AND linked=1)`, key, itemID, a.ID, oldKey, feedID)
	if err != nil {
		return nil, err
	}
	if n, _ := result.RowsAffected(); n != 1 {
		return nil, ErrSubscriptionConflict
	}
	a.FreshRSSItemID = itemID
	for _, change := range []struct {
		keep             bool
		action, opposite SyncAction
	}{
		{a.IsRead, SyncActionMarkRead, SyncActionMarkUnread}, {a.IsFavorite, SyncActionStar, SyncActionUnstar},
	} {
		if !change.keep {
			continue
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO freshrss_sync_queue(article_id,article_url,sync_action,created_at)
  SELECT ?,?,?,? WHERE NOT EXISTS (SELECT 1 FROM freshrss_sync_queue WHERE article_id=? AND synced_at IS NULL AND sync_action IN (?,?))`,
			a.ID, link, change.action, time.Now().Unix(), a.ID, change.action, change.opposite); err != nil {
			return nil, err
		}
	}
	return &a, tx.Commit()
}
