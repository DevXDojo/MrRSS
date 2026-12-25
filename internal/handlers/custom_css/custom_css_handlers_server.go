//go:build server

package custom_css

import (
	"log"
	"net/http"

	"MrRSS/internal/handlers/core"
	"MrRSS/internal/handlers/response"
)

// HandleUploadCSSDialog is not available in server mode - returns 501 Not Implemented
// @Summary      Upload CSS dialog (not available)
// @Description  File dialog not available in server mode. Use /api/custom-css/upload endpoint instead
// @Tags         custom-css
// @Accept       json
// @Produce      json
// @Success      501  {object}  map[string]string  "Not implemented error"
// @Router       /custom-css/upload-dialog [post]
func HandleUploadCSSDialog(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	log.Printf("File dialog not available in server mode")
	w.WriteHeader(http.StatusNotImplemented)
	response.JSON(w, map[string]interface{}{
		"error": "File dialog not available in server mode. Use /api/custom-css/upload endpoint with file upload instead.",
	})
}
