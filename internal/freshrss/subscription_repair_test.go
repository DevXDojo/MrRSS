package freshrss

import (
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

func TestFreshRSSSyncRemapsExistingSubscriptionAndFetchesReadState(t *testing.T) {
	db, err := database.NewDB(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Init(); err != nil {
		t.Fatal(err)
	}

	const feedURL = "https://example.test/feed"
	const oldArticleURL = "https://example.test/existing"
	const newArticleURL = "https://example.test/new"
	feedID, err := db.AddFeed(&models.Feed{
		Title: "News", URL: feedURL, IsFreshRSSSource: true,
		FreshRSSStreamID: "feed/1", SyncProvider: "freshrss",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.SaveArticles(t.Context(), []*models.Article{{
		FeedID: feedID, Title: "Existing", URL: oldArticleURL, PublishedAt: time.Now(),
	}}); err != nil {
		t.Fatal(err)
	}
	oldArticle, err := db.GetArticleByURL(oldArticleURL, "freshrss")
	if err != nil {
		t.Fatal(err)
	}
	const article = `{"id":"tag:google.com,2005:reader/item/0000000000000002","title":"New",` +
		`"canonical":[{"href":"` + newArticleURL + `"}],"published":1796600000,` +
		`"categories":["user/-/state/com.google/read"],"origin":{"streamId":"feed/2"}}`
	var readPages atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch strings.TrimPrefix(r.URL.Path, "/api/greader.php") {
		case "/accounts/ClientLogin":
			fmt.Fprintln(w, "Auth=token")
		case "/reader/api/0/subscription/list":
			fmt.Fprintln(w, `{"subscriptions":[{"id":"feed/2","title":"News","url":"`+feedURL+`"}]}`)
		case "/reader/api/0/stream/contents/feed/2":
			fmt.Fprintln(w, `{"items":[`+article+`]}`)
		case "/reader/api/0/stream/contents/user/-/state/com.google/starred":
			fmt.Fprintln(w, `{"items":[]}`)
		case "/reader/api/0/stream/contents/user/-/state/com.google/reading-list":
			if r.URL.Query().Get("it") != TagRead {
				t.Error("read state request did not filter for read articles")
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			readPages.Add(1)
			if r.URL.Query().Get("c") == "" {
				fmt.Fprintln(w, `{"items":[`+article+`],"continuation":"read-page-2"}`)
			} else if r.URL.Query().Get("c") == "read-page-2" {
				fmt.Fprintln(w, `{"items":[]}`)
			} else {
				t.Error("unexpected read-state continuation")
				w.WriteHeader(http.StatusBadRequest)
			}
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()

	service := NewBidirectionalSyncService(server.URL, "reader", "test-password", db)
	result, err := service.Sync(t.Context())
	if err != nil || !result.PullSuccess || !result.PushSuccess {
		t.Errorf("full sync failed: %+v, %v", result, err)
	}
	updatedFeed, err := db.GetFeedByID(feedID)
	if err != nil || updatedFeed.FreshRSSStreamID != "feed/2" {
		t.Errorf("existing feed ID %d was not remapped: %+v, %v", feedID, updatedFeed, err)
	}
	savedArticle, err := db.GetArticleByURL(newArticleURL, "freshrss")
	if err != nil || savedArticle.FeedID != feedID || !savedArticle.IsRead {
		t.Errorf("new article was not saved under its original local subscription: %+v, %v", savedArticle, err)
	}
	preservedArticle, err := db.GetArticleByURL(oldArticleURL, "freshrss")
	if err != nil || preservedArticle.ID != oldArticle.ID {
		t.Errorf("existing article was not preserved: %+v, %v", preservedArticle, err)
	}
	if got := readPages.Load(); got != 2 {
		t.Errorf("read-state pages = %d, want 2 with snapshot reuse", got)
	}
}

func TestFreshRSSRetriesAnArticlePageAfterBodyTimeout(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		switch requests.Add(1) {
		case 1:
			if query.Get("n") != "10000" || query.Get("c") != "" {
				t.Error("unexpected first page request")
			}
			fmt.Fprint(w, `{"items":[`)
			w.(http.Flusher).Flush()
			<-r.Context().Done()
		case 2:
			if query.Get("n") != "100" || query.Get("c") != "" {
				t.Error("retry did not reduce the size of the same page")
			}
			fmt.Fprintln(w, `{"items":[{"id":"article-1"}],"continuation":"next-page"}`)
		case 3:
			if query.Get("n") != "100" || query.Get("c") != "next-page" {
				t.Error("next request did not retain the reduced page size and continuation")
			}
			fmt.Fprintln(w, `{"items":[]}`)
		default:
			t.Error("unexpected additional page request")
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()

	service := NewBidirectionalSyncService(server.URL, "reader", "test-password", nil)
	service.client.authToken = "test-token"
	service.client.httpClient.Timeout = 200 * time.Millisecond
	var articles []Article
	err := service.eachPage(t.Context(), "feed/42", 10000, func(items []Article) error { articles = append(articles, items...); return nil })
	if err != nil || len(articles) != 1 || requests.Load() != 3 {
		t.Fatalf("expected all pages after a retry: articles=%d requests=%d error=%v", len(articles), requests.Load(), err)
	}
}

func TestFreshRSSBoundedParallelPull(t *testing.T) {
	var active, requests atomic.Int32
	ready := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := active.Add(1)
		defer active.Add(-1)
		if n > 3 || r.URL.Query().Get("n") != "250" {
			t.Errorf("unbounded pull: active=%d query=%s", n, r.URL.RawQuery)
		}
		if requests.Add(1) == 3 {
			close(ready)
		}
		select {
		case <-ready:
		case <-time.After(2 * time.Second):
			t.Error("streams blocked each other")
		}
		fmt.Fprintln(w, "{\"items\":[]}")
	}))
	defer server.Close()
	service := NewBidirectionalSyncService(server.URL, "", "", nil)
	service.client.authToken = "token"
	feeds := make([]Subscription, 8)
	for i := range feeds {
		feeds[i].ID = fmt.Sprintf("feed/%d", i)
	}
	if _, err := service.pullFeeds(t.Context(), feeds); err != nil || requests.Load() != 8 {
		t.Fatalf("requests=%d err=%v", requests.Load(), err)
	}
}
