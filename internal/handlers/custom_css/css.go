package custom_css

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"MrRSS/internal/handlers/core"
	"MrRSS/internal/handlers/response"
	"MrRSS/internal/utils/fileutil"
)

const customCSSFileName = "custom_article.css"

// HandleUploadCSS handles CSS file upload and saves it to the data directory
// @Summary      Upload custom CSS file
// @Description  Upload a custom CSS file to style article content (max 1MB, .css files only)
// @Tags         custom-css
// @Accept       multipart/form-data
// @Produce      json
// @Param        file  formData  file  true  "CSS file to upload"
// @Success      200  {object}  map[string]string  "Upload success (status, message)"
// @Failure      400  {object}  map[string]string  "Bad request (invalid file or size)"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /custom-css/upload [post]
func HandleUploadCSS(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	if err := r.ParseMultipartForm(2 << 20); err != nil {
		log.Printf("Error parsing multipart form: %v", err)
		response.Error(w, err, http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		log.Printf("Error getting form file: %v", err)
		response.Error(w, err, http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Validate file extension
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".css" {
		response.Error(w, fmt.Errorf("only CSS files are allowed"), http.StatusBadRequest)
		return
	}

	// Validate file size (max 1MB)
	if header.Size > 1<<20 {
		response.Error(w, fmt.Errorf("CSS file is too large (max 1MB)"), http.StatusBadRequest)
		return
	}

	storeCSS(h, w, file)
}

func storeCSS(h *core.Handler, w http.ResponseWriter, file io.Reader) {
	dataDir, err := fileutil.GetDataDir()
	if err == nil {
		err = writeCSS(dataDir, file)
	}
	if err != nil {
		response.Error(w, fmt.Errorf("failed to store CSS"), http.StatusInternalServerError)
		return
	}

	// Update setting in database
	if err := h.DB.SetSetting("custom_css_file", customCSSFileName); err != nil {
		log.Printf("Error saving custom_css_file setting: %v", err)
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	// Return success response
	w.WriteHeader(http.StatusOK)
	response.JSON(w, map[string]string{
		"status":  "success",
		"message": "CSS file uploaded successfully",
	})
}

// HandleGetCSS returns the custom CSS file content
// @Summary      Get custom CSS
// @Description  Get the content of the uploaded custom CSS file
// @Tags         custom-css
// @Accept       json
// @Produce      text/css
// @Success      200  {string}  string  "CSS file content"
// @Failure      404  {object}  map[string]string  "No custom CSS file configured"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /custom-css [get]
func HandleGetCSS(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	// Get custom_css_file setting
	cssFileName, err := h.DB.GetSetting("custom_css_file")
	if err != nil || cssFileName != customCSSFileName {
		response.Error(w, fmt.Errorf("no custom CSS file configured"), http.StatusNotFound)
		return
	}

	// Get data directory
	dataDir, err := fileutil.GetDataDir()
	if err != nil {
		log.Printf("Error getting data directory: %v", err)
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	// Read CSS file
	cssContent, err := readCSS(dataDir)
	if err != nil {
		log.Printf("Error reading CSS file: %v", err)
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	// Set content type and return CSS
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write(cssContent)
}

// HandleDeleteCSS deletes the custom CSS file and clears the setting
// @Summary      Delete custom CSS
// @Description  Delete the custom CSS file and clear the setting
// @Tags         custom-css
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]string  "Delete success (status, message)"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Router       /custom-css/delete [delete]
func HandleDeleteCSS(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete && r.Method != http.MethodPost {
		response.Error(w, nil, http.StatusMethodNotAllowed)
		return
	}

	// Get custom_css_file setting
	cssFileName, err := h.DB.GetSetting("custom_css_file")
	if err != nil || cssFileName != customCSSFileName {
		w.WriteHeader(http.StatusOK)
		response.JSON(w, map[string]string{
			"status":  "success",
			"message": "No custom CSS file to delete",
		})
		return
	}

	// Get data directory
	dataDir, err := fileutil.GetDataDir()
	if err != nil {
		log.Printf("Error getting data directory: %v", err)
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	// Delete CSS file
	cssFilePath := filepath.Join(dataDir, customCSSFileName)
	if err := os.Remove(cssFilePath); err != nil && !os.IsNotExist(err) {
		log.Printf("Error deleting CSS file: %v", err)
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	// Clear setting in database
	if err := h.DB.SetSetting("custom_css_file", ""); err != nil {
		log.Printf("Error clearing custom_css_file setting: %v", err)
		response.Error(w, err, http.StatusInternalServerError)
		return
	}

	log.Printf("Custom CSS file deleted: %s", cssFileName)

	// Return success response
	w.WriteHeader(http.StatusOK)
	response.JSON(w, map[string]string{
		"status":  "success",
		"message": "CSS file deleted successfully",
	})
}

// Replace the directory entry instead of truncating an existing link.
func writeCSS(dir string, source io.Reader) error {
	tmp, err := os.CreateTemp(dir, ".custom-*.css")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	n, err := io.Copy(tmp, io.LimitReader(source, (1<<20)+1))
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if n > 1<<20 {
		return fmt.Errorf("stylesheet too large")
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, customCSSFileName))
}

func readCSS(dir string) ([]byte, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	info, err := root.Lstat(customCSSFileName)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return nil, fmt.Errorf("invalid stylesheet")
	}
	return root.ReadFile(customCSSFileName)
}
