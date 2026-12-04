package article

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"MrRSS/internal/handlers/core"
	"MrRSS/internal/handlers/response"
	"MrRSS/internal/localtext"
)

// HandleLocalArticleSearch searches stored articles.
// @Summary      Search local articles
// @Description  Return locally ranked matches first, then additional literal matches in newest-first order. Each article ID appears once.
// @Tags         articles
// @Produce      json
// @Param        q    query     string                        true  "Search query"
// @Success      200  {array}   database.LocalSearchResult
// @Failure      400  {object}  response.APIResponse
// @Router       /articles/search [get]
func HandleLocalArticleSearch(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}
	input := strings.TrimSpace(r.URL.Query().Get("q"))
	if input == "" || len(input) > 1200 {
		response.Error(w, fmt.Errorf("invalid search query"), http.StatusBadRequest)
		return
	}
	query := localtext.ParseQuery(input, time.Now())
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	results, err := h.DB.SearchLocalArticles(ctx, query)
	if err != nil {
		localSearchError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	response.JSON(w, results)
}

func HandleRelatedArticles(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(w, fmt.Errorf("invalid article ID"), http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	results, err := h.DB.RelatedLocalArticles(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		response.Error(w, fmt.Errorf("article not found"), http.StatusNotFound)
		return
	}
	if err != nil {
		localSearchError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	response.JSON(w, results)
}

func localSearchError(w http.ResponseWriter, err error) {
	if errors.Is(err, context.Canceled) {
		return
	}
	if errors.Is(err, context.DeadlineExceeded) {
		response.Error(w, fmt.Errorf("article search timed out"), http.StatusGatewayTimeout)
		return
	}
	log.Printf("Local article search: %v", err)
	response.Error(w, fmt.Errorf("could not search articles"), http.StatusInternalServerError)
}
