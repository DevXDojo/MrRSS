package core

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"strconv"
	"time"

	"MrRSS/internal/cache"
	"MrRSS/internal/freshrss"
	"MrRSS/internal/models"
	"MrRSS/internal/utils/fileutil"
)

// StartBackgroundScheduler starts the background scheduler for auto-updates and cleanup.
func (h *Handler) StartBackgroundScheduler(ctx context.Context) {
	go h.startAutoMarkReadScheduler(ctx)
	go freshrss.RunSyncScheduler(ctx, h.DB)

	// Trigger initial cleanup on startup
	go func() {
		log.Println("Triggering initial cleanup on startup")
		h.Fetcher.GetCleanupManager().RequestCleanup()
	}()

	// Run initial cleanup only if auto_cleanup is enabled
	// This is now handled by the cleanup manager
	go func() {
		autoCleanup, _ := h.DB.GetSetting("auto_cleanup_enabled")
		if autoCleanup == "true" {
			log.Println("Auto cleanup enabled, will run after tasks complete")
		}

		// Run initial media cache cleanup if enabled
		mediaCacheEnabled, _ := h.DB.GetSetting("media_cache_enabled")
		if mediaCacheEnabled == "true" {
			log.Println("Running initial media cache cleanup...")
			h.cleanupMediaCache()
		}
	}()

	h.startScheduler(ctx)
}

func (h *Handler) startAutoMarkReadScheduler(ctx context.Context) {
	run := func() {
		enabled, _ := h.DB.GetSetting("auto_mark_read_enabled")
		if enabled != "true" {
			return
		}
		daysText, _ := h.DB.GetSetting("auto_mark_read_days")
		days, err := strconv.Atoi(daysText)
		if err != nil || days < 1 {
			return
		}
		count, err := h.DB.MarkOldUnreadArticlesRead(time.Now().AddDate(0, 0, -days))
		if err != nil {
			log.Printf("Automatic mark-as-read failed: %v", err)
			return
		}
		if count > 0 {
			log.Printf("Automatically marked %d old unread articles as read", count)
		}
	}

	run()
	ticker := time.NewTicker(6 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			run()
		}
	}
}

// A single owner scans and queues work synchronously. The task manager runs
// the actual fetches. A slow scan cannot schedule another copy of itself.
func (h *Handler) startScheduler(ctx context.Context) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	var schedules feedSchedules
	lastCleanup := time.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if !h.Fetcher.GetTaskManager().IsRunning() {
				due, global, err := h.dueFeeds(ctx, time.Now(), &schedules)
				if err != nil && ctx.Err() == nil {
					log.Printf("Cannot schedule feed refresh: %v", err)
				} else if len(due) > 0 && ctx.Err() == nil && !h.Fetcher.GetTaskManager().IsRunning() {
					h.Fetcher.QueueScheduledFeeds(ctx, due, global)
					if global || time.Since(lastCleanup) >= 30*time.Minute {
						if enabled, _ := h.DB.GetSettingContext(ctx, "media_cache_enabled"); enabled == "true" {
							h.cleanupMediaCache()
						}
						lastCleanup = time.Now()
					}
				}
			}
			timer.Reset(time.Minute)
		}
	}
}

// Reuse each deadline until the feed is refreshed or its settings change.
// A manual refresh changes LastUpdated and invalidates the cached result.
type feedSchedule struct {
	updated time.Time
	next    time.Time
	setting int
}
type feedSchedules map[int64]feedSchedule

func (h *Handler) dueFeeds(ctx context.Context, now time.Time, schedules *feedSchedules) ([]models.Feed, bool, error) {
	mode, err := h.DB.GetSettingContext(ctx, "refresh_mode")
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, false, err
	}
	if mode == "never" {
		*schedules = nil
		return nil, false, nil
	}
	fixedDue := false
	if mode != "intelligent" {
		interval, err := h.DB.GetSettingContext(ctx, "update_interval")
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, false, err
		}
		last, err := h.DB.GetSettingContext(ctx, "last_global_refresh")
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, false, err
		}
		fixedDue = fixedRefreshDue(now, last, interval)
	}
	feeds, err := h.DB.ScheduledFeeds(ctx)
	if err != nil {
		return nil, false, err
	}
	next := make(feedSchedules, len(feeds))
	var due []models.Feed
	global := false
	for _, f := range feeds {
		if err := ctx.Err(); err != nil {
			return nil, false, err
		}
		if f.RefreshInterval == 0 && mode != "intelligent" {
			if fixedDue {
				global = true
				due = append(due, f)
			}
			continue
		}
		entry, ok := (*schedules)[f.ID]
		if !ok || !entry.updated.Equal(f.LastUpdated) || entry.setting != f.RefreshInterval {
			const maxMinutes = (1<<63 - 1) / int64(time.Minute)
			if int64(f.RefreshInterval) > maxMinutes {
				continue
			}
			interval := time.Duration(f.RefreshInterval) * time.Minute
			if f.RefreshInterval <= 0 {
				interval = h.Fetcher.GetIntelligentRefreshCalculator().CalculateIntervalContext(ctx, f)
			}
			entry = feedSchedule{updated: f.LastUpdated, setting: f.RefreshInterval, next: f.LastUpdated.Add(interval)}
			// Spread an overdue startup backlog without spawning sleeping
			// goroutines. Normal refreshes are due at their exact interval.
			if !ok && now.Sub(entry.next) > time.Minute {
				delay := min(h.Fetcher.GetStaggeredDelay(f.ID, len(feeds)), interval)
				entry.next = now.Add(delay)
			}
		}
		if !now.Before(entry.next) {
			due = append(due, f)
		}
		next[f.ID] = entry
	}
	*schedules = next
	return due, global, ctx.Err()
}

func fixedRefreshDue(now time.Time, last, interval string) bool {
	minutes, err := strconv.Atoi(interval)
	if err != nil || minutes < 1 {
		minutes = 30
	}
	updated, err := time.Parse(time.RFC3339, last)
	return err != nil || updated.After(now) || int64(now.Sub(updated)/time.Minute) >= int64(minutes)
}

// cleanupMediaCache performs media cache cleanup based on settings
func (h *Handler) cleanupMediaCache() {
	cacheDir, err := fileutil.GetMediaCacheDir()
	if err != nil {
		log.Printf("Failed to get media cache directory: %v", err)
		return
	}

	mediaCache, err := cache.NewMediaCache(cacheDir)
	if err != nil {
		log.Printf("Failed to initialize media cache: %v", err)
		return
	}

	// Get settings
	maxAgeDaysStr, _ := h.DB.GetSetting("media_cache_max_age_days")
	maxSizeMBStr, _ := h.DB.GetSetting("media_cache_max_size_mb")

	maxAgeDays, err := strconv.Atoi(maxAgeDaysStr)
	if err != nil || maxAgeDays <= 0 {
		maxAgeDays = 7 // Default
	}

	maxSizeMB, err := strconv.Atoi(maxSizeMBStr)
	if err != nil || maxSizeMB <= 0 {
		maxSizeMB = 100 // Default
	}

	// Cleanup by age
	ageCount, err := mediaCache.CleanupOldFiles(maxAgeDays)
	if err != nil {
		log.Printf("Failed to cleanup old media files: %v", err)
	} else if ageCount > 0 {
		log.Printf("Media cache cleanup: removed %d old files", ageCount)
	}

	// Cleanup by size
	sizeCount, err := mediaCache.CleanupBySize(maxSizeMB)
	if err != nil {
		log.Printf("Failed to cleanup media files by size: %v", err)
	} else if sizeCount > 0 {
		log.Printf("Media cache cleanup: removed %d files to stay under size limit", sizeCount)
	}
}
