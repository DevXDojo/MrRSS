package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

type FeedBatch struct {
	IDs      []int64 `json:"ids"`
	Action   string  `json:"action"`
	Category *string `json:"category,omitempty"`
	Tags     []int64 `json:"tags,omitempty"`
}

var ErrInvalidBatch = errors.New("invalid feed batch")
var ErrBatchChanged = errors.New("selected subscriptions or tags unavailable")

// ApplyFeedBatch edits only the requested fields. Verify the entire selection in
// the same transaction, so a stale selection cannot partially change the library.
func (db *DB) ApplyFeedBatch(ctx context.Context, b FeedBatch) error {
	if len(b.IDs) == 0 {
		return ErrInvalidBatch
	}
	switch b.Action {
	case "move":
		if b.Category == nil || len(*b.Category) > 4096 {
			return ErrInvalidBatch
		}
	case "add-tags":
		if len(b.Tags) == 0 || len(b.Tags) > 1000000/len(b.IDs) {
			return ErrInvalidBatch
		}
	case "image", "list", "delete":
	default:
		return ErrInvalidBatch
	}
	db.WaitForReady()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin feed batch: %w", err)
	}
	defer tx.Rollback()
	// JSON arrays avoid the SQLite bind parameter limit on large selections.
	idJSON, err := json.Marshal(b.IDs)
	if err != nil {
		return err
	}
	ids := string(idJSON)
	const selection = " IN (SELECT value FROM json_each(?))"
	var count int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM feeds WHERE COALESCE(is_freshrss_source, 0) = 0 AND id"+selection, ids).Scan(&count); err != nil {
		return fmt.Errorf("check subscriptions: %w", err)
	}
	if count != len(b.IDs) {
		return ErrBatchChanged
	}
	switch b.Action {
	case "move":
		_, err = tx.ExecContext(ctx, "UPDATE feeds SET category = ? WHERE id"+selection, *b.Category, ids)
	case "image", "list":
		_, err = tx.ExecContext(ctx, "UPDATE feeds SET is_image_mode = ? WHERE id"+selection, b.Action == "image", ids)
	case "add-tags":
		tags, marshalErr := json.Marshal(b.Tags)
		if marshalErr != nil {
			return marshalErr
		}
		if err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM tags WHERE id"+selection, string(tags)).Scan(&count); err != nil {
			return fmt.Errorf("check tags: %w", err)
		}
		if count != len(b.Tags) {
			return ErrBatchChanged
		}
		_, err = tx.ExecContext(ctx, `INSERT OR IGNORE INTO feed_tags (feed_id,tag_id)
           SELECT f.value, t.value FROM json_each(?) f CROSS JOIN json_each(?) t`, ids, string(tags))
	case "delete":
		if _, err = tx.ExecContext(ctx, "DELETE FROM articles WHERE feed_id"+selection, ids); err == nil {
			_, err = tx.ExecContext(ctx, "DELETE FROM feeds WHERE id"+selection, ids)
		}
	}
	if err != nil {
		return fmt.Errorf("apply feed batch: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit feed batch: %w", err)
	}
	return nil
}
