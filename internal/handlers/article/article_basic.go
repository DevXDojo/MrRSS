package article

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"MrRSS/internal/handlers/core"
	"MrRSS/internal/handlers/response"
	"MrRSS/internal/models"
)

// normalizeArticleFilter maps the filter names documented for the API to the
// ones the frontend and the database layer use.
func normalizeArticleFilter(filter string) (string, bool) {
	switch filter {
	case "favorite":
		return "favorites", true
	case "read_later":
		return "readLater", true
	case "", "all", "unread", "favorites", "readLater":
		return filter, true
	case "imageGallery":
		// The gallery has its own image query. Keep its background article list unfiltered.
		return "", true
	default:
		return "", false
	}
}

// HandleArticles returns articles with filtering and pagination.
// @Summary      Get articles with filtering
// @Description  Retrieve articles with optional filtering by feed, category, status, and pagination
// @Tags         articles
// @Accept       json
// @Produce      json
// @Param        filter    query     string  false  "Filter: 'all', 'unread', 'favorite', 'read_later'"  Enums(all, unread, favorite, read_later)
// @Param        feed_id   query     int64   false  "Filter by feed ID"
// @Param        feed_ids  query     string  false  "Comma-separated feed IDs (overrides feed_id)"
// @Param        include_original_summary query bool false "Include the description supplied by the feed"
// @Param        id        query     int64   false  "Look up one article as a one-item list, independent of filters and pagination"
// @Failure      400  {object} map[string]string "Invalid article ID, feed IDs or filter"
// @Failure      404  {object} map[string]string "Article not found"
// @Param        category  query     string  false  "Filter by category name"
// @Param        only_unread query   bool    false  "Filter for only unread articles"
// @Param        sort_order query    string  false  "Publication order: newest or oldest" Enums(newest, oldest)
// @Param        group_by query      string  false  "Group articles by feed before pagination" Enums(none, date, feed)
// @Param        page      query     int     false  "Page number (default: 1)"  minimum(1)
// @Param        limit     query     int     false  "Items per page (default: 50, max: 500)"  minimum(1)  maximum(500)
// @Success      200  {array}   models.Article  "List of articles"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /articles [get]
func HandleArticles(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if _, lookup := r.URL.Query()["id"]; lookup {
		if r.Method != http.MethodGet {
			response.Error(w, nil, http.StatusMethodNotAllowed)
			return
		}
		id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
		if err != nil || id <= 0 {
			response.Error(w, fmt.Errorf("invalid article ID"), http.StatusBadRequest)
			return
		}
		item, err := h.DB.GetArticleByIDContext(r.Context(), id)
		if errors.Is(err, sql.ErrNoRows) {
			response.Error(w, fmt.Errorf("article not found"), http.StatusNotFound)
			return
		}
		if err != nil {
			response.Error(w, fmt.Errorf("could not load article"), http.StatusInternalServerError)
			return
		}
		response.JSON(w, []models.Article{*item})
		return
	}
	filter, ok := normalizeArticleFilter(r.URL.Query().Get("filter"))
	if !ok {
		response.Error(w, fmt.Errorf("invalid article filter"), http.StatusBadRequest)
		return
	}
	feedIDStr := r.URL.Query().Get("feed_id")
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")
	onlyUnread := r.URL.Query().Get("only_unread") == "true"
	sortOrder := r.URL.Query().Get("sort_order")
	if sortOrder != "oldest" {
		sortOrder = "newest"
	}

	// Check if category parameter exists (even if empty string)
	// We need to distinguish between "no category parameter" and "category='' for uncategorized"
	// Use a special value "\x00" to represent explicit uncategorized filtering
	var category string
	if _, exists := r.URL.Query()["category"]; exists {
		category = r.URL.Query().Get("category")
		// If category is empty string, convert to special value for database layer
		if category == "" {
			category = "\x00" // Special value for uncategorized
		}
	}

	var feedIDs []int64
	if raw := r.URL.Query().Get("feed_ids"); raw != "" {
		for _, value := range strings.Split(raw, ",") {
			id, err := strconv.ParseInt(value, 10, 64)
			if err != nil || id <= 0 || len(feedIDs) >= 1000 {
				response.Error(w, fmt.Errorf("invalid feed_ids"), http.StatusBadRequest)
				return
			}
			feedIDs = append(feedIDs, id)
		}
	} else if feedID, err := strconv.ParseInt(feedIDStr, 10, 64); err == nil && feedID > 0 {
		feedIDs = []int64{feedID}
	}

	page := 1
	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}

	limit := 50
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
		limit = l
	}

	offset := (page - 1) * limit

	// Get show_hidden_articles setting
	showHiddenStr, _ := h.DB.GetSetting("show_hidden_articles")
	showHidden := showHiddenStr == "true"

	articles, err := h.DB.ListArticles(r.Context(), filter, feedIDs, category, showHidden, onlyUnread,
		r.URL.Query().Get("include_original_summary") == "true", sortOrder, r.URL.Query().Get("group_by"), limit, offset)
	if err != nil {
		response.Error(w, err, http.StatusInternalServerError)
		return
	}
	response.JSON(w, articles)
}

// HandleToggleHideArticle toggles the hidden status of an article.
// @Summary      Toggle article hidden status
// @Description  Toggle the hidden status of an article (hidden articles are filtered out by default)
// @Tags         articles
// @Accept       json
// @Produce      json
// @Param        id   query     int64   true  "Article ID"
// @Success      200  {object}  map[string]bool  "Success status"
// @Failure      400  {object}  map[string]string  "Bad request"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /articles/toggle-hide [post]
func HandleToggleHideArticle(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Error(w, err, http.StatusBadRequest)
		return
	}

	if err := h.DB.ToggleArticleHidden(id); err != nil {
		log.Printf("Error toggling article hidden status: %v", err)
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	response.JSON(w, map[string]bool{"success": true})
}

// HandleToggleReadLater toggles the read later status of an article.
// @Summary      Toggle article read-later status
// @Description  Toggle the read-later status of an article (add to/remove from reading list)
// @Tags         articles
// @Accept       json
// @Produce      json
// @Param        id   query     int64   true  "Article ID"
// @Success      200  {object}  map[string]bool  "Success status"
// @Failure      400  {object}  map[string]string  "Bad request"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /articles/toggle-read-later [post]
func HandleToggleReadLater(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Error(w, err, http.StatusBadRequest)
		return
	}

	if err := h.DB.ToggleReadLater(id); err != nil {
		log.Printf("Error toggling article read later status: %v", err)
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	response.JSON(w, map[string]bool{"success": true})
}

// HandleImageGalleryArticles returns articles from image mode feeds with pagination.
// @Summary      Get image gallery articles
// @Description  Retrieve articles from image-mode feeds (visual/rss-gallery feeds) with pagination
// @Tags         articles
// @Accept       json
// @Produce      json
// @Param        feed_id     query     int64   false  "Filter by feed ID"
// @Param        category    query     string  false  "Filter by category name"
// @Param        only_unread query     bool    false  "Filter for only unread articles"
// @Param        media_type  query     string  false  "Filter by media type: all, images, or videos"
// @Param        sort_order  query     string  false  "Publication order: newest or oldest" Enums(newest, oldest)
// @Param        page        query     int     false  "Page number (default: 1)"  minimum(1)
// @Param        limit       query     int     false  "Items per page (default: 50)"  minimum(1)
// @Success      200  {array}   models.Article  "List of image gallery articles"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /articles/images [get]
func HandleImageGalleryArticles(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")
	feedIDStr := r.URL.Query().Get("feed_id")
	onlyUnreadStr := r.URL.Query().Get("only_unread")
	mediaType := r.URL.Query().Get("media_type")
	if mediaType != "images" && mediaType != "videos" {
		mediaType = "all"
	}
	sortOrder := r.URL.Query().Get("sort_order")
	if sortOrder != "oldest" {
		sortOrder = "newest"
	}

	// Check if category parameter exists (even if empty string)
	// We need to distinguish between "no category parameter" and "category='' for uncategorized"
	// Use a special value "\x00" to represent explicit uncategorized filtering
	var category string
	if _, exists := r.URL.Query()["category"]; exists {
		category = r.URL.Query().Get("category")
		// If category is empty string, convert to special value for database layer
		if category == "" {
			category = "\x00" // Special value for uncategorized
		}
	}

	var feedID int64
	if feedIDStr != "" {
		feedID, _ = strconv.ParseInt(feedIDStr, 10, 64)
	}

	page := 1
	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}

	limit := 50
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
		limit = l
	}

	offset := (page - 1) * limit

	// Get show_hidden_articles setting
	showHiddenStr, _ := h.DB.GetSetting("show_hidden_articles")
	showHidden := showHiddenStr == "true"

	// Parse only_unread parameter
	onlyUnread := onlyUnreadStr == "true"

	articles, err := h.DB.GetImageGalleryArticlesSorted(feedID, category, showHidden, onlyUnread, mediaType, sortOrder, limit, offset)
	if err != nil {
		response.Error(w, err, http.StatusInternalServerError)
		return
	}
	response.JSON(w, articles)
}
