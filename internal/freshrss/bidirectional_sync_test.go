package freshrss

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"MrRSS/internal/database"
	"MrRSS/internal/models"
)

func TestIsGoogleReaderStateSupportsFreshRSSAndMinifluxIDs(t *testing.T) {
	for _, category := range []string{
		"user/-/state/com.google/read",
		"user/1/state/com.google/read",
	} {
		if !isGoogleReaderState(category, "read") {
			t.Fatalf("%q was not recognized as read", category)
		}
	}
	if isGoogleReaderState("user/1/state/com.google/starred", "read") {
		t.Fatal("starred category was recognized as read")
	}
}

func TestGetStreamContentsWithRetryRecoversFromTransientError(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch strings.TrimPrefix(r.URL.Path, "/api/greader.php") {
		case "/accounts/ClientLogin":
			fmt.Fprintln(w, "Auth=token")
		case "/reader/api/0/stream/contents/feed/1":
			if attempts.Add(1) < 3 {
				w.WriteHeader(http.StatusBadGateway)
				return
			}
			fmt.Fprintln(w, `{"items":[{"id":"item-1","title":"Recovered","canonical":[{"href":"https://example.test/1"}],"published":1700000000,"origin":{"streamId":"feed/1"}}]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	service := NewBidirectionalSyncService(server.URL, "reader", "pass", nil)
	if err := service.client.Login(t.Context()); err != nil {
		t.Fatal(err)
	}
	page, err := service.getStreamContentsWithRetry(t.Context(), "feed/1", nil, 100, "", 0)
	if err != nil {
		t.Fatalf("expected retry to succeed, got: %v", err)
	}
	if attempts.Load() != 3 || len(page.Items) != 1 || page.Items[0].ID != "item-1" {
		t.Fatalf("unexpected result: attempts=%d items=%+v", attempts.Load(), page.Items)
	}
}

func TestPullIncrementalFreshRSSSyncsNewUnreadAndStarredState(t *testing.T) {
	db, err := database.NewDB(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Init(); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	feedID, err := db.AddFeed(&models.Feed{
		Title:            "Blog",
		URL:              "https://example.test/rss",
		IsFreshRSSSource: true,
		FreshRSSStreamID: "feed/1",
		SyncProvider:     "freshrss",
	})
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC().Truncate(time.Second)
	if err := db.SaveArticles(ctx, []*models.Article{
		{FeedID: feedID, Title: "RemoteRead", URL: "https://example.test/remote-read", PublishedAt: now.Add(-2 * time.Hour), IsRead: false},
		{FeedID: feedID, Title: "QueuedUnread", URL: "https://example.test/queued-unread", PublishedAt: now.Add(-2 * time.Hour), IsRead: false},
		{FeedID: feedID, Title: "RemoteUnstarred", URL: "https://example.test/remote-unstarred", PublishedAt: now.Add(-2 * time.Hour), IsRead: true, IsFavorite: true},
		{FeedID: feedID, Title: "QueuedStar", URL: "https://example.test/queued-star", PublishedAt: now.Add(-2 * time.Hour), IsRead: true, IsFavorite: true},
	}); err != nil {
		t.Fatal(err)
	}

	queuedUnread, err := db.GetArticleByURL("https://example.test/queued-unread", "freshrss")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.EnqueueSyncChange(queuedUnread.ID, queuedUnread.URL, database.SyncActionMarkUnread); err != nil {
		t.Fatal(err)
	}
	queuedStar, err := db.GetArticleByURL("https://example.test/queued-star", "freshrss")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.EnqueueSyncChange(queuedStar.ID, queuedStar.URL, database.SyncActionStar); err != nil {
		t.Fatal(err)
	}

	lastSync := now.Add(-30 * time.Minute)
	if err := db.SetSetting("freshrss_last_sync_time", lastSync.Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}

	var sawOT atomic.Bool
	var feedStreamCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/api/greader.php")
		switch path {
		case "/accounts/ClientLogin":
			fmt.Fprintln(w, "Auth=token")
		case "/reader/api/0/subscription/list":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"subscriptions": []map[string]any{
					{"id": "feed/1", "title": "Blog", "url": "https://example.test/rss"},
				},
			})
		case "/reader/api/0/stream/contents/user/-/state/com.google/reading-list":
			q := r.URL.Query()
			if q.Get("ot") != "" {
				sawOT.Store(true)
				_ = json.NewEncoder(w).Encode(map[string]any{
					"items": []map[string]any{
						{
							"id":        "item-new",
							"title":     "Brand New",
							"canonical": []map[string]string{{"href": "https://example.test/new"}},
							"published": now.Unix(),
							"origin":    map[string]string{"streamId": "feed/1"},
						},
					},
				})
				return
			}
			if q.Get("xt") == "user/-/state/com.google/read" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"items": []map[string]any{
						{
							"id":        "item-new",
							"title":     "Brand New",
							"canonical": []map[string]string{{"href": "https://example.test/new"}},
							"published": now.Unix(),
							"origin":    map[string]string{"streamId": "feed/1"},
						},
					},
				})
				return
			}
			w.WriteHeader(http.StatusBadRequest)
		case "/reader/api/0/stream/contents/user/-/state/com.google/starred":
			fmt.Fprintln(w, `{"items":[]}`)
		case "/reader/api/0/token":
			fmt.Fprint(w, "write-token")
		case "/reader/api/0/edit-tag":
			fmt.Fprint(w, "OK")
		default:
			if strings.HasPrefix(path, "/reader/api/0/stream/contents/feed/") {
				feedStreamCalls.Add(1)
			}
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	service := NewBidirectionalSyncService(server.URL, "reader", "pass", db)
	result, err := service.Sync(ctx)
	if err != nil || !result.PullSuccess || !result.PushSuccess {
		t.Fatalf("incremental sync failed: result=%+v err=%v", result, err)
	}
	if !sawOT.Load() {
		t.Fatal("expected incremental sync to query reading-list with ot parameter")
	}
	if feedStreamCalls.Load() != 0 {
		t.Fatalf("expected 0 per-feed stream calls during incremental sync, got %d", feedStreamCalls.Load())
	}

	newArt, err := db.GetArticleByURL("https://example.test/new", "freshrss")
	if err != nil || newArt.IsRead {
		t.Fatalf("new article not saved as unread: art=%+v err=%v", newArt, err)
	}
	remoteRead, err := db.GetArticleByURL("https://example.test/remote-read", "freshrss")
	if err != nil || !remoteRead.IsRead {
		t.Fatalf("expected remote-read article to be marked read: art=%+v err=%v", remoteRead, err)
	}
	stillUnread, err := db.GetArticleByURL("https://example.test/queued-unread", "freshrss")
	if err != nil || stillUnread.IsRead {
		t.Fatalf("expected locally queued unread article to stay unread: art=%+v err=%v", stillUnread, err)
	}
	remoteUnstarred, err := db.GetArticleByURL("https://example.test/remote-unstarred", "freshrss")
	if err != nil || remoteUnstarred.IsFavorite {
		t.Fatalf("expected remote-unstarred article to be unstarred: art=%+v err=%v", remoteUnstarred, err)
	}
	stillStarred, err := db.GetArticleByURL("https://example.test/queued-star", "freshrss")
	if err != nil || !stillStarred.IsFavorite {
		t.Fatalf("expected locally queued starred article to stay starred: art=%+v err=%v", stillStarred, err)
	}
}
