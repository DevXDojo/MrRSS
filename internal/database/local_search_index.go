package database

import (
	"context"
	"fmt"
	"strings"

	"MrRSS/internal/localtext"
	"MrRSS/internal/utils/textutil"
)

const localSearchSchema = `
CREATE TABLE IF NOT EXISTS local_search_pending (
	article_id INTEGER PRIMARY KEY REFERENCES articles(id) ON DELETE CASCADE,
	revision INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS local_search_vectors (
	article_id INTEGER PRIMARY KEY REFERENCES articles(id) ON DELETE CASCADE,
	embedding BLOB NOT NULL
);
CREATE VIRTUAL TABLE IF NOT EXISTS local_search_fts USING fts5(title, body, tokenize='porter unicode61');

CREATE TRIGGER IF NOT EXISTS local_search_article_insert AFTER INSERT ON articles BEGIN
	INSERT INTO local_search_pending(article_id) VALUES (new.id)
	ON CONFLICT(article_id) DO UPDATE SET revision = revision + 1;
END;
CREATE TRIGGER IF NOT EXISTS local_search_article_change
AFTER UPDATE OF title, original_summary, translated_title ON articles
WHEN new.title IS NOT old.title OR new.original_summary IS NOT old.original_summary
	OR new.translated_title IS NOT old.translated_title BEGIN
	INSERT INTO local_search_pending(article_id) VALUES (new.id)
	ON CONFLICT(article_id) DO UPDATE SET revision = revision + 1;
END;
CREATE TRIGGER IF NOT EXISTS local_search_article_delete AFTER DELETE ON articles BEGIN
	DELETE FROM local_search_fts WHERE rowid = old.id;
END;
CREATE TRIGGER IF NOT EXISTS local_search_content_insert AFTER INSERT ON article_contents BEGIN
	INSERT INTO local_search_pending(article_id) VALUES (new.article_id)
	ON CONFLICT(article_id) DO UPDATE SET revision = revision + 1;
END;
CREATE TRIGGER IF NOT EXISTS local_search_content_change AFTER UPDATE OF content ON article_contents
WHEN new.content IS NOT old.content BEGIN
	INSERT INTO local_search_pending(article_id) VALUES (new.article_id)
	ON CONFLICT(article_id) DO UPDATE SET revision = revision + 1;
END;
CREATE TRIGGER IF NOT EXISTS local_search_content_delete AFTER DELETE ON article_contents
WHEN EXISTS (SELECT 1 FROM articles WHERE id = old.article_id) BEGIN
	INSERT INTO local_search_pending(article_id) VALUES (old.article_id)
	ON CONFLICT(article_id) DO UPDATE SET revision = revision + 1;
END;

INSERT INTO local_search_pending(article_id)
SELECT a.id FROM articles a WHERE NOT EXISTS (SELECT 1 FROM local_search_vectors v WHERE v.article_id = a.id)
ON CONFLICT(article_id) DO NOTHING;
`

func (db *DB) ensureLocalSearchIndex(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-db.ready:
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case db.localSearchGate <- struct{}{}:
		defer func() { <-db.localSearchGate }()
	}
	if !db.localSearchReady {
		if err := db.initLocalSearchIndex(ctx); err != nil {
			return fmt.Errorf("initialize article search index: %w", err)
		}
		db.localSearchReady = true
	}
	for {
		count, err := db.indexLocalSearchBatch(ctx)
		if err != nil {
			return fmt.Errorf("index article search batch: %w", err)
		}
		if count == 0 {
			return nil
		}
	}
}

func (db *DB) initLocalSearchIndex(ctx context.Context) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, localSearchSchema); err != nil {
		return err
	}
	return tx.Commit()
}

type localIndexEntry struct {
	id, revision         int64
	title, body, content string
	vector               []byte
}

func (db *DB) indexLocalSearchBatch(ctx context.Context) (int, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT a.id, p.revision, COALESCE(a.title, '') || ' ' || COALESCE(a.translated_title, ''),
			substr(COALESCE(a.original_summary, ''), 1, 2000), substr(COALESCE(c.content, ''), 1, 4000)
		FROM local_search_pending p
		JOIN articles a ON a.id = p.article_id
		LEFT JOIN article_contents c ON c.article_id = a.id
		ORDER BY p.article_id LIMIT 128`)
	if err != nil {
		return 0, err
	}
	var entries []localIndexEntry
	for rows.Next() {
		var entry localIndexEntry
		if err := rows.Scan(&entry.id, &entry.revision, &entry.title, &entry.body, &entry.content); err != nil {
			rows.Close()
			return 0, err
		}
		entries = append(entries, entry)
	}
	err = rows.Err()
	rows.Close()
	if err != nil || len(entries) == 0 {
		return 0, err
	}
	for i := range entries {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		entry := &entries[i]
		entry.title = textutil.ArticlePlainText(localtext.Limit(entry.title, 1000))
		entry.body = textutil.ArticlePlainText(entry.body)
		entry.content = textutil.ArticlePlainText(entry.content)
		body := entry.body
		if len([]rune(body)) < 24 {
			body += " " + entry.content
		}
		titleVector, err := localtext.Embed(entry.title)
		if err != nil {
			return 0, err
		}
		bodyVector, err := localtext.Embed(body)
		if err != nil {
			return 0, err
		}
		entry.vector = localtext.Blend(titleVector, bodyVector).Packed()
		entry.title = strings.Join(localtext.Terms(entry.title), " ")
		entry.body = strings.Join(localtext.Terms(entry.body+" "+entry.content), " ")
	}
	return len(entries), db.writeLocalSearchBatch(ctx, entries)
}

func (db *DB) writeLocalSearchBatch(ctx context.Context, entries []localIndexEntry) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, entry := range entries {
		accepted, err := tx.ExecContext(ctx, "DELETE FROM local_search_pending WHERE article_id = ? AND revision = ?", entry.id, entry.revision)
		if err != nil {
			return err
		}
		changed, err := accepted.RowsAffected()
		if err != nil {
			return err
		}
		if changed == 0 {
			continue
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM local_search_fts WHERE rowid = ?", entry.id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO local_search_fts(rowid, title, body) VALUES (?, ?, ?)", entry.id, entry.title, entry.body); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO local_search_vectors(article_id, embedding) VALUES (?, ?)
			ON CONFLICT(article_id) DO UPDATE SET embedding = excluded.embedding`, entry.id, entry.vector); err != nil {
			return err
		}
	}
	return tx.Commit()
}
