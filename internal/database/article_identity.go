package database

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"strings"

	"MrRSS/internal/models"
	"MrRSS/internal/utils/urlutil"
)

type articleKeys struct {
	current string
	urlKey  string
	oldKey  string
	link    string
	cnki    bool
}

func articleUniqueID(article *models.Article) string {
	return keysForArticle(article).current
}

func keysForArticle(article *models.Article) articleKeys {
	keyFor := func(identity string) string {
		return urlutil.GenerateArticleUniqueID(article.Title, article.FeedID, article.PublishedAt, article.HasValidPublishedTime, identity)
	}
	if article.FreshRSSItemID != "" {
		return articleKeys{current: keyFor("item:" + article.FreshRSSItemID)}
	}

	link, oldLink := articleIdentityURLs(article.URL)
	keys := articleKeys{link: link}
	if link == "" {
		keys.urlKey = keyFor("")
	} else {
		keys.urlKey = keyFor("url:" + link)
	}
	keys.current, keys.oldKey = keys.urlKey, keys.urlKey
	if oldLink != link {
		keys.oldKey = keyFor("url:" + oldLink)
	}
	if guid := strings.TrimSpace(article.FeedItemGUID); guid != "" {
		keys.current = keyFor("guid:" + guid)
	} else if article.HasValidPublishedTime && strings.TrimSpace(article.Title) != "" && rotatingCNKILink(link) {
		// CNKI regenerates the opaque v parameter on each fetch. Keep the
		// latest usable URL, but identify the paper within its journal feed.
		keys.cnki = true
		keys.current = keyFor(fmt.Sprintf("cnki:%q:%q:%d", article.Title, article.Author, article.PublishedAt.Unix()))
	}
	return keys
}

func rotatingCNKILink(link string) bool {
	if !strings.Contains(link, "kns.cnki.net/") {
		return false
	}
	u, err := url.Parse(link)
	return err == nil && u.Host == "kns.cnki.net" && u.Path == "/kcms2/article/abstract" &&
		len(u.Query()) == 1 && u.Query().Get("v") != ""
}

func articleIdentityURLs(raw string) (link, oldLink string) {
	raw = strings.TrimSpace(raw)
	parsed, err := url.Parse(raw)
	if raw == "" || err != nil {
		return raw, raw
	}
	// Strip tracking parameters without removing parameters that identify posts.
	parsed.Host = strings.ToLower(parsed.Host)
	query := parsed.Query()
	for key := range query {
		lower := strings.ToLower(key)
		if strings.HasPrefix(lower, "utm_") || lower == "fbclid" || lower == "gclid" {
			query.Del(key)
		}
	}
	parsed.RawQuery = query.Encode()
	fragment := parsed.Fragment
	// Hash routes such as #/post, #!/post and #2026-11-30/report select
	// different pages. Keep treating ordinary anchors as part of one page.
	if strings.HasPrefix(fragment, ":~:") || (!strings.HasPrefix(fragment, "!") && !strings.Contains(fragment, "/")) {
		parsed.Fragment, parsed.RawFragment = "", ""
	}
	link = parsed.String()
	parsed.Fragment, parsed.RawFragment = "", ""
	return link, parsed.String()
}

// rekeyLegacyArticle is called only if the current key does not exist. Match
// the surviving article's link before moving its key: an old key may have
// collapsed several different routes onto the same row.
func rekeyLegacyArticle(ctx context.Context, tx *sql.Tx, article *models.Article, keys articleKeys, matchTitle bool) (bool, error) {
	if keys.cnki {
		// Adopt only a previous URL-keyed row. Do not remove duplicates or
		// repurpose records identified by an explicit GUID or reader item ID.
		var id int64
		var link, oldKey string
		err := tx.QueryRowContext(ctx, `SELECT id, url, unique_id FROM articles
			WHERE feed_id = ? AND title = ? AND COALESCE(author, '') = ? AND published_at = ?
			AND url LIKE 'https://kns.cnki.net/kcms2/article/abstract?%'
			ORDER BY id DESC LIMIT 1`, article.FeedID, article.Title, article.Author, article.PublishedAt).Scan(&id, &link, &oldKey)
		if err == sql.ErrNoRows {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		previous := *article
		previous.URL = link
		prevKeys := keysForArticle(&previous)
		if !prevKeys.cnki || prevKeys.urlKey != oldKey {
			return false, nil
		}
		_, err = tx.ExecContext(ctx, "UPDATE articles SET unique_id = ? WHERE id = ?", keys.current, id)
		return err == nil, err
	}
	for i, oldKey := range [...]string{keys.urlKey, keys.oldKey} {
		if oldKey == keys.current || (i == 1 && oldKey == keys.urlKey) {
			continue
		}
		var id int64
		var title, link string
		var published sql.NullTime
		err := tx.QueryRowContext(ctx, `
			SELECT id, COALESCE(title, ''), COALESCE(url, ''), published_at
			FROM articles WHERE feed_id = ? AND unique_id = ?`, article.FeedID, oldKey).Scan(&id, &title, &link, &published)
		if err == sql.ErrNoRows {
			continue
		}
		if err != nil {
			return false, err
		}
		storedLink, _ := articleIdentityURLs(link)
		if storedLink != keys.link {
			continue
		}
		if matchTitle {
			if title != article.Title {
				continue
			}
			if article.HasValidPublishedTime && (!published.Valid || !published.Time.Equal(article.PublishedAt)) {
				continue
			}
		}
		_, err = tx.ExecContext(ctx, "UPDATE articles SET unique_id = ? WHERE id = ?", keys.current, id)
		return err == nil, err
	}
	return false, nil
}

func (db *DB) GetSavedArticleID(article *models.Article) (int64, error) {
	db.WaitForReady()
	var id int64
	err := db.QueryRow("SELECT id FROM articles WHERE unique_id = ?", articleUniqueID(article)).Scan(&id)
	return id, err
}

// Backfill in Go rather than relying on an unavailable SQLite MD5 function.
// Never delete historical duplicates: all article IDs and dependent rows survive.
func migrateArticleIdentity(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var done string
	err = tx.QueryRow("SELECT value FROM settings WHERE key = 'article_identity_v2'").Scan(&done)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if done == "1" {
		return tx.Commit()
	}
	rows, err := tx.Query(`SELECT id, feed_id, COALESCE(title, ''), COALESCE(url, ''), COALESCE(freshrss_item_id, ''), COALESCE(unique_id, ''), COALESCE(author, ''), published_at FROM articles ORDER BY id`)
	if err != nil {
		return err
	}
	var articles []models.Article
	legacyKeys := make(map[int64]string)
	for rows.Next() {
		var article models.Article
		var oldKey string
		var published sql.NullTime
		if err := rows.Scan(&article.ID, &article.FeedID, &article.Title, &article.URL, &article.FreshRSSItemID, &oldKey, &article.Author, &published); err != nil {
			rows.Close()
			return err
		}
		article.PublishedAt = published.Time
		article.HasValidPublishedTime = published.Valid && !published.Time.IsZero()
		// A historical key is the best available identity when the source
		// supplied neither a link nor a provider ID. Preserve its date policy.
		if article.URL == "" && article.FreshRSSItemID == "" && oldKey != "" {
			legacyKeys[article.ID] = oldKey
		}
		articles = append(articles, article)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	// Clear old keys inside the transaction to avoid conflicts with a new key
	// that happens to equal a different historical row's key.
	if _, err := tx.Exec("UPDATE articles SET unique_id = NULL"); err != nil {
		return err
	}
	seen := make(map[string]bool)
	for _, article := range articles {
		key := articleUniqueID(&article)
		if oldKey, ok := legacyKeys[article.ID]; ok {
			key = oldKey
		}
		if seen[key] {
			key += fmt.Sprintf(":legacy:%d", article.ID)
		}
		seen[key] = true
		if _, err := tx.Exec("UPDATE articles SET unique_id = ? WHERE id = ?", key, article.ID); err != nil {
			return err
		}
	}
	if _, err := tx.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_articles_unique_id ON articles(unique_id)"); err != nil {
		return err
	}
	if _, err := tx.Exec("INSERT OR REPLACE INTO settings (key, value) VALUES ('article_identity_v2', '1')"); err != nil {
		return err
	}
	return tx.Commit()
}

// Preserve every column, index, article ID and dependent row when upgrading
// very old databases whose article URLs still have a UNIQUE constraint.
func dropLegacyArticleURLConstraint(db *sql.DB) error {
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	var schema string
	if err := conn.QueryRowContext(ctx, "SELECT sql FROM sqlite_master WHERE type='table' AND name='articles'").Scan(&schema); err != nil {
		return err
	}
	if !strings.Contains(schema, "url TEXT UNIQUE") {
		return nil
	}
	rows, err := conn.QueryContext(ctx, "SELECT sql FROM sqlite_master WHERE type='index' AND tbl_name='articles' AND sql IS NOT NULL")
	if err != nil {
		return err
	}
	var indexes []string
	for rows.Next() {
		var statement string
		if err := rows.Scan(&statement); err != nil {
			rows.Close()
			return err
		}
		indexes = append(indexes, statement)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if _, err := conn.ExecContext(ctx, "PRAGMA foreign_keys=OFF"); err != nil {
		return err
	}
	defer conn.ExecContext(ctx, "PRAGMA foreign_keys=ON")
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	schema = strings.Replace(schema, "url TEXT UNIQUE", "url TEXT", 1)
	// SQLite stores the original CREATE TABLE spelling. Replace just its
	// table declaration, leaving the column and foreign key definitions intact.
	start := strings.Index(schema, "(")
	if start < 0 {
		return fmt.Errorf("invalid legacy articles schema")
	}
	if _, err := tx.Exec("CREATE TABLE articles_new " + schema[start:]); err != nil {
		return err
	}
	for _, statement := range []string{
		"INSERT INTO articles_new SELECT * FROM articles",
		"DROP TABLE articles",
		"ALTER TABLE articles_new RENAME TO articles",
	} {
		if _, err := tx.Exec(statement); err != nil {
			return err
		}
	}
	for _, statement := range indexes {
		if _, err := tx.Exec(statement); err != nil {
			return err
		}
	}
	return tx.Commit()
}
