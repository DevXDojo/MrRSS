package core

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"MrRSS/internal/database"
	"MrRSS/internal/feed"
	"MrRSS/internal/models"
)

func TestFeedDeadlinesAndModeChanges(t *testing.T) {
	db, err := database.NewDB(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Init(); err != nil {
		t.Fatal(err)
	}
	f := feed.NewFetcher(db)
	defer f.GetTaskManager().Stop()
	defer f.GetCleanupManager().Stop()
	h := &Handler{DB: db, Fetcher: f}
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	set := func(key, value string) {
		t.Helper()
		if err := db.SetSetting(key, value); err != nil {
			t.Fatal(err)
		}
	}
	set("refresh_mode", "intelligent")
	set("update_interval", "30")
	set("last_global_refresh", now.Format(time.RFC3339))
	update := func(id int64, at time.Time) {
		t.Helper()
		if _, err := db.Exec("UPDATE feeds SET last_updated=? WHERE id=?", at, id); err != nil {
			t.Fatal(err)
		}
	}
	add := func(name string, minutes int, reader bool, spacing time.Duration) int64 {
		t.Helper()
		id, err := db.AddFeed(&models.Feed{Title: name, URL: "https://example.org/" + name, RefreshInterval: minutes, IsFreshRSSSource: reader})
		if err != nil {
			t.Fatal(err)
		}
		if spacing > 0 {
			for i := range 2 {
				url := fmt.Sprintf("https://example.org/%s/%d", name, i)
				if err := db.SaveArticle(&models.Article{FeedID: id, Title: url, URL: url, PublishedAt: now.Add(-time.Duration(i) * spacing)}); err != nil {
					t.Fatal(err)
				}
			}
		}
		update(id, now)
		return id
	}
	fast := add("fast", 0, false, 24*time.Minute)
	add("slow", 0, false, 72*time.Hour)
	add("custom", 20, false, 0)
	add("smart", -1, false, 2*time.Hour)
	add("disabled", -2, false, 0)
	add("reader", 0, true, 0)
	var entries feedSchedules
	check := func(after time.Duration, global bool, want ...string) {
		t.Helper()
		due, gotGlobal, err := h.dueFeeds(t.Context(), now.Add(after), &entries)
		var got []string
		for _, f := range due {
			got = append(got, f.Title)
		}
		slices.Sort(got)
		if err != nil || global != gotGlobal || !slices.Equal(got, want) {
			t.Fatalf("after %s got %v global=%v err=%v, want %v global=%v", after, got, gotGlobal, err, want, global)
		}
	}
	check(0, false)
	check(11*time.Minute, false)
	check(12*time.Minute, false, "fast")
	update(fast, now.Add(12*time.Minute))
	check(13*time.Minute, false)
	check(30*time.Minute, false, "custom", "fast")
	check(24*time.Hour, false, "custom", "fast", "slow", "smart")
	set("refresh_mode", "fixed")
	check(29*time.Minute, false, "custom")
	check(30*time.Minute, true, "custom", "fast", "slow")
	set("last_global_refresh", now.Add(30*time.Minute).Format(time.RFC3339))
	check(31*time.Minute, false, "custom")
	set("refresh_mode", "never")
	check(48*time.Hour, false)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, err := h.dueFeeds(ctx, now, &entries); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled scan: %v", err)
	}
}

func TestFixedRefreshDeadlines(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	last := now.Format(time.RFC3339)
	if !fixedRefreshDue(now, "", "30") || fixedRefreshDue(now.Add(29*time.Minute), last, "invalid") || !fixedRefreshDue(now.Add(30*time.Minute), last, "0") {
		t.Fatal("first refresh or fallback interval")
	}
	if fixedRefreshDue(now.Add(31*24*time.Hour), last, "46080") || !fixedRefreshDue(now.Add(32*24*time.Hour), last, "46080") {
		t.Fatal("long interval overflow")
	}
	woke := now.Add(5 * time.Hour)
	if !fixedRefreshDue(woke, last, "30") || fixedRefreshDue(woke, woke.Format(time.RFC3339), "30") {
		t.Fatal("expected one catch-up after sleep")
	}
}
