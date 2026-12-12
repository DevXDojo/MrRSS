package article

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"

	"MrRSS/internal/database"
	"MrRSS/internal/handlers/core"
	"MrRSS/internal/handlers/response"
)

const maxBatchArticles = 5000

type BatchReadRequest struct {
	IDs  []int64 `json:"ids"`
	Read bool    `json:"read"`
}

type BatchStatusRequest struct {
	IDs    []int64                     `json:"ids" validate:"required,min=1,max=5000"`
	Status database.ArticleBatchStatus `json:"status" validate:"required"`
	Value  *bool                       `json:"value" validate:"required"`
}

func decodeArticleBatch(w http.ResponseWriter, r *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128*1024))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return errors.New("invalid article batch request")
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return errors.New("invalid article batch request")
	}
	return nil
}

func validateBatchArticleIDs(requested []int64) ([]int64, error) {
	if len(requested) == 0 || len(requested) > maxBatchArticles {
		return nil, errors.New("article selection must contain between 1 and 5000 IDs")
	}
	ids := make([]int64, 0, len(requested))
	seen := make(map[int64]struct{}, len(requested))
	for _, id := range requested {
		if id <= 0 {
			return nil, errors.New("article IDs must be positive")
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids, nil
}

// HandleGetUnreadCounts returns unread counts for all feeds.
// @Summary      Get unread counts
// @Description  Get total unread count and per-feed unread counts
// @Tags         articles
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "Unread counts (total + feed_counts map)"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /articles/unread-counts [get]
func HandleGetUnreadCounts(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	// Get total unread count
	totalCount, err := h.DB.GetTotalUnreadCount()
	if err != nil {
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	// Get unread counts per feed
	feedCounts, err := h.DB.GetUnreadCountsForAllFeeds()
	if err != nil {
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	resp := map[string]interface{}{
		"total":       totalCount,
		"feed_counts": feedCounts,
	}

	response.JSON(w, resp)
}

// HandleGetFilterCounts returns article counts for different filters (unread, favorites, read_later, images).
// @Summary      Get filter-specific feed counts
// @Description  Get per-feed counts for different filter types (unread, favorites, read_later, images)
// @Tags         articles
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "Filter counts for all filter types"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /articles/filter-counts [get]
func HandleGetFilterCounts(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	// Get unread counts per feed
	unreadCounts, err := h.DB.GetUnreadCountsForAllFeeds()
	if err != nil {
		log.Printf("[HandleGetFilterCounts] ERROR getting unread counts: %v", err)
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	// Get favorite counts per feed
	favoriteCounts, err := h.DB.GetFavoriteCountsForAllFeeds()
	if err != nil {
		log.Printf("[HandleGetFilterCounts] ERROR getting favorite counts: %v", err)
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	// Get favorite AND unread counts per feed
	favoriteUnreadCounts, err := h.DB.GetFavoriteUnreadCountsForAllFeeds()
	if err != nil {
		log.Printf("[HandleGetFilterCounts] ERROR getting favorite unread counts: %v", err)
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	// Get read_later counts per feed
	readLaterCounts, err := h.DB.GetReadLaterCountsForAllFeeds()
	if err != nil {
		log.Printf("[HandleGetFilterCounts] ERROR getting read_later counts: %v", err)
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	// Get read_later AND unread counts per feed
	readLaterUnreadCounts, err := h.DB.GetReadLaterUnreadCountsForAllFeeds()
	if err != nil {
		log.Printf("[HandleGetFilterCounts] ERROR getting read_later unread counts: %v", err)
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	// Get image mode counts per feed
	imageCounts, err := h.DB.GetImageModeCountsForAllFeeds()
	if err != nil {
		log.Printf("[HandleGetFilterCounts] ERROR getting image counts: %v", err)
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	// Get image unread counts per feed
	imageUnreadCounts, err := h.DB.GetImageUnreadCountsForAllFeeds()
	if err != nil {
		log.Printf("[HandleGetFilterCounts] ERROR getting image unread counts: %v", err)
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	resp := map[string]interface{}{
		"unread":            unreadCounts,
		"favorites":         favoriteCounts,
		"favorites_unread":  favoriteUnreadCounts,
		"read_later":        readLaterCounts,
		"read_later_unread": readLaterUnreadCounts,
		"images":            imageCounts,
		"images_unread":     imageUnreadCounts,
	}

	response.JSON(w, resp)
}

// HandleMarkAllAsRead marks all articles as read.
// @Summary      Mark all articles as read
// @Description  Mark all articles as read globally, by feed, or by category
// @Tags         articles
// @Accept       json
// @Produce      json
// @Param        feed_id   query     int64   false  "Mark all as read for specific feed ID"
// @Param        category  query     string  false  "Mark all as read for specific category"
// @Success      200  {string}  string  "Articles marked as read successfully"
// @Failure      400  {object}  map[string]string  "Bad request (invalid feed_id)"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /articles/mark-all-read [post]
func HandleMarkAllAsRead(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	feedIDStr := query.Get("feed_id")
	categoryValues, hasCategory := query["category"]
	category := ""
	if len(categoryValues) > 0 {
		category = categoryValues[0]
	}

	var syncReqs []database.SyncRequest
	var err error

	if feedIDStr != "" {
		// Mark all as read for a specific feed
		feedID, parseErr := strconv.ParseInt(feedIDStr, 10, 64)
		if parseErr != nil {
			response.Error(w, parseErr, http.StatusBadRequest)
			return
		}
		syncReqs, err = h.DB.MarkAllAsReadForFeedWithSync(feedID)
	} else if hasCategory {
		// Mark all as read for a specific category
		syncReqs, err = h.DB.MarkAllAsReadForCategoryWithSync(category)
	} else {
		// Mark all as read globally
		syncReqs, err = h.DB.MarkAllAsReadWithSync()
	}

	if err != nil {
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	// Perform immediate sync to FreshRSS if needed
	if len(syncReqs) > 0 {
		go performImmediateBulkSync(h, syncReqs)
	}

	w.WriteHeader(http.StatusOK)
}

// HandleMarkArticlesRead updates the read state of an explicit article selection.
// @Summary      Mark selected articles as read or unread
// @Description  Update the read state of up to 5000 selected articles and sync supported reader services
// @Tags         articles
// @Accept       json
// @Produce      json
// @Param        request  body      BatchReadRequest  true  "Selected article IDs and target read state"
// @Success      200      {object}  map[string]interface{}
// @Failure      400      {object}  map[string]string
// @Failure      405      {object}  map[string]string
// @Failure      500      {object}  map[string]string
// @Router       /articles/read-batch [post]
func HandleMarkArticlesRead(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	var request BatchReadRequest
	if err := decodeArticleBatch(w, r, &request); err != nil {
		response.Error(w, err, http.StatusBadRequest)
		return
	}
	ids, err := validateBatchArticleIDs(request.IDs)
	if err != nil {
		response.Error(w, err, http.StatusBadRequest)
		return
	}

	syncReqs, err := h.DB.MarkArticlesReadWithSync(ids, request.Read)
	if err != nil {
		response.Error(w, err, http.StatusInternalServerError)
		return
	}
	if len(syncReqs) > 0 {
		go performImmediateBulkSync(h, syncReqs)
	}

	response.JSON(w, map[string]interface{}{
		"success": true,
		"updated": len(ids),
	})
}

// HandleSetArticlesStatus applies a favorite or read-later state to selected articles.
// @Summary      Update selected article favorites or read-later state
// @Description  Set the requested state for up to 5000 article IDs. Favorite changes are queued for enabled reader services.
// @Tags         articles
// @Accept       json
// @Produce      json
// @Param        request  body  BatchStatusRequest  true  "Article IDs, status (favorite or read_later), and target boolean value"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]string
// @Failure      405  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /articles/status-batch [post]
func HandleSetArticlesStatus(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}
	var request BatchStatusRequest
	if err := decodeArticleBatch(w, r, &request); err != nil {
		response.Error(w, err, http.StatusBadRequest)
		return
	}
	ids, err := validateBatchArticleIDs(request.IDs)
	if err != nil {
		response.Error(w, err, http.StatusBadRequest)
		return
	}
	if request.Value == nil || (request.Status != database.ArticleBatchFavorite && request.Status != database.ArticleBatchReadLater) {
		response.Error(w, errors.New("a supported article status and boolean value are required"), http.StatusBadRequest)
		return
	}
	updated, err := h.DB.SetArticleBatchStatus(r.Context(), ids, request.Status, *request.Value)
	if err != nil {
		log.Printf("Failed to update selected article statuses: %v", err)
		response.Error(w, nil, http.StatusInternalServerError)
		return
	}
	response.JSON(w, map[string]interface{}{"success": true, "updated": updated})
}

// HandleClearReadLater removes all articles from the read later list.
// @Summary      Clear read-later list
// @Description  Remove all articles from the read-later list
// @Tags         articles
// @Accept       json
// @Produce      json
// @Success      200  {string}  string  "Read-later list cleared successfully"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /articles/clear-read-later [post]
func HandleClearReadLater(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	err := h.DB.ClearReadLater()
	if err != nil {
		response.Error(w, err, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// HandleRefresh triggers a refresh of all feeds.
// @Summary      Refresh all feeds
// @Description  Trigger a background refresh of all feeds
// @Tags         articles
// @Accept       json
// @Produce      json
// @Success      200  {string}  string  "Refresh started successfully"
// @Router       /refresh [post]
func HandleRefresh(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	// Mark progress as running before starting goroutine
	// This ensures the frontend immediately sees is_running=true
	taskManager := h.Fetcher.GetTaskManager()
	taskManager.MarkRunning()

	// Manual refresh - fetches all feeds in background
	go h.Fetcher.FetchAll(context.Background(), true)

	// Return success response
	response.JSON(w, map[string]string{"status": "refreshing"})
}

// HandleCleanupArticles triggers manual cleanup of unimportant articles.
// It preserves read, favorited, and read-later articles and their cached content.
// @Summary      Cleanup unimportant articles
// @Description  Delete unread articles that are neither favorited nor saved for later
// @Tags         articles
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "Cleanup statistics (deleted, articles, contents, type)"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /articles/cleanup [post]
func HandleCleanupArticles(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	articleCount, err := h.DB.CleanupUnimportantArticles()
	if err != nil {
		log.Printf("Error cleaning up unimportant articles: %v", err)
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	log.Printf("Manual cleanup: deleted %d unimportant articles", articleCount)
	response.JSON(w, map[string]interface{}{
		"deleted":  articleCount,
		"articles": articleCount,
		"contents": int64(0),
		"type":     "unimportant",
	})
}

// HandleCleanupArticleContent triggers manual cleanup of article content cache.
// @Summary      Cleanup article content cache
// @Description  Clear all cached article content (articles remain, only content cache is cleared)
// @Tags         articles
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "Cleanup result (success, entries_cleaned)"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /articles/cleanup-content [post]
func HandleCleanupArticleContent(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	count, err := h.DB.CleanupAllArticleContents()
	if err != nil {
		log.Printf("Error cleaning up article content cache: %v", err)
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	log.Printf("Cleaned up %d article content entries", count)
	if h.ContentCache != nil {
		h.ContentCache.Clear()
	}
	response.JSON(w, map[string]interface{}{
		"success":         true,
		"entries_cleaned": count,
	})
}

// HandleGetArticleContentCacheInfo returns information about article content cache.
// @Summary      Get article content cache info
// @Description  Get statistics about the article content cache
// @Tags         articles
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "Cache info (cached_articles count)"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /articles/content-cache-info [get]
func HandleGetArticleContentCacheInfo(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	count, err := h.DB.GetArticleContentCount()
	if err != nil {
		log.Printf("Error getting article content cache info: %v", err)
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	response.JSON(w, map[string]interface{}{
		"cached_articles": count,
	})
}

// HandleMarkRelativeToArticle marks articles as read relative to a reference article's published time.
// @Summary      Mark articles relative to reference article
// @Description  Marks articles as read based on their published time relative to a reference article (above = newer, below = older)
// @Tags         articles
// @Accept       json
// @Produce      json
// @Param        id        query     int64   true   "Reference article ID"
// @Param        direction query     string true   "Direction: 'above' for newer articles, 'below' for older articles"  Enums(above, below)
// @Param        feed_id   query     int64   false  "Optional: only mark articles from this feed"
// @Param        category  query     string false  "Optional: only mark articles from this category"
// @Success      200  {object}  map[string]interface{}  "Number of articles marked as read"
// @Failure      400  {object}  map[string]string  "Bad request"
// @Failure      404  {object}  map[string]string  "Article not found"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /articles/mark-relative [post]
func HandleMarkRelativeToArticle(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	// Get reference article ID
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		response.Error(w, err, http.StatusBadRequest)
		return
	}

	// Get direction
	direction := r.URL.Query().Get("direction")
	if direction != "above" && direction != "below" {
		response.Error(w, nil, http.StatusBadRequest)
		return
	}

	// Get optional feed_id and category
	var feedID int64
	if feedIDStr := r.URL.Query().Get("feed_id"); feedIDStr != "" {
		feedID, err = strconv.ParseInt(feedIDStr, 10, 64)
		if err != nil {
			response.Error(w, err, http.StatusBadRequest)
			return
		}
	}

	category := r.URL.Query().Get("category")

	// Get the reference article to find its published_at time
	article, err := h.DB.GetArticleByID(id)
	if err != nil {
		log.Printf("[HandleMarkRelativeToArticle] Error getting article: %v", err)
		response.Error(w, err, http.StatusNotFound)
		return
	}

	if article == nil {
		response.Error(w, err, http.StatusNotFound)
		return
	}

	// Mark articles relative to this article's published time
	count, syncReqs, err := h.DB.MarkArticlesRelativeToPublishedTimeWithSync(article.PublishedAt, direction, feedID, category)
	if err != nil {
		log.Printf("[HandleMarkRelativeToArticle] Error marking articles: %v", err)
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	// Perform immediate sync to FreshRSS if needed
	if len(syncReqs) > 0 {
		go performImmediateBulkSync(h, syncReqs)
	}

	response.JSON(w, map[string]interface{}{
		"success": true,
		"count":   count,
	})
}

// performImmediateBulkSync performs immediate sync for multiple articles to FreshRSS in a background goroutine
func performImmediateBulkSync(h *core.Handler, syncReqs []database.SyncRequest) {
	for i := range syncReqs {
		performImmediateSync(h, &syncReqs[i])
	}
}
