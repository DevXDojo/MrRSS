package database

import (
	"path/filepath"
	"testing"
	"time"
)

func TestListDiscoveryArticlesUsesVisibleStoredContent(t *testing.T) {
	db := openLocalSearchTestDB(t, filepath.Join(t.TempDir(), "reader.db"))
	source := addLocalSearchFeed(t, db, "Source", "", "")
	other := addLocalSearchFeed(t, db, "Other", "", "")
	now := time.Now()
	addLocalSearchArticle(t, db, other, "Other feed", "", now)
	hidden := addLocalSearchArticle(t, db, source, "Hidden", "Hidden summary", now)
	if _, err := db.Exec("UPDATE articles SET is_hidden = 1 WHERE id = ?", hidden); err != nil {
		t.Fatal(err)
	}
	addLocalSearchArticle(t, db, source, "Summary Only", "<a href=\"https://summary.example\">Summary</a>", now.AddDate(0, 0, -1))
	cached := addLocalSearchArticle(t, db, source, "Cached", "Original", now)
	if err := db.SetArticleContent(cached, "<a href=\"https://cached.example\">Cached</a>"); err != nil {
		t.Fatal(err)
	}
	articles, err := db.ListDiscoveryArticles(t.Context(), source)
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) != 2 || articles[0].Title != "Cached" || articles[0].HTML != "<a href=\"https://cached.example\">Cached</a>" ||
		articles[1].Title != "Summary Only" || articles[1].HTML != "<a href=\"https://summary.example\">Summary</a>" {
		t.Fatalf("unexpected samples: %+v", articles)
	}
}
