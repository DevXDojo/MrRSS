package freshrss

import (
	"errors"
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

func TestSubscriptionRoundTrip(t *testing.T) {
	for _, provider := range []string{"freshrss", "miniflux"} {
		t.Run(provider, func(t *testing.T) {
			db, err := database.NewDB(":memory:")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if err := db.Init(); err != nil {
				t.Fatal(err)
			}
			if err := database.InitFreshRSSSyncTable(db.DB); err != nil {
				t.Fatal(err)
			}
			ctx := t.Context()
			var remote, offline atomic.Bool
			var edits atomic.Int32
			const link = "https://news.example/rss"
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch strings.TrimPrefix(r.URL.Path, "/api/greader.php") {
				case "/accounts/ClientLogin":
					fmt.Fprintln(w, "Auth=reader")
				case "/reader/api/0/token":
					fmt.Fprintln(w, "token")
				case "/reader/api/0/subscription/list":
					if remote.Load() {
						fmt.Fprint(w, `{"subscriptions":[{"id":"feed/42","url":"https://news.example/rss","title":"News"}]}`)
					} else {
						fmt.Fprint(w, `{"subscriptions":[]}`)
					}
				case "/reader/api/0/subscription/edit":
					if offline.Load() {
						w.WriteHeader(503)
						return
					}
					if r.Method != "POST" || r.FormValue("T") != "token" || r.Header.Get("Authorization") != "GoogleLogin auth=reader" {
						t.Error("invalid edit request")
					}
					switch r.FormValue("ac") {
					case "subscribe":
						if r.FormValue("s") != "feed/"+link || r.FormValue("t") != "Local" || remote.Swap(true) {
							t.Error("bad or duplicate subscription")
						}
					case "unsubscribe":
						if r.FormValue("s") != "feed/42" || !remote.Swap(false) {
							t.Error("wrong subscription removed")
						}
					default:
						t.Error("missing action")
					}
					edits.Add(1)
					fmt.Fprint(w, "OK")
				default:
					t.Errorf("unexpected path %s", r.URL.Path)
					w.WriteHeader(404)
				}
			}))
			defer server.Close()
			for k, v := range map[string]string{provider + "_enabled": "true", provider + "_server_url": server.URL, provider + "_username": "user"} {
				if err := db.SetSetting(k, v); err != nil {
					t.Fatal(err)
				}
			}
			if err := db.SetEncryptedSetting(provider+"_api_password", "test"); err != nil {
				t.Fatal(err)
			}
			f := &models.Feed{URL: link, Title: "Local", Category: "Personal", ProxyEnabled: true}
			f.ID, err = db.AddFeed(f)
			if err != nil {
				t.Fatal(err)
			}
			a := &models.Article{FeedID: f.ID, Title: "A", URL: "https://news.example/a", PublishedAt: time.Now(), IsRead: true, IsFavorite: true}
			if err := db.SaveArticles(ctx, []*models.Article{a}); err != nil {
				t.Fatal(err)
			}
			original, err := db.GetSavedArticleID(a)
			if err != nil {
				t.Fatal(err)
			}
			service := NewBidirectionalSyncServiceForProvider(server.URL, "user", "test", provider, db)
			if err := service.client.Login(ctx); err != nil {
				t.Fatal(err)
			}
			if err := QueueNewSubscription(ctx, db, f); err != nil {
				t.Fatal(err)
			}
			if err := db.SetSetting("reader_subscription_target", provider); err != nil {
				t.Fatal(err)
			}
			if ids, err := db.PendingReaderSubscriptions(ctx, provider, service.client.accountID()); err != nil || len(ids) != 0 {
				t.Fatal("opt-in uploaded existing feed")
			}
			if err := QueueNewSubscription(ctx, db, f); err != nil {
				t.Fatal(err)
			}
			if ids, err := db.PendingReaderSubscriptions(ctx, provider, "another account"); err != nil || len(ids) != 0 {
				t.Fatal("cross-account upload")
			}
			if err := db.SetSetting("proxy_enabled", "true"); err != nil {
				t.Fatal(err)
			}
			if _, err := service.uploadPending(ctx, nil); err != nil || edits.Load() != 0 {
				t.Fatal("uploaded a queued feed after enabling the application proxy")
			}
			if err := db.SetSetting("proxy_enabled", "false"); err != nil {
				t.Fatal(err)
			}
			offline.Store(true)
			if _, err := service.uploadPending(ctx, nil); err == nil {
				t.Fatal("failed edit reported success")
			}
			offline.Store(false)
			subs, err := service.uploadPending(ctx, nil)
			if err != nil || len(subs) != 1 {
				t.Fatalf("retry: %v %v", subs, err)
			}
			if _, err := service.uploadPending(ctx, subs); err != nil || edits.Load() != 1 {
				t.Fatal("repeated upload")
			}
			if _, err := service.createFeedsFromSubscriptions(ctx, subs); err != nil {
				t.Fatal(err)
			}
			current, err := db.GetFeedByID(f.ID)
			if err != nil || current.Title != "Local" || current.SyncProvider != provider || current.FreshRSSStreamID != "feed/42" || !current.IsFreshRSSSource {
				t.Fatalf("invalid association: %+v %v", current, err)
			}
			if _, err := service.saveArticlesFromServer(ctx, []Article{{OriginStreamID: "feed/42", ID: "remote-1", URL: a.URL, Title: a.Title}}); err != nil {
				t.Fatal(err)
			}
			item, err := db.ReaderItem(ctx, f.ID, "remote-1")
			if err != nil || item.ID != original || !item.IsFavorite || !item.IsRead {
				t.Fatalf("lost article or user state: %+v %v", item, err)
			}
			if err := ChangeSubscription(ctx, db, provider, f.ID, true); err != nil {
				t.Fatal(err)
			}
			current, err = db.GetFeedByID(f.ID)
			if err != nil || current.IsFreshRSSSource || edits.Load() != 2 || remote.Load() {
				t.Fatal("did not restore local feed")
			}
			if id, err := db.GetSavedArticleID(a); err != nil || id != original {
				t.Fatal("lost original article key")
			}
			remote.Store(true)
			if err := ChangeSubscription(ctx, db, provider, f.ID, false); err != nil || edits.Load() != 2 {
				t.Fatalf("existing URL was posted again: %v", err)
			}
			if _, err := service.createFeedsFromSubscriptions(ctx, []Subscription{}); err != nil {
				t.Fatal(err)
			}
			if got, err := db.GetFeedByID(f.ID); err != nil || got.IsFreshRSSSource {
				t.Fatal("remote unsubscribe deleted local data")
			}
			if err := ChangeSubscription(ctx, db, provider, f.ID, false); err != nil {
				t.Fatal(err)
			}
			if err := db.CleanupReaderData(provider); err != nil {
				t.Fatal(err)
			}
			if got, err := db.GetFeedByID(f.ID); err != nil || got.IsFreshRSSSource {
				t.Fatal("disabling integration deleted local data")
			}
			if err := ChangeSubscription(ctx, db, provider, f.ID, true); !errors.Is(err, ErrUnsupportedSubscription) {
				t.Fatal("removed unowned feed")
			}
		})
	}
}

func TestSubscriptionEligibility(t *testing.T) {
	db, err := database.NewDB(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Init(); err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	if err := db.SetSetting("proxy_enabled", "true"); err != nil {
		t.Fatal(err)
	}
	for _, feed := range []models.Feed{
		{URL: "http://127.0.0.1/rss"}, {URL: "https://user@example.org"},
		{URL: "https://example.org", ScriptPath: "script"}, {URL: "https://example.org", ProxyEnabled: true},
		{URL: "https://example.org", ProxyURL: "http://proxy.example.org"},
		{URL: "https://example.org", XPathItem: "//item"}, {URL: "https://example.org", IsFreshRSSSource: true},
	} {
		if shareable(ctx, db, &feed, false) {
			t.Fatalf("accepted unsupported feed %+v", feed)
		}
	}
	private := &models.Feed{URL: "https://example.org/rss?token=example"}
	if shareable(ctx, db, private, true) || !shareable(ctx, db, private, false) {
		t.Fatal("query-bearing URL must require confirmation")
	}
}
