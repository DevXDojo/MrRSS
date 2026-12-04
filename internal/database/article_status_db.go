package database

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type ArticleBatchStatus string

const (
	ArticleBatchFavorite  ArticleBatchStatus = "favorite"
	ArticleBatchReadLater ArticleBatchStatus = "read_later"
)

// SetArticleBatchStatus applies an explicit target state and atomically queues
// any changed favorites for the configured reader service.
func (db *DB) SetArticleBatchStatus(ctx context.Context, ids []int64, status ArticleBatchStatus, value bool) (int64, error) {
	column := ""
	switch status {
	case ArticleBatchFavorite:
		column = "is_favorite"
	case ArticleBatchReadLater:
		column = "is_read_later"
	default:
		return 0, fmt.Errorf("unsupported article status")
	}
	if len(ids) == 0 {
		return 0, nil
	}
	select {
	case <-db.ready:
	case <-ctx.Done():
		return 0, ctx.Err()
	}
	args := make([]any, 0, len(ids)+1)
	args = append(args, value)
	for _, id := range ids {
		args = append(args, id)
	}
	selected := "(" + strings.Repeat("?,", len(ids)-1) + "?)"
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if status == ArticleBatchFavorite {
		action := SyncActionUnstar
		if value {
			action = SyncActionStar
		}
		eligible := ` FROM articles a
			JOIN feeds f ON f.id = a.feed_id
			JOIN settings s ON s.key = f.sync_provider || '_enabled' AND s.value = 'true'
			WHERE f.is_freshrss_source = 1 AND f.sync_provider IN ('freshrss', 'miniflux')
			AND a.is_favorite IS NOT ? AND a.id IN ` + selected
		// Reader sync groups queued items by action. Keep only the latest
		// pending favorite state for each changed article.
		_, err := tx.ExecContext(ctx, `DELETE FROM freshrss_sync_queue
			WHERE synced_at IS NULL AND sync_action IN (?, ?)
			AND article_id IN (SELECT a.id`+eligible+`)`,
			append([]any{SyncActionStar, SyncActionUnstar}, args...)...)
		if err != nil {
			return 0, fmt.Errorf("replace pending article favorites: %w", err)
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO freshrss_sync_queue (article_id, article_url, sync_action, created_at)
			SELECT a.id, a.url, ?, ?`+eligible,
			append([]any{action, time.Now().Unix()}, args...)...)
		if err != nil {
			return 0, fmt.Errorf("queue changed article favorites: %w", err)
		}
	}
	result, err := tx.ExecContext(ctx, `UPDATE articles SET `+column+` = ? WHERE id IN `+selected+
		` AND `+column+` IS NOT ?`, append(args, value)...)
	if err != nil {
		return 0, fmt.Errorf("update selected articles: %w", err)
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit selected article changes: %w", err)
	}
	return updated, nil
}

// MarkArticleRead marks an article as read or unread.
// Reading state and read-later membership are independent.
func (db *DB) MarkArticleRead(id int64, read bool) error {
	db.WaitForReady()
	isRead := 0
	if read {
		isRead = 1
	}
	_, err := db.Exec("UPDATE articles SET is_read = ? WHERE id = ?", isRead, id)
	return err
}

// ToggleFavorite toggles the favorite status of an article.
func (db *DB) ToggleFavorite(id int64) error {
	db.WaitForReady()
	// First get current state
	var isFav bool
	err := db.QueryRow("SELECT is_favorite FROM articles WHERE id = ?", id).Scan(&isFav)
	if err != nil {
		return err
	}
	_, err = db.Exec("UPDATE articles SET is_favorite = ? WHERE id = ?", !isFav, id)
	return err
}

// SetArticleFavorite sets the favorite status of an article.
func (db *DB) SetArticleFavorite(id int64, favorite bool) error {
	db.WaitForReady()
	_, err := db.Exec("UPDATE articles SET is_favorite = ? WHERE id = ?", favorite, id)
	return err
}

// ToggleArticleHidden toggles the is_hidden status of an article.
func (db *DB) ToggleArticleHidden(id int64) error {
	db.WaitForReady()
	// First get current state
	var isHidden bool
	err := db.QueryRow("SELECT is_hidden FROM articles WHERE id = ?", id).Scan(&isHidden)
	if err != nil {
		return err
	}
	_, err = db.Exec("UPDATE articles SET is_hidden = ? WHERE id = ?", !isHidden, id)
	return err
}

// SetArticleHidden sets the hidden status of an article.
func (db *DB) SetArticleHidden(id int64, hidden bool) error {
	db.WaitForReady()
	_, err := db.Exec("UPDATE articles SET is_hidden = ? WHERE id = ?", hidden, id)
	return err
}

// ToggleReadLater toggles the read later status of an article.
func (db *DB) ToggleReadLater(id int64) error {
	db.WaitForReady()
	// First get current state
	var isReadLater bool
	err := db.QueryRow("SELECT is_read_later FROM articles WHERE id = ?", id).Scan(&isReadLater)
	if err != nil {
		return err
	}
	_, err = db.Exec("UPDATE articles SET is_read_later = ? WHERE id = ?", !isReadLater, id)
	return err
}

// SetArticleReadLater sets the read later status of an article.
func (db *DB) SetArticleReadLater(id int64, readLater bool) error {
	db.WaitForReady()
	_, err := db.Exec("UPDATE articles SET is_read_later = ? WHERE id = ?", readLater, id)
	return err
}
