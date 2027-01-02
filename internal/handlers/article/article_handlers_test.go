package article_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"MrRSS/internal/database"
	ff "MrRSS/internal/feed"
	"MrRSS/internal/handlers/article"
	"MrRSS/internal/handlers/core"
	"MrRSS/internal/models"
	"MrRSS/internal/utils/fileutil"
)

func setupHandler(t *testing.T) *core.Handler {
	t.Helper()
	db, err := database.NewDB(":memory:")
	if err != nil {
		t.Fatalf("NewDB error: %v", err)
	}
	if err := db.Init(); err != nil {
		t.Fatalf("db Init error: %v", err)
	}
	f := ff.NewFetcher(db)
	return core.NewHandler(db, f, nil, nil)
}

func TestHandleArticlesFiltersMultipleFeedsBeforePagination(t *testing.T) {
	h := setupHandler(t)
	defer h.DB.Close()
	var ids []int64
	for i := 1; i <= 3; i++ {
		feedID, err := h.DB.AddFeed(&models.Feed{Title: fmt.Sprintf("Feed %d", i), URL: fmt.Sprintf("https://example.org/feed/%d", i)})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, feedID)
		if err := h.DB.SaveArticle(&models.Article{FeedID: feedID, Title: fmt.Sprintf("Story %d", i), URL: fmt.Sprintf("https://example.org/story/%d", i), PublishedAt: time.Unix(int64(i), 0), OriginalSummary: "Description"}); err != nil {
			t.Fatal(err)
		}
	}
	w := httptest.NewRecorder()
	query := fmt.Sprintf("?filter=all&feed_ids=%d,%d&limit=1&include_original_summary=true", ids[0], ids[1])
	article.HandleArticles(h, w, httptest.NewRequest(http.MethodGet, "/api/articles"+query, nil))
	var got []models.Article
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &got) != nil || len(got) != 1 || got[0].FeedID != ids[1] || got[0].OriginalSummary != "Description" {
		t.Fatalf("unexpected filtered page: %d %s", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	article.HandleArticles(h, w, httptest.NewRequest(http.MethodGet, "/api/articles?feed_ids=1,invalid", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("invalid feed IDs accepted: %d", w.Code)
	}
}

func TestHandleArticlesAcceptsDocumentedFilters(t *testing.T) {
	h := setupHandler(t)
	defer h.DB.Close()
	feedID, err := h.DB.AddFeed(&models.Feed{Title: "Feed", URL: "https://example.org/rss"})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range []*models.Article{
		{Title: "Plain", IsRead: true},
		{Title: "Unread"},
		{Title: "Starred", IsRead: true, IsFavorite: true},
		{Title: "Saved", IsRead: true, IsReadLater: true},
	} {
		item.FeedID = feedID
		item.URL = "https://example.org/" + item.Title
		item.PublishedAt = time.Unix(1, 0)
		if err := h.DB.SaveArticle(item); err != nil {
			t.Fatal(err)
		}
	}
	for filter, want := range map[string]string{
		"unread":     "Unread",
		"favorite":   "Starred",
		"favorites":  "Starred",
		"read_later": "Saved",
		"readLater":  "Saved",
	} {
		w := httptest.NewRecorder()
		article.HandleArticles(h, w, httptest.NewRequest(http.MethodGet, "/api/articles?filter="+filter, nil))
		var got []models.Article
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].Title != want {
			t.Errorf("filter=%s: want only %q, got %d articles", filter, want, len(got))
		}
	}
}

func TestArticleFilterValidation(t *testing.T) {
	h := setupHandler(t)
	defer h.DB.Close()
	for filter, want := range map[string]int{"": 200, "all": 200, "imageGallery": 200, "nonsense": 400} {
		w := httptest.NewRecorder()
		article.HandleArticles(h, w, httptest.NewRequest(http.MethodGet, "/api/articles?filter="+filter, nil))
		if w.Code != want {
			t.Errorf("filter %q got %d want %d", filter, w.Code, want)
		}
	}
}

func TestHandleArticlesLookupByID(t *testing.T) {
	h := setupHandler(t)
	defer h.DB.Close()
	feedID, err := h.DB.AddFeed(&models.Feed{Title: "Ticker source", URL: "https://example.org/rss"})
	if err != nil {
		t.Fatal(err)
	}
	item := &models.Article{FeedID: feedID, Title: "Selected headline", URL: "https://example.org/post", IsRead: true}
	if err := h.DB.SaveArticle(item); err != nil {
		t.Fatal(err)
	}
	id, err := h.DB.GetSavedArticleID(item)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		query  string
		status int
	}{
		{fmt.Sprintf("id=%d&filter=unread&sort_order=oldest&page=999", id), http.StatusOK},
		{"id=0", http.StatusBadRequest}, {"id=-1", http.StatusBadRequest}, {"id=abc", http.StatusBadRequest}, {"id=999999", http.StatusNotFound},
	} {
		w := httptest.NewRecorder()
		article.HandleArticles(h, w, httptest.NewRequest(http.MethodGet, "/api/articles?"+tc.query, nil))
		if w.Code != tc.status {
			t.Fatalf("%s: status=%d body=%s", tc.query, w.Code, w.Body.String())
		}
		if w.Code == http.StatusOK {
			var got []models.Article
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 || got[0].ID != id || !got[0].IsRead || got[0].FeedTitle != "Ticker source" {
				t.Fatalf("wrong selected article: %+v", got)
			}
		}
	}
}

func TestHandleArticles_ListAndImageGallery(t *testing.T) {
	h := setupHandler(t)

	// Add a feed and articles
	feedID, err := h.DB.AddFeed(&models.Feed{Title: "F", URL: "http://x"})
	if err != nil {
		t.Fatalf("AddFeed: %v", err)
	}

	now := time.Now()
	articles := []*models.Article{
		{FeedID: feedID, Title: "a1", URL: "u1", PublishedAt: now.Add(-time.Hour)},
		{FeedID: feedID, Title: "a2", URL: "u2", PublishedAt: now},
	}
	if err := h.DB.SaveArticles(context.Background(), articles); err != nil {
		t.Fatalf("SaveArticles: %v", err)
	}

	// Call HandleArticles
	req := httptest.NewRequest(http.MethodGet, "/api/articles", nil)
	w := httptest.NewRecorder()
	article.HandleArticles(h, w, req)
	if w.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Result().StatusCode)
	}
	var got []models.Article
	if err := json.NewDecoder(w.Result().Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got) < 2 {
		t.Fatalf("expected >=2 articles, got %d", len(got))
	}
	oldestReq := httptest.NewRequest(http.MethodGet, "/api/articles?sort_order=oldest", nil)
	oldestRecorder := httptest.NewRecorder()
	article.HandleArticles(h, oldestRecorder, oldestReq)
	var oldestFirst []models.Article
	if err := json.NewDecoder(oldestRecorder.Result().Body).Decode(&oldestFirst); err != nil {
		t.Fatalf("decode oldest articles: %v", err)
	}
	if len(oldestFirst) < 2 || oldestFirst[0].Title != "a1" {
		t.Fatalf("oldest articles = %#v, want a1 first", oldestFirst)
	}

	// Image gallery: mark feed as image mode and add image article
	if err := h.DB.UpdateFeed(feedID, "F", "http://x", "", "", false, "", false, 0, true, "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", 0); err != nil {
		t.Fatalf("UpdateFeed: %v", err)
	}
	imgArticle := &models.Article{FeedID: feedID, Title: "img", URL: "iu", ImageURL: "http://img", PublishedAt: time.Now()}
	if err := h.DB.SaveArticles(context.Background(), []*models.Article{imgArticle}); err != nil {
		t.Fatalf("SaveArticles img: %v", err)
	}

	req2 := httptest.NewRequest(http.MethodGet, "/api/articles/image_gallery", nil)
	w2 := httptest.NewRecorder()
	article.HandleImageGalleryArticles(h, w2, req2)
	if w2.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200 image gallery, got %d", w2.Result().StatusCode)
	}
	var imgs []models.Article
	if err := json.NewDecoder(w2.Result().Body).Decode(&imgs); err != nil {
		t.Fatalf("decode imgs: %v", err)
	}
	if len(imgs) == 0 {
		t.Fatalf("expected image articles, got 0")
	}

	videoArticle := &models.Article{FeedID: feedID, Title: "video", URL: "vu", ImageURL: "http://thumb", VideoURL: "https://video.example/watch", PublishedAt: time.Now()}
	if err := h.DB.SaveArticles(context.Background(), []*models.Article{videoArticle}); err != nil {
		t.Fatalf("SaveArticles video: %v", err)
	}

	for mediaType, wantTitle := range map[string]string{"images": "img", "videos": "video"} {
		req := httptest.NewRequest(http.MethodGet, "/api/articles/images?media_type="+mediaType, nil)
		w := httptest.NewRecorder()
		article.HandleImageGalleryArticles(h, w, req)
		var filtered []models.Article
		if err := json.NewDecoder(w.Result().Body).Decode(&filtered); err != nil {
			t.Fatalf("decode %s gallery: %v", mediaType, err)
		}
		if len(filtered) != 1 || filtered[0].Title != wantTitle {
			t.Fatalf("%s gallery = %#v, want only %q", mediaType, filtered, wantTitle)
		}
	}

	oldestGalleryReq := httptest.NewRequest(http.MethodGet, "/api/articles/images?sort_order=oldest", nil)
	oldestGalleryRecorder := httptest.NewRecorder()
	article.HandleImageGalleryArticles(h, oldestGalleryRecorder, oldestGalleryReq)
	var oldestGallery []models.Article
	if err := json.NewDecoder(oldestGalleryRecorder.Result().Body).Decode(&oldestGallery); err != nil {
		t.Fatalf("decode oldest gallery: %v", err)
	}
	if len(oldestGallery) != 2 || oldestGallery[0].Title != "img" {
		t.Fatalf("oldest gallery = %#v, want img first", oldestGallery)
	}
}

func TestHandleMarkAllAsRead_EmptyCategoryScopesUncategorized(t *testing.T) {
	h := setupHandler(t)

	uncategorizedFeedID, err := h.DB.AddFeed(&models.Feed{Title: "Uncategorized", URL: "http://uncategorized"})
	if err != nil {
		t.Fatalf("AddFeed uncategorized: %v", err)
	}
	categorizedFeedID, err := h.DB.AddFeed(&models.Feed{Title: "Tech", URL: "http://tech", Category: "Tech"})
	if err != nil {
		t.Fatalf("AddFeed categorized: %v", err)
	}

	uncategorized := &models.Article{
		FeedID:      uncategorizedFeedID,
		Title:       "uncategorized",
		URL:         "http://uncategorized/article",
		PublishedAt: time.Now(),
	}
	categorized := &models.Article{
		FeedID:      categorizedFeedID,
		Title:       "categorized",
		URL:         "http://tech/article",
		PublishedAt: time.Now(),
	}
	if err := h.DB.SaveArticles(context.Background(), []*models.Article{uncategorized, categorized}); err != nil {
		t.Fatalf("SaveArticles: %v", err)
	}

	uncategorizedArticles, err := h.DB.GetArticles("", uncategorizedFeedID, "", true, 10, 0)
	if err != nil || len(uncategorizedArticles) != 1 {
		t.Fatalf("Get uncategorized article: %v", err)
	}
	categorizedArticles, err := h.DB.GetArticles("", categorizedFeedID, "", true, 10, 0)
	if err != nil || len(categorizedArticles) != 1 {
		t.Fatalf("Get categorized article: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/articles/mark-all-read?category=", nil)
	w := httptest.NewRecorder()
	article.HandleMarkAllAsRead(h, w, req)
	if w.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Result().StatusCode)
	}

	uncategorizedAfter, err := h.DB.GetArticleByID(uncategorizedArticles[0].ID)
	if err != nil {
		t.Fatalf("Get uncategorized article after mark: %v", err)
	}
	categorizedAfter, err := h.DB.GetArticleByID(categorizedArticles[0].ID)
	if err != nil {
		t.Fatalf("Get categorized article after mark: %v", err)
	}
	if !uncategorizedAfter.IsRead {
		t.Fatal("uncategorized article should be marked as read")
	}
	if categorizedAfter.IsRead {
		t.Fatal("categorized article should remain unread")
	}
}

func TestArticleActions_MarkRead_Favorite_Hide_ReadLater(t *testing.T) {
	h := setupHandler(t)
	feedID, _ := h.DB.AddFeed(&models.Feed{Title: "F2", URL: "http://y"})

	a := &models.Article{FeedID: feedID, Title: "act", URL: "u", PublishedAt: time.Now()}
	if err := h.DB.SaveArticles(context.Background(), []*models.Article{a}); err != nil {
		t.Fatalf("SaveArticles: %v", err)
	}
	// fetch saved article id
	arts, err := h.DB.GetArticles("", feedID, "", true, 10, 0)
	if err != nil || len(arts) == 0 {
		t.Fatalf("GetArticles: %v", err)
	}
	id := arts[0].ID

	// Mark unread -> read
	req := httptest.NewRequest(http.MethodPost, "/api/articles/mark-read-sync?id="+fmt.Sprint(id)+"&read=true", nil)
	w := httptest.NewRecorder()
	article.HandleMarkReadWithImmediateSync(h, w, req)
	if w.Result().StatusCode != http.StatusOK {
		t.Fatalf("mark read failed: %d", w.Result().StatusCode)
	}

	// Toggle favorite
	req2 := httptest.NewRequest(http.MethodPost, "/api/articles/toggle-favorite-sync?id="+fmt.Sprint(id), nil)
	w2 := httptest.NewRecorder()
	article.HandleToggleFavoriteWithImmediateSync(h, w2, req2)
	if w2.Result().StatusCode != http.StatusOK {
		t.Fatalf("toggle fav failed: %d", w2.Result().StatusCode)
	}

	// Toggle hide (invalid method GET -> 405)
	req3 := httptest.NewRequest(http.MethodGet, "/api/articles/toggle_hide?id="+fmt.Sprint(id), nil)
	w3 := httptest.NewRecorder()
	article.HandleToggleHideArticle(h, w3, req3)
	if w3.Result().StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET hide, got %d", w3.Result().StatusCode)
	}

	// Proper POST hide
	req4 := httptest.NewRequest(http.MethodPost, "/api/articles/toggle_hide?id="+fmt.Sprint(id), nil)
	w4 := httptest.NewRecorder()
	article.HandleToggleHideArticle(h, w4, req4)
	if w4.Result().StatusCode != http.StatusOK {
		t.Fatalf("toggle hide failed: %d", w4.Result().StatusCode)
	}

	// Toggle read later (POST)
	req5 := httptest.NewRequest(http.MethodPost, "/api/articles/toggle_read_later?id="+fmt.Sprint(id), nil)
	w5 := httptest.NewRecorder()
	article.HandleToggleReadLater(h, w5, req5)
	if w5.Result().StatusCode != http.StatusOK {
		t.Fatalf("toggle read later failed: %d", w5.Result().StatusCode)
	}
}

func TestHandleMarkArticlesRead(t *testing.T) {
	h := setupHandler(t)
	feedID, err := h.DB.AddFeed(&models.Feed{Title: "Batch", URL: "http://batch"})
	if err != nil {
		t.Fatalf("AddFeed: %v", err)
	}
	articles := []*models.Article{
		{FeedID: feedID, Title: "first", URL: "http://batch/1", PublishedAt: time.Now()},
		{FeedID: feedID, Title: "second", URL: "http://batch/2", PublishedAt: time.Now()},
	}
	if err := h.DB.SaveArticles(context.Background(), articles); err != nil {
		t.Fatalf("SaveArticles: %v", err)
	}
	saved, err := h.DB.GetArticles("", feedID, "", true, 10, 0)
	if err != nil || len(saved) != 2 {
		t.Fatalf("GetArticles: %v (count %d)", err, len(saved))
	}

	body := fmt.Sprintf(`{"ids":[%d,%d,%d],"read":true}`, saved[0].ID, saved[1].ID, saved[0].ID)
	req := httptest.NewRequest(http.MethodPost, "/api/articles/read-batch", strings.NewReader(body))
	recorder := httptest.NewRecorder()
	article.HandleMarkArticlesRead(h, recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	var result struct {
		Updated int `json:"updated"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if result.Updated != 2 {
		t.Fatalf("updated = %d, want 2 unique articles", result.Updated)
	}
	for _, savedArticle := range saved {
		updated, err := h.DB.GetArticleByID(savedArticle.ID)
		if err != nil || updated == nil || !updated.IsRead {
			t.Fatalf("article %d was not marked read: %v", savedArticle.ID, err)
		}
	}

	invalid := httptest.NewRequest(http.MethodPost, "/api/articles/read-batch", strings.NewReader(`{"ids":[],"read":false}`))
	invalidRecorder := httptest.NewRecorder()
	article.HandleMarkArticlesRead(h, invalidRecorder, invalid)
	if invalidRecorder.Code != http.StatusBadRequest {
		t.Fatalf("empty selection status = %d, want 400", invalidRecorder.Code)
	}
}

func TestHandleSetArticlesStatusUpdatesOnlySelectedArticles(t *testing.T) {
	h := setupHandler(t)
	if err := h.DB.SetSetting("freshrss_enabled", "true"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.DB.Exec(`INSERT INTO feeds (id, title, url, is_freshrss_source, sync_provider)
		VALUES (1, 'Remote', 'https://example.org/feed', 1, 'freshrss')`); err != nil {
		t.Fatal(err)
	}
	if _, err := h.DB.Exec(`INSERT INTO articles (id, feed_id, title, url)
		VALUES (1, 1, 'Selected', 'https://example.org/1'), (2, 1, 'Unselected', 'https://example.org/2')`); err != nil {
		t.Fatal(err)
	}
	request := func(body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, "/api/articles/status-batch", strings.NewReader(body))
		article.HandleSetArticlesStatus(h, w, r)
		if w.Code != want {
			t.Fatalf("got HTTP %d, want %d: %s", w.Code, want, w.Body.String())
		}
		return w
	}
	request(`{"ids":[1],"status":"favorite"}`, http.StatusBadRequest)
	request(`{"ids":[1],"status":"invalid","value":true}`, http.StatusBadRequest)
	request(`{"ids":[1,1],"status":"favorite","value":true}`, http.StatusOK)
	repeat := request(`{"ids":[1],"status":"favorite","value":true}`, http.StatusOK)
	if !strings.Contains(repeat.Body.String(), `"updated":0`) {
		t.Fatalf("repeated request should report no changes: %s", repeat.Body.String())
	}
	request(`{"ids":[1],"status":"read_later","value":true}`, http.StatusOK)
	request(`{"ids":[1],"status":"favorite","value":false}`, http.StatusOK)
	for id, wantLater := range map[int64]bool{1: true, 2: false} {
		a, err := h.DB.GetArticleByID(id)
		if err != nil || a.IsRead || a.IsFavorite || a.IsReadLater != wantLater {
			t.Fatalf("incorrect status for article %d: %+v, %v", id, a, err)
		}
	}
	changes, err := h.DB.GetPendingSyncChanges(10, "freshrss")
	if err != nil || len(changes) != 1 || changes[0].Action != "unstar" {
		t.Fatalf("expected only the latest unstar sync change: %+v, %v", changes, err)
	}
	request(`{"ids":[1],"status":"favorite","value":true}`, http.StatusOK)
	changes, err = h.DB.GetPendingSyncChanges(10, "freshrss")
	if err != nil || len(changes) != 1 || changes[0].Action != "star" {
		t.Fatalf("expected the re-added favorite to replace the unstar change: %+v, %v", changes, err)
	}
}

func TestHandleReloadArticleContentClearsOnlyArticleContent(t *testing.T) {
	h := setupHandler(t)
	feedID, err := h.DB.AddFeed(&models.Feed{Title: "Reload Feed", URL: "http://example.com/feed"})
	if err != nil {
		t.Fatalf("AddFeed: %v", err)
	}

	articleModel := &models.Article{
		FeedID:      feedID,
		Title:       "Reload Article",
		URL:         "http://example.com/article",
		PublishedAt: time.Now(),
	}
	if err := h.DB.SaveArticles(context.Background(), []*models.Article{articleModel}); err != nil {
		t.Fatalf("SaveArticles: %v", err)
	}

	articles, err := h.DB.GetArticles("", feedID, "", true, 10, 0)
	if err != nil || len(articles) == 0 {
		t.Fatalf("GetArticles: %v", err)
	}
	articleID := articles[0].ID
	if err := h.DB.SetArticleContent(articleID, "<p>cached</p>"); err != nil {
		t.Fatalf("SetArticleContent: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/articles/reload-content?id="+fmt.Sprint(articleID), nil)
	w := httptest.NewRecorder()
	article.HandleReloadArticleContent(h, w, req)

	if w.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", w.Result().StatusCode, w.Body.String())
	}

	if _, found, err := h.DB.GetArticleContent(articleID); err != nil {
		t.Fatalf("GetArticleContent: %v", err)
	} else if found {
		t.Fatalf("expected article content cache to be cleared")
	}

	if _, err := h.DB.GetArticleByID(articleID); err != nil {
		t.Fatalf("article should remain after content reload: %v", err)
	}
}

func TestHandleCleanupArticlesPreservesProtectedArticles(t *testing.T) {
	h := setupHandler(t)
	feedID, err := h.DB.AddFeed(&models.Feed{Title: "Cleanup Feed", URL: "http://example.com/cleanup"})
	if err != nil {
		t.Fatalf("AddFeed: %v", err)
	}

	articles := []*models.Article{
		{FeedID: feedID, Title: "Delete", URL: "http://example.com/delete", PublishedAt: time.Now()},
		{FeedID: feedID, Title: "Read", URL: "http://example.com/read", PublishedAt: time.Now(), IsRead: true},
		{FeedID: feedID, Title: "Favorite", URL: "http://example.com/favorite", PublishedAt: time.Now(), IsFavorite: true},
		{FeedID: feedID, Title: "Read Later", URL: "http://example.com/read-later", PublishedAt: time.Now(), IsReadLater: true},
	}
	if err := h.DB.SaveArticles(context.Background(), articles); err != nil {
		t.Fatalf("SaveArticles: %v", err)
	}

	savedArticles, err := h.DB.GetArticles("", feedID, "", false, 10, 0)
	if err != nil {
		t.Fatalf("GetArticles: %v", err)
	}
	for _, savedArticle := range savedArticles {
		if err := h.DB.SetArticleContent(savedArticle.ID, "cached "+savedArticle.Title); err != nil {
			t.Fatalf("SetArticleContent: %v", err)
		}
	}

	getReq := httptest.NewRequest(http.MethodGet, "/api/articles/cleanup", nil)
	getRecorder := httptest.NewRecorder()
	article.HandleCleanupArticles(h, getRecorder, getReq)
	if getRecorder.Result().StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected GET cleanup to return 405, got %d", getRecorder.Result().StatusCode)
	}

	postReq := httptest.NewRequest(http.MethodPost, "/api/articles/cleanup", nil)
	postRecorder := httptest.NewRecorder()
	article.HandleCleanupArticles(h, postRecorder, postReq)
	if postRecorder.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected cleanup to return 200, got %d: %s", postRecorder.Result().StatusCode, postRecorder.Body.String())
	}

	var result struct {
		Deleted  int64  `json:"deleted"`
		Articles int64  `json:"articles"`
		Contents int64  `json:"contents"`
		Type     string `json:"type"`
	}
	if err := json.NewDecoder(postRecorder.Result().Body).Decode(&result); err != nil {
		t.Fatalf("decode cleanup response: %v", err)
	}
	if result.Deleted != 1 || result.Articles != 1 || result.Contents != 0 || result.Type != "unimportant" {
		t.Fatalf("unexpected cleanup response: %+v", result)
	}

	remaining, err := h.DB.GetArticles("", feedID, "", false, 10, 0)
	if err != nil {
		t.Fatalf("GetArticles after cleanup: %v", err)
	}
	if len(remaining) != 3 {
		t.Fatalf("expected 3 protected articles, got %d", len(remaining))
	}
	for _, remainingArticle := range remaining {
		if _, found, err := h.DB.GetArticleContent(remainingArticle.ID); err != nil || !found {
			t.Fatalf("expected cached content for %q to remain, found=%v, err=%v", remainingArticle.Title, found, err)
		}
	}
}

func TestHandleExportToObsidian(t *testing.T) {
	h := setupHandler(t)

	defer h.DB.Close()
	// Enable Obsidian integration
	if err := h.DB.SetSetting("obsidian_enabled", "true"); err != nil {
		t.Fatalf("SetSetting obsidian_enabled: %v", err)
	}
	if err := h.DB.SetSetting("obsidian_vault_path", t.TempDir()); err != nil {
		t.Fatalf("SetSetting obsidian_vault_path: %v", err)
	}

	// Add a feed and article
	feedID, err := h.DB.AddFeed(&models.Feed{Title: "Test Feed", URL: "http://example.com"})
	if err != nil {
		t.Fatalf("AddFeed: %v", err)
	}

	articleModel := &models.Article{
		FeedID:      feedID,
		Title:       "Test Article",
		URL:         "http://example.com/article",
		PublishedAt: time.Now(),
	}
	if err := h.DB.SaveArticles(context.Background(), []*models.Article{articleModel}); err != nil {
		t.Fatalf("SaveArticles: %v", err)
	}

	// Get the article ID
	articles, err := h.DB.GetArticles("", feedID, "", false, 10, 0)
	if err != nil || len(articles) == 0 {
		t.Fatalf("GetArticles: %v", err)
	}
	articleID := articles[0].ID

	// Test export request
	reqBody := fmt.Sprintf(`{"article_id": %d}`, articleID)
	req := httptest.NewRequest(http.MethodPost, "/api/articles/export/obsidian", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	article.HandleExportToObsidian(h, w, req)

	if w.Result().StatusCode != http.StatusOK {
		t.Fatalf("Export failed: %d, body: %s", w.Result().StatusCode, w.Body.String())
	}

	// Verify response
	var response map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response["success"] != "true" {
		t.Fatalf("Export not successful: %v", response)
	}
	old := fileutil.IsServerMode()
	fileutil.SetServerMode(true)
	defer fileutil.SetServerMode(old)
	export := func(want int) {
		t.Helper()
		w := httptest.NewRecorder()
		article.HandleExportToObsidian(h, w, httptest.NewRequest(http.MethodPost, "/api/articles/export/obsidian", strings.NewReader(reqBody)))
		if w.Code != want {
			t.Fatalf("export status %d, want %d", w.Code, want)
		}
	}
	t.Setenv("MRRSS_OBSIDIAN_VAULT", "")
	export(http.StatusForbidden)
	t.Setenv("MRRSS_OBSIDIAN_VAULT", "relative")
	export(http.StatusForbidden)
	vault := t.TempDir()
	t.Setenv("MRRSS_OBSIDIAN_VAULT", vault)
	original := filepath.Join(vault, "Test Article.md")
	if err := os.WriteFile(original, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	export(http.StatusOK)
	if data, err := os.ReadFile(original); err != nil || string(data) != "original" {
		t.Fatal("existing note changed")
	}
	if _, err := os.Stat(filepath.Join(vault, "Test Article (2).md")); err != nil {
		t.Fatal(err)
	}
}
