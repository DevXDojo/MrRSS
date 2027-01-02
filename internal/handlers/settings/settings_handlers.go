package settings

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"MrRSS/internal/database"
	"MrRSS/internal/handlers/core"
	"MrRSS/internal/handlers/response"
	"MrRSS/internal/utils/fileutil"
)

// safeGetEncryptedSetting safely retrieves an encrypted setting, returning empty string on error.
// This prevents JSON encoding errors when encrypted data is corrupted or cannot be decrypted.
func safeGetEncryptedSetting(h *core.Handler, key string) string {
	value, err := h.DB.GetEncryptedSetting(key)
	if err != nil {
		log.Printf("Warning: Failed to decrypt setting %s: %v. Returning empty string.", key, err)
		return ""
	}
	return sanitizeValue(value)
}

// safeGetSetting safely retrieves a setting, returning empty string on error.
func safeGetSetting(h *core.Handler, key string) string {
	value, err := h.DB.GetSetting(key)
	if err != nil {
		log.Printf("Warning: Failed to retrieve setting %s: %v. Returning empty string.", key, err)
		return ""
	}
	return sanitizeValue(value)
}

// sanitizeValue removes control characters that could break JSON encoding.
func sanitizeValue(value string) string {
	// Remove control characters that could break JSON
	return strings.Map(func(r rune) rune {
		if r < 32 && r != '\t' && r != '\n' && r != '\r' {
			return -1 // Remove control characters except tab, newline, carriage return
		}
		return r
	}, value)
}

func clientSettings(h *core.Handler) map[string]string {
	settings := GetAllSettings(h)
	settings["data_directory"], _ = fileutil.GetDataDir()
	if fileutil.IsServerMode() {
		settings["obsidian_vault_path"] = fileutil.ServerObsidianVault()
	}
	return settings
}

// HandleSettings handles GET and POST requests for application settings.
// Uses the definition-driven approach from settings_base.go for cleaner code.
func HandleSettings(h *core.Handler, w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// Get all settings using the definition-driven approach
		response.JSON(w, clientSettings(h))

	case http.MethodPost:
		// Parse request body as a generic map
		var req map[string]string
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, err, http.StatusBadRequest)
			return
		}

		// Bootstrap storage is changed only by the explicit migration endpoint.
		delete(req, "data_directory")
		if fileutil.IsServerMode() {
			delete(req, "obsidian_vault_path")
		}
		// Only the CSS upload and removal handlers own the stylesheet marker.
		delete(req, "custom_css_file")
		// The usage tracker owns this counter. A stale settings snapshot must not overwrite it.
		delete(req, "ai_usage_tokens")
		// A stale settings autosave must not rewind the scheduler.
		delete(req, "last_global_refresh")
		// Ignore retired settings sent by older clients.
		delete(req, "ai_search_enabled")
		delete(req, "ai_search_profile_id")
		if rawLimit, exists := req["ai_usage_limit"]; exists {
			value := strings.TrimSpace(rawLimit)
			if value == "" {
				value = "0"
			}
			limit, err := strconv.ParseInt(value, 10, 64)
			if err != nil || limit < 0 {
				response.Error(w, fmt.Errorf("invalid AI token limit"), http.StatusBadRequest)
				return
			}
			req["ai_usage_limit"] = strconv.FormatInt(limit, 10)
		}

		target, changingTarget := req["reader_subscription_target"]
		if changingTarget && target != "local" && !database.ValidReaderProvider(target) {
			response.Error(w, fmt.Errorf("invalid subscription target"), http.StatusBadRequest)
			return
		}
		if !changingTarget {
			target, _ = h.DB.GetSetting("reader_subscription_target")
		}
		if database.ValidReaderProvider(target) && req[target+"_enabled"] == "false" {
			target, changingTarget = "local", true
			req["reader_subscription_target"] = target
		}
		wasEnabled := map[string]bool{}
		for _, provider := range []string{"freshrss", "miniflux"} {
			delete(req, provider+"_last_sync_time")
			delete(req, provider+"_last_sync_attempt")
			delete(req, provider+"_last_sync_error")
			current, _ := h.DB.GetSetting(provider + "_enabled")
			wasEnabled[provider] = current == "true"
		}

		if rawStartupOnBoot, ok := req["startup_on_boot"]; ok {
			startupOnBoot, err := strconv.ParseBool(strings.TrimSpace(rawStartupOnBoot))
			if err != nil {
				response.Error(w, fmt.Errorf("invalid startup_on_boot value: %w", err), http.StatusBadRequest)
				return
			}
			req["startup_on_boot"] = strconv.FormatBool(startupOnBoot)

			currentValue, _ := h.DB.GetSetting("startup_on_boot")
			if h.SetStartupOnBoot != nil && currentValue != req["startup_on_boot"] {
				if err := h.SetStartupOnBoot(startupOnBoot); err != nil {
					log.Printf("Failed to update system startup integration: %v", err)
					response.Error(w, fmt.Errorf("update system startup integration: %w", err), http.StatusInternalServerError)
					return
				}
			}
		}

		// Save settings using the definition-driven approach
		if err := SaveSettings(h, req); err != nil {
			log.Printf("Failed to save settings: %v", err)
			response.Error(w, err, http.StatusInternalServerError)
			return
		}
		if changingTarget {
			if err := h.DB.CancelReaderUploads(r.Context(), target); err != nil {
				response.Error(w, fmt.Errorf("could not update reader queue"), http.StatusInternalServerError)
				return
			}
		}
		// Providers retain clients and credentials. Rebuild them after relevant
		// settings change so fixing a proxy or key takes effect without a restart.
		if translator, ok := h.Translator.(interface{ InvalidateCache() }); ok {
			for key := range req {
				if isTranslationSetting(key) {
					translator.InvalidateCache()
					break
				}
			}
		}

		for _, provider := range []string{"freshrss", "miniflux"} {
			if shouldCleanupFreshRSSData(wasEnabled[provider], req[provider+"_enabled"]) {
				if err := h.DB.CleanupReaderData(provider); err != nil {
					response.Error(w, err, http.StatusInternalServerError)
					return
				}
			}
		}

		// Re-fetch all settings after save to return updated values
		response.JSON(w, clientSettings(h))

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func isTranslationSetting(key string) bool {
	for _, prefix := range []string{"translation_", "google_translate_", "deepl_", "baidu_", "microsoft_", "tencent_", "custom_translation_", "ai_", "proxy_"} {
		if strings.HasPrefix(key, prefix) {
			return true
		}
	}
	return false
}

func shouldCleanupFreshRSSData(wasEnabled bool, newValue string) bool {
	return wasEnabled && strings.EqualFold(strings.TrimSpace(newValue), "false")
}
