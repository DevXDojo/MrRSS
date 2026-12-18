package database

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"MrRSS/internal/models"
	"MrRSS/internal/utils/urlutil"
)

func setupIdentityDB(t *testing.T) *DB {
	t.Helper()
	db, err := NewDB(filepath.Join(t.TempDir(), "identity.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Init(); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO feeds (title,url) VALUES ('test','https://example.org/rss')"); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestLegacyURLConstraintMigrationPreservesReferences(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "legacy.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA foreign_keys=ON;
	 CREATE TABLE articles (id INTEGER PRIMARY KEY, url TEXT UNIQUE, extra TEXT);
	 CREATE INDEX articles_extra ON articles(extra);
	 CREATE TABLE contents (article_id INTEGER REFERENCES articles(id) ON DELETE CASCADE, content TEXT);
	 INSERT INTO articles VALUES(7,'https://example.org/post','retained');
	 INSERT INTO contents VALUES(7,'cached article');`)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := dropLegacyArticleURLConstraint(db); err != nil {
			t.Fatal(err)
		}
	}
	var content, extra string
	if err := db.QueryRow("SELECT content,extra FROM contents JOIN articles ON articles.id=contents.article_id WHERE articles.id=7").Scan(&content, &extra); err != nil || content != "cached article" || extra != "retained" {
		t.Fatalf("lost data: %q %q %v", content, extra, err)
	}
	if _, err := db.Exec("INSERT INTO articles VALUES(8,'https://example.org/post','second')"); err != nil {
		t.Fatal(err)
	}
	var indexes int
	if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name='articles_extra'").Scan(&indexes); err != nil || indexes != 1 {
		t.Fatalf("index lost: %v", err)
	}
	if _, err := db.Exec("INSERT INTO contents VALUES(99,'invalid reference')"); err == nil {
		t.Fatal("foreign key protection was not restored")
	}
}

func TestArticleIdentityMigrationPreservesLinklessLegacyKey(t *testing.T) {
	db := setupIdentityDB(t)
	_, err := db.Exec(`INSERT INTO articles(id,feed_id,title,url,published_at,unique_id) VALUES(103,(SELECT id FROM feeds LIMIT 1),'linkless','',CURRENT_TIMESTAMP,'original-key'); DELETE FROM settings WHERE key='article_identity_v2'`)
	if err != nil {
		t.Fatal(err)
	}
	if err := migrateArticleIdentity(db.DB); err != nil {
		t.Fatal(err)
	}
	var key string
	if err := db.QueryRow("SELECT unique_id FROM articles WHERE id=103").Scan(&key); err != nil || key != "original-key" {
		t.Fatalf("key=%q err=%v", key, err)
	}
}

func TestArticleIdentityKeepsSameTitlePosts(t *testing.T) {
	for _, remote := range []bool{false, true} {
		t.Run(fmt.Sprint(remote), func(t *testing.T) {
			db := setupIdentityDB(t)
			var feedID int64
			if err := db.QueryRow("SELECT id FROM feeds LIMIT 1").Scan(&feedID); err != nil {
				t.Fatal(err)
			}
			var articles []*models.Article
			for i := 1; i <= 3; i++ {
				a := &models.Article{FeedID: feedID, Title: "Alice reposted", URL: fmt.Sprintf("https://example.org/post?id=%d", i), PublishedAt: time.Now(), HasValidPublishedTime: true}
				if remote {
					a.FreshRSSItemID = fmt.Sprint(i)
				}
				articles = append(articles, a)
			}
			if err := db.SaveArticles(context.Background(), articles); err != nil {
				t.Fatal(err)
			}
			for _, article := range articles {
				article.Title = "Edited title"
			}
			if err := db.SaveArticles(context.Background(), articles); err != nil {
				t.Fatal(err)
			}
			var count int
			if err := db.QueryRow("SELECT COUNT(*) FROM articles").Scan(&count); err != nil || count != 3 {
				t.Fatalf("count=%d err=%v", count, err)
			}
		})
	}
}

func TestArticleIdentityMigrationPreservesUserData(t *testing.T) {
	db := setupIdentityDB(t)
	var feedID int64
	if err := db.QueryRow("SELECT id FROM feeds LIMIT 1").Scan(&feedID); err != nil {
		t.Fatal(err)
	}
	_, err := db.Exec(`INSERT INTO articles (id,feed_id,title,url,unique_id,is_read,is_favorite,freshrss_item_id) VALUES (101,?,'same','https://example.org/1','legacy-one',1,1,'remote-1'),(102,?,'same','https://example.org/2',NULL,0,0,'remote-2')`, feedID, feedID)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.SetArticleContent(101, "keep content"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.CreateChatSession(101, "keep chat"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("DELETE FROM settings WHERE key='article_identity_v2'"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := migrateArticleIdentity(db.DB); err != nil {
			t.Fatal(err)
		}
	}
	article := &models.Article{FeedID: feedID, Title: "edited title", URL: "https://example.org/1", FreshRSSItemID: "remote-1"}
	if err := db.SaveArticles(context.Background(), []*models.Article{article}); err != nil {
		t.Fatal(err)
	}
	id, err := db.GetSavedArticleID(article)
	if err != nil || id != 101 {
		t.Fatalf("id=%d err=%v", id, err)
	}
	var read, favorite bool
	if err := db.QueryRow("SELECT is_read,is_favorite FROM articles WHERE id=101").Scan(&read, &favorite); err != nil || !read || !favorite {
		t.Fatalf("state lost: %v", err)
	}
	if content, found, err := db.GetArticleContent(101); err != nil || !found || content != "keep content" {
		t.Fatalf("content lost: %q %v", content, err)
	}
	if sessions, err := db.GetChatSessionsByArticle(101); err != nil || len(sessions) != 1 {
		t.Fatalf("chat lost: %v", err)
	}
}

func TestArticleIdentityKeepsRouteAndAdoptsMatchingLegacyRow(t *testing.T) {
	for _, tc := range []struct {
		name         string
		firstLink    string
		survivorLink string
		withGUID     bool
	}{
		{"hash routes without GUID", "https://example.org/#/first", "https://EXAMPLE.org/?utm_source=rss#!/second", false},
		{"Agent Radar routes", "https://example.org/#2026-11-30/first", "https://EXAMPLE.org/?utm_source=rss#2026-11-30/second", true},
		{"distinct GUIDs sharing one URL", "https://example.org/", "https://example.org/", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := setupIdentityDB(t)
			const survivorID = 56
			var feedID int64
			if err := db.QueryRow("SELECT id FROM feeds LIMIT 1").Scan(&feedID); err != nil {
				t.Fatal(err)
			}
			first := &models.Article{FeedID: feedID, Title: "First", URL: tc.firstLink}
			survivor := &models.Article{FeedID: feedID, Title: "Saved", URL: tc.survivorLink}
			if tc.withGUID {
				first.FeedItemGUID, survivor.FeedItemGUID = "first", "second"
			}
			oldKey := urlutil.GenerateArticleUniqueID(survivor.Title, feedID, time.Time{}, false, "url:https://example.org/")
			if _, err := db.Exec(`INSERT INTO articles (id, feed_id, title, url, unique_id, is_read, is_favorite, is_read_later)
				VALUES (?, ?, ?, ?, ?, 1, 1, 1)`, survivorID, feedID, survivor.Title, survivor.URL, oldKey); err != nil {
				t.Fatal(err)
			}
			if err := db.SetArticleContent(survivorID, "saved report"); err != nil {
				t.Fatal(err)
			}
			if _, err := db.CreateChatSession(survivorID, "saved chat"); err != nil {
				t.Fatal(err)
			}

			batch := []*models.Article{first, survivor}
			for refresh := 0; refresh < 2; refresh++ {
				if err := db.SaveArticles(t.Context(), batch); err != nil {
					t.Fatal(err)
				}
				saved, err := db.GetArticles("all", feedID, "", false, 10, 0)
				if err != nil || len(saved) != 2 {
					t.Fatalf("refresh %d kept %d reports, want 2: %v", refresh, len(saved), err)
				}
				for _, a := range saved {
					original := a.Title == survivor.Title
					if (a.ID == survivorID) != original || a.IsRead != original ||
						a.IsFavorite != original || a.IsReadLater != original {
						t.Fatalf("wrong state or ID for %q: id %d, read %v, favorite %v, later %v",
							a.Title, a.ID, a.IsRead, a.IsFavorite, a.IsReadLater)
					}
				}
				id, err := db.GetSavedArticleID(survivor)
				if err != nil || id != survivorID {
					t.Fatalf("saved ID = %d, want %d: %v", id, survivorID, err)
				}
			}
			if content, ok, err := db.GetArticleContent(survivorID); err != nil || !ok || content != "saved report" {
				t.Fatalf("lost cached content: %q, %v", content, err)
			}
			if chats, err := db.GetChatSessionsByArticle(survivorID); err != nil || len(chats) != 1 {
				t.Fatalf("lost chat: %v", err)
			}
			if tc.withGUID {
				survivor.Title, survivor.URL = "Edited title", "https://example.org/moved"
				if err := db.SaveArticles(t.Context(), []*models.Article{survivor}); err != nil {
					t.Fatal(err)
				}
				id, err := db.GetSavedArticleID(survivor)
				if err != nil || id != survivorID {
					t.Fatalf("edited item got ID %d, want %d: %v", id, survivorID, err)
				}
			}
		})
	}
}

func TestCNKIRotatingAbstractLink(t *testing.T) {
	db := setupIdentityDB(t)
	const prefix = "https://kns.cnki.net/kcms2/article/abstract?v="
	a := models.Article{FeedID: 1, Title: "Paper", Author: "A", URL: prefix + "one", PublishedAt: time.Now().UTC().Truncate(time.Second), HasValidPublishedTime: true, IsFavorite: true}
	if err := db.SaveArticle(&a); err != nil {
		t.Fatal(err)
	}
	id, err := db.GetSavedArticleID(&a)
	if err != nil {
		t.Fatal(err)
	}
	// Simulate the URL-only identity stored by older releases.
	if _, err := db.Exec("UPDATE articles SET unique_id=? WHERE id=?", keysForArticle(&a).urlKey, id); err != nil {
		t.Fatal(err)
	}
	a.IsFavorite = false
	for _, token := range []string{"two", "three"} {
		a.URL = prefix + token
		if err := db.SaveArticles(t.Context(), []*models.Article{&a}); err != nil {
			t.Fatal(err)
		}
		saved, err := db.GetArticleByID(id)
		if err != nil || saved.URL != a.URL || !saved.IsFavorite {
			t.Fatalf("lost original row: %+v, %v", saved, err)
		}
	}
	for _, change := range []func(*models.Article){
		func(b *models.Article) { b.Author = "B" },
		func(b *models.Article) { b.Title = "Other" },
		func(b *models.Article) { b.FeedItemGUID = "id" },
		func(b *models.Article) { b.URL = "https://example.org/kcms2/article/abstract?v=three" },
		func(b *models.Article) { b.PublishedAt = b.PublishedAt.Add(time.Hour) },
	} {
		b := a
		change(&b)
		if articleUniqueID(&a) == articleUniqueID(&b) {
			t.Errorf("collapsed distinct identity: %+v", b)
		}
	}
}

func TestArticleIdentityIgnoresAnchorsAndScopesGUIDToFeed(t *testing.T) {
	a := models.Article{FeedID: 1, URL: "https://EXAMPLE.org/post?id=1&utm_source=rss#intro"}
	b := models.Article{FeedID: 1, URL: "https://example.org/post?gclid=abc&id=1#details"}
	if articleUniqueID(&a) != articleUniqueID(&b) {
		t.Fatal("ordinary anchors and tracking parameters changed the URL identity")
	}
	a.FeedItemGUID, b.FeedItemGUID = " shared ", "shared"
	if articleUniqueID(&a) != articleUniqueID(&b) {
		t.Fatal("surrounding whitespace changed the GUID identity")
	}
	b.FeedID = 2
	if articleUniqueID(&a) == articleUniqueID(&b) {
		t.Fatal("a GUID from another feed must not share an identity")
	}
}

func TestArticleIdentityDoesNotAdoptOutdatedReportAtSameLink(t *testing.T) {
	for _, newTitle := range []string{"Latest reports", "New report"} {
		t.Run(newTitle, func(t *testing.T) {
			db := setupIdentityDB(t)
			var feedID int64
			if err := db.QueryRow("SELECT id FROM feeds LIMIT 1").Scan(&feedID); err != nil {
				t.Fatal(err)
			}
			published := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
			const url = "https://example.org/reports"
			older := &models.Article{FeedID: feedID, Title: "Latest reports", URL: url, PublishedAt: published, HasValidPublishedTime: true, IsFavorite: true}
			newer := &models.Article{FeedID: feedID, Title: newTitle, URL: url, PublishedAt: published.Add(24 * time.Hour), HasValidPublishedTime: true, FeedItemGUID: "new-report"}
			if err := db.SaveArticles(t.Context(), []*models.Article{older}); err != nil {
				t.Fatal(err)
			}
			oldID, err := db.GetSavedArticleID(older)
			if err != nil {
				t.Fatal(err)
			}
			if err := db.SaveArticles(t.Context(), []*models.Article{newer}); err != nil {
				t.Fatal(err)
			}
			old, err := db.GetArticleByID(oldID)
			if err != nil || !old.IsFavorite || !old.PublishedAt.Equal(older.PublishedAt) {
				t.Fatalf("old report was changed: %#v, %v", old, err)
			}
			newID, err := db.GetSavedArticleID(newer)
			if err != nil || newID == oldID {
				t.Fatalf("new report reused old ID %d: %d, %v", oldID, newID, err)
			}
			updated, err := db.GetArticleByID(newID)
			if err != nil || updated.IsFavorite {
				t.Fatalf("new report inherited old state: %#v, %v", updated, err)
			}
		})
	}
}
