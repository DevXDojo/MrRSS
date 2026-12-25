package freshrss

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"MrRSS/internal/database"
	"MrRSS/internal/freshrss"
	"MrRSS/internal/handlers/core"
	"MrRSS/internal/handlers/response"
)

func requestProvider(r *http.Request) string {
	if strings.HasPrefix(r.URL.Path, "/api/miniflux/") {
		return "miniflux"
	}
	return "freshrss"
}

// HandleSyncFeed syncs articles for a single FreshRSS feed
// @Summary      Sync a single feed
// @Description  Synchronize a feed with the reader service selected by the URL.
// @Tags         freshrss,miniflux
// @Accept       json
// @Produce      json
// @Param        stream_id  query     string  true  "Reader stream ID"
// @Success      200  {object}  map[string]interface{}  "Sync started status (status, message)"
// @Failure      400  {object}  map[string]string  "Reader disabled, incomplete settings or missing stream ID"
// @Failure      409  {object}  map[string]string  "Sync already running"
// @Router       /freshrss/sync-feed [post]
// @Router       /miniflux/sync-feed [post]
func HandleSyncFeed(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	// Get stream_id from query parameter
	streamID := r.URL.Query().Get("stream_id")
	if streamID == "" {
		response.Error(w, fmt.Errorf("stream_id is required"), http.StatusBadRequest)
		return
	}

	provider := requestProvider(r)
	if err := freshrss.StartSync(h.BackgroundContext, h.DB, provider, streamID); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, freshrss.ErrSyncRunning) {
			status = http.StatusConflict
		}
		response.Error(w, err, status)
		return
	}

	// Return success response immediately
	response.JSON(w, map[string]interface{}{
		"status":  "sync_started",
		"message": "Feed synchronization started",
	})
}

// HandleSync performs bidirectional synchronization with FreshRSS server
// @Summary      Sync subscriptions and article state
// @Description  Pull and push changes with the reader service selected by the URL.
// @Tags         freshrss,miniflux
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "Sync started status (status, message)"
// @Failure      400  {object}  map[string]string  "Reader disabled or incomplete settings"
// @Failure      409  {object}  map[string]string  "Sync already running"
// @Router       /freshrss/sync [post]
// @Router       /miniflux/sync [post]
func HandleSync(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	log.Printf("[HandleSync] Sync request received")
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	provider := requestProvider(r)
	if err := freshrss.StartSync(h.BackgroundContext, h.DB, provider, ""); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, freshrss.ErrSyncRunning) {
			status = http.StatusConflict
		}
		response.Error(w, err, status)
		return
	}

	// Return success response immediately
	response.JSON(w, map[string]interface{}{
		"status":  "sync_started",
		"message": "FreshRSS synchronization started",
	})
}

// HandleSyncStatus returns the current sync status
// @Summary      Get reader sync status
// @Description  Get the synchronization status of the reader service selected by the URL.
// @Tags         freshrss,miniflux
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "Sync status (pending_changes, failed_items, last_sync_time, last_error, is_syncing)"
// @Router       /freshrss/status [get]
// @Router       /miniflux/status [get]
func HandleSyncStatus(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	provider := requestProvider(r)
	// Get pending count
	pendingCount, err := h.DB.GetPendingSyncCount(provider)
	if err != nil {
		log.Printf("Error getting pending sync count: %v", err)
		pendingCount = 0
	}

	// Get failed items
	failedItems, err := h.DB.GetFailedSyncItems(10, provider)
	if err != nil {
		log.Printf("Error getting failed sync items: %v", err)
		failedItems = nil
	}

	// Get last sync time from settings
	lastSyncStr, _ := h.DB.GetSetting(provider + "_last_sync_time")
	lastError, _ := h.DB.GetSetting(provider + "_last_sync_error")
	var lastSyncTime *time.Time
	if lastSyncStr != "" {
		if ts, err := time.Parse(time.RFC3339, lastSyncStr); err == nil {
			lastSyncTime = &ts
		}
	}

	response.JSON(w, map[string]interface{}{
		"pending_changes": pendingCount,
		"failed_items":    len(failedItems),
		"last_sync_time":  lastSyncTime,
		"last_error":      lastError,
		"is_syncing":      freshrss.IsSyncRunning(h.DB, provider),
	})
}

// HandleSubscription pushes a local feed or unsubscribes while retaining a local copy.
// @Summary Change a reader subscription
// @Tags freshrss,miniflux
// @Accept json
// @Produce json
// @Router /freshrss/subscription [post]
// @Router /miniflux/subscription [post]
func HandleSubscription(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}
	var input struct {
		FeedID    int64  `json:"feed_id"`
		Action    string `json:"action"`
		Confirmed bool   `json:"confirmed"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input); err != nil || input.FeedID <= 0 || !input.Confirmed || (input.Action != "subscribe" && input.Action != "unsubscribe") {
		response.Error(w, fmt.Errorf("invalid or unconfirmed subscription change"), http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	err := freshrss.ChangeSubscription(ctx, h.DB, requestProvider(r), input.FeedID, input.Action == "unsubscribe")
	if err != nil {
		status := http.StatusBadGateway
		switch {
		case errors.Is(err, freshrss.ErrSyncRunning), errors.Is(err, database.ErrSubscriptionConflict):
			status = http.StatusConflict
		case errors.Is(err, freshrss.ErrUnsupportedSubscription):
			status = http.StatusBadRequest
		}
		response.Error(w, fmt.Errorf("reader subscription could not be confirmed"), status)
		return
	}
	response.JSON(w, map[string]string{"status": "success"})
}
