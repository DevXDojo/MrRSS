package database_test

import (
	"errors"
	"testing"

	"MrRSS/internal/database"
	"MrRSS/internal/models"
)

func TestFeedBatch(t *testing.T) {
	db := setupTestDB(t)
	ctx := t.Context()
	id, err := db.AddFeed(&models.Feed{Title: "Local", URL: "https://example.org/1", Category: "Old"})
	if err != nil {
		t.Fatal(err)
	}
	remote, err := db.AddFeed(&models.Feed{Title: "Remote", URL: "https://example.org/2", IsFreshRSSSource: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("UPDATE feeds SET email_folder='Archive' WHERE id=?", id); err != nil {
		t.Fatal(err)
	}
	category := "Travel/Sea"
	change := database.FeedBatch{IDs: []int64{id}, Action: "move", Category: &category}
	if err := db.ApplyFeedBatch(ctx, change); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"one", "two"} {
		tag, err := db.AddTag(&models.Tag{Name: name, Color: "#fff"})
		if err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if err := db.ApplyFeedBatch(ctx, database.FeedBatch{IDs: []int64{id}, Action: "add-tags", Tags: []int64{tag}}); err != nil {
				t.Fatal(err)
			}
		}
	}
	if tags, err := db.GetFeedTags(id); err != nil || len(tags) != 2 {
		t.Fatalf("tags %v, error %v", tags, err)
	}
	if err := db.ApplyFeedBatch(ctx, database.FeedBatch{IDs: []int64{id}, Action: "image"}); err != nil {
		t.Fatal(err)
	}
	for _, other := range []int64{remote, id, -1} {
		err := db.ApplyFeedBatch(ctx, database.FeedBatch{IDs: []int64{id, other}, Action: "delete"})
		if !errors.Is(err, database.ErrBatchChanged) {
			t.Fatalf("unexpected error %v", err)
		}
	}
	var folder, actual string
	var image bool
	if err := db.QueryRow("SELECT email_folder,category,is_image_mode FROM feeds WHERE id=?", id).Scan(&folder, &actual, &image); err != nil || folder != "Archive" || actual != category || !image {
		t.Fatalf("unexpected changes %q %q %t %v", folder, actual, image, err)
	}
	category = ""
	if err := db.ApplyFeedBatch(ctx, change); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("SELECT category FROM feeds WHERE id=?", id).Scan(&actual); err != nil || actual != "" {
		t.Fatal("uncategorized move failed", err)
	}
}
