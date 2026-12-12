package feed

import (
	"MrRSS/internal/database"
	"MrRSS/internal/handlers/core"
	"MrRSS/internal/handlers/response"
	"encoding/json"
	"net/http"
	"strconv"
)

// HandleContentOptions reads or saves per-feed full-text extraction settings.
// @Summary Save feed content extraction settings
// @Description Save content and removal CSS selectors and an encrypted, exact-origin Cookie. Omit cookie to keep it or send an empty string to remove it. Responses return has_cookie and never include the saved credential.
// @Tags feeds
// @Accept json
// @Produce json
// @Param id query int64 true "Feed ID"
// @Param options body database.FeedContentOptions true "Extraction settings"
// @Success 200 {object} database.FeedContentOptions
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /feeds/content-options [post]
func HandleContentOptions(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(w, nil, http.StatusBadRequest)
		return
	}
	if _, err := h.DB.GetFeedByID(id); err != nil {
		response.Error(w, err, http.StatusNotFound)
		return
	}
	if r.Method == http.MethodPost {
		var options database.FeedContentOptions
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32768)).Decode(&options); err != nil {
			response.Error(w, err, http.StatusBadRequest)
			return
		}
		if err := options.Validate(); err != nil {
			response.Error(w, err, http.StatusBadRequest)
			return
		}
		if err := h.DB.SetFeedContentOptions(r.Context(), id, options); err != nil {
			response.Error(w, err, http.StatusInternalServerError)
			return
		}
	}
	writeContentOptions(h, w, r, id)
}

// @Summary Get feed content extraction settings
// @Description Read content and removal CSS selectors and the has_cookie flag. The saved Cookie is never returned.
// @Tags feeds
// @Produce json
// @Param id query int64 true "Feed ID"
// @Success 200 {object} database.FeedContentOptions
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /feeds/content-options [get]
func writeContentOptions(h *core.Handler, w http.ResponseWriter, r *http.Request, id int64) {
	options, err := h.DB.GetFeedContentOptions(r.Context(), id)
	if err != nil {
		response.Error(w, err, http.StatusInternalServerError)
		return
	}
	options.Cookie = nil // Never return saved credentials to the UI.
	response.JSON(w, options)
}
