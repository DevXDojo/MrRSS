package discovery

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"MrRSS/internal/discovery"
	"MrRSS/internal/handlers/core"
	"MrRSS/internal/handlers/response"
	"MrRSS/internal/models"
)

// HandleDiscoverAllFeeds discovers feeds from all subscriptions that haven't been discovered yet.
// @Summary      Discover feeds from all subscriptions
// @Description  Discover new blogs by analyzing friend links from all feeds that haven't been discovered yet
// @Tags         discovery
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}  "Discovery results (discovered_from, feeds_found, feeds)"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /feeds/discover-all [post]
func HandleDiscoverAllFeeds(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	// Get all feeds
	feeds, err := h.DB.GetFeeds()
	if err != nil {
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	subscribedURLs := subscribedFeedKeys(h)
	feedsToDiscover := pendingDiscoveryFeeds(feeds, r.URL.Query().Get("rescan") == "true")

	if len(feedsToDiscover) == 0 {
		response.JSON(w, map[string]interface{}{
			"message":         "All feeds have already been discovered",
			"discovered_from": 0,
			"feeds_found":     0,
		})
		return
	}

	// Discover feeds with timeout
	ctx, cancel := context.WithTimeout(r.Context(), core.BatchDiscoveryTimeout)
	defer cancel()

	matches := make(batchMatches)

	log.Printf("Starting batch discovery for %d feeds", len(feedsToDiscover))

	for _, feed := range feedsToDiscover {
		if ctx.Err() != nil {
			break
		}

		log.Printf("Discovering from feed: %s (%s)", feed.Title, feed.URL)
		discovered, err := discoverSubscription(ctx, h, feed, nil)
		if err != nil {
			log.Printf("Error discovering from feed %s: %v", feed.Title, err)
			continue
		}

		matches.add(feed.Title, discovered, subscribedURLs)

		// Mark the feed as discovered
		if err := h.DB.MarkFeedDiscovered(feed.ID); err != nil {
			log.Printf("Error marking feed as discovered: %v", err)
		}
	}

	allDiscovered := make(map[string][]discovery.DiscoveredBlog)
	for _, blog := range matches.sorted() {
		source := matches[discovery.FeedURLKey(blog.RSSFeed)].source
		allDiscovered[source] = append(allDiscovered[source], blog)
	}

	response.JSON(w, map[string]interface{}{
		"discovered_from": len(feedsToDiscover),
		"feeds_found":     len(matches),
		"feeds":           allDiscovered,
	})
}

func pendingDiscoveryFeeds(feeds []models.Feed, rescan bool) []models.Feed {
	if rescan {
		return feeds
	}
	var pending []models.Feed
	for _, feed := range feeds {
		if !feed.DiscoveryCompleted {
			pending = append(pending, feed)
		}
	}
	return pending
}

// HandleStartBatchDiscovery starts batch discovery in the background.
// @Summary      Start batch discovery
// @Description  Start an asynchronous blog discovery process for all undiscovered feeds
// @Tags         discovery
// @Accept       json
// @Produce      json
// @Success      202  {object}  map[string]interface{}  "Discovery started (status, total)"
// @Failure      409  {object}  map[string]string  "Batch discovery already in progress"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /feeds/discover-all/start [post]
func HandleStartBatchDiscovery(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}
	feeds, err := h.DB.GetFeeds()
	if err != nil {
		response.Error(w, err, http.StatusInternalServerError)
		return
	}
	subscribedURLs := subscribedFeedKeys(h)
	feedsToDiscover := pendingDiscoveryFeeds(feeds, r.URL.Query().Get("rescan") == "true")

	h.DiscoveryMu.Lock()
	if h.BatchDiscoveryState != nil && h.BatchDiscoveryState.IsRunning {
		h.DiscoveryMu.Unlock()
		response.Error(w, fmt.Errorf("batch discovery already in progress"), http.StatusConflict)
		return
	}
	ctx, state := newDiscoveryRun(h, core.BatchDiscoveryTimeout)
	h.BatchDiscoveryState = state
	state.Progress.Total = len(feedsToDiscover)
	if len(feedsToDiscover) == 0 {
		state.IsRunning = false
		state.IsComplete = true
		state.Progress.Message = "All feeds have already been discovered"
		h.DiscoveryMu.Unlock()
		state.Cancel()
		response.JSON(w, map[string]interface{}{
			"status": "complete", "message": "All feeds have already been discovered",
		})
		return
	}
	h.DiscoveryMu.Unlock()

	go func() {
		defer state.Cancel()
		matches := make(batchMatches)
		for i, feed := range feedsToDiscover {
			if ctx.Err() != nil {
				break
			}
			progress := func(progress discovery.Progress) {
				h.DiscoveryMu.Lock()
				defer h.DiscoveryMu.Unlock()
				if h.BatchDiscoveryState == state {
					progress.FeedName = feed.Title
					progress.Current = i + 1
					progress.Total = len(feedsToDiscover)
					progress.FoundCount = len(matches)
					state.Progress = progress
				}
			}
			progress(discovery.Progress{
				Stage:   "processing_feed",
				Message: fmt.Sprintf("Processing feed %d of %d", i+1, len(feedsToDiscover)),
			})

			discovered, err := discoverSubscription(ctx, h, feed, progress)
			if err != nil {
				log.Printf("Error discovering from feed %s: %v", feed.Title, err)
				continue
			}
			matches.add(feed.Title, discovered, subscribedURLs)
			if err := h.DB.MarkFeedDiscovered(feed.ID); err != nil {
				log.Printf("Error marking feed as discovered: %v", err)
			}
		}

		ordered := matches.sorted()
		h.DiscoveryMu.Lock()
		defer h.DiscoveryMu.Unlock()
		if h.BatchDiscoveryState != state {
			return
		}
		state.IsRunning = false
		state.IsComplete = true
		state.Progress.Stage = "complete"
		state.Progress.Message = fmt.Sprintf("Found %d feeds", len(ordered))
		state.Progress.FoundCount = len(ordered)
		state.Feeds = ordered
		if ctx.Err() != nil && len(ordered) == 0 {
			state.Error = "Discovery timeout"
		}
	}()

	w.WriteHeader(http.StatusAccepted)
	response.JSON(w, map[string]interface{}{"status": "started", "total": len(feedsToDiscover)})
}

// HandleGetBatchDiscoveryProgress returns the current progress of batch discovery.
// @Summary      Get batch discovery progress
// @Description  Get the current progress and status of the batch discovery operation
// @Tags         discovery
// @Accept       json
// @Produce      json
// @Success      200  {object}  core.DiscoveryState  "Discovery state (is_running, is_complete, progress, feeds, error)"
// @Router       /feeds/discover-all/progress [get]
func HandleGetBatchDiscoveryProgress(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	h.DiscoveryMu.RLock()
	state := core.DiscoveryState{}
	if h.BatchDiscoveryState != nil {
		state = *h.BatchDiscoveryState
	}
	h.DiscoveryMu.RUnlock()
	response.JSON(w, &state)
}

// HandleClearBatchDiscovery clears the batch discovery state.
// @Summary      Clear batch discovery state
// @Description  Clear the current batch discovery state and results
// @Tags         discovery
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]string  "Clear status (status)"
// @Router       /feeds/discover-all/clear [post]
func HandleClearBatchDiscovery(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	h.DiscoveryMu.Lock()
	state := h.BatchDiscoveryState
	h.BatchDiscoveryState = nil
	h.DiscoveryMu.Unlock()
	if state != nil && state.Cancel != nil {
		state.Cancel()
	}

	w.WriteHeader(http.StatusOK)
	response.JSON(w, map[string]string{"status": "cleared"})
}
