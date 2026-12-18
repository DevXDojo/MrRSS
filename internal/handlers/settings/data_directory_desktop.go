//go:build !server

package settings

import (
	"context"
	"net/http"
	"time"

	"MrRSS/internal/handlers/core"
	"MrRSS/internal/handlers/response"
	"MrRSS/internal/utils/fileutil"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// The destination must come from a native picker, never from the request.
func HandleBackupDatabase(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	app, ok := h.App.(*application.App)
	if !ok || app == nil || fileutil.IsServerMode() {
		w.WriteHeader(http.StatusNotImplemented)
		return
	}
	dir, err := app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title: "MrRSS Backup", CanChooseDirectories: true, CanChooseFiles: false,
	}).PromptForSingleSelection()
	if err != nil {
		http.Error(w, "folder selection failed", http.StatusInternalServerError)
		return
	}
	if dir == "" {
		response.JSON(w, map[string]string{"name": ""})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Minute)
	defer cancel()
	name, err := h.DB.BackupToDirectory(ctx, dir)
	if err != nil {
		http.Error(w, "database backup failed", http.StatusInternalServerError)
		return
	}
	response.JSON(w, map[string]string{"name": name})
}

func HandleSelectDataDirectory(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if !fileutil.DesktopStorageManaged() {
		http.Error(w, "directory controlled by launch configuration", http.StatusConflict)
		return
	}
	app, ok := h.App.(*application.App)
	if !ok {
		w.WriteHeader(http.StatusNotImplemented)
		return
	}
	path, err := app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{Title: "MrRSS", CanChooseDirectories: true, CanChooseFiles: false}).PromptForSingleSelection()
	if err != nil {
		response.Error(w, err, http.StatusInternalServerError)
		return
	}
	response.JSON(w, map[string]string{"path": path})
}
