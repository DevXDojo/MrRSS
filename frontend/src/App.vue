<script setup lang="ts">
import { getAutoRefreshInterval, useAppStore } from './stores/app';
import { useI18n } from 'vue-i18n';
import Sidebar from './components/sidebar/Sidebar.vue';
import ArticleList from './components/article/ArticleList.vue';
import ArticleDetail from './components/article/ArticleDetail.vue';
import ImageGalleryView from './components/article/imageGallery/index.vue';
import AddFeedModal from './components/modals/feed/AddFeedModal.vue';
import EditFeedModal from './components/modals/feed/EditFeedModal.vue';
import SettingsModal from './components/modals/SettingsModal.vue';
import DiscoverFeedsModal from './components/modals/discovery/DiscoverFeedsModal.vue';
import UpdateAvailableDialog from './components/modals/update/UpdateAvailableDialog.vue';
import ContextMenu from './components/common/ContextMenu.vue';
import ConfirmDialog from './components/modals/common/ConfirmDialog.vue';
import InputDialog from './components/modals/common/InputDialog.vue';
import MultiSelectDialog from './components/modals/common/MultiSelectDialog.vue';
import Toast from './components/common/Toast.vue';
import PartnerAdvertisement from './components/common/PartnerAdvertisement.vue';
import { useAdvertisementsStore } from './stores/advertisements';
import { onMounted, onUnmounted, ref, computed, watch, watchEffect, nextTick, provide } from 'vue';
import { Call, System } from '@wailsio/runtime';
import { useNotifications } from './composables/ui/useNotifications';
import { notificationZIndex } from './composables/ui/useModalClose';
import { useMobileBackButton } from './composables/ui/useMobileBackButton';
import { mobileControls, useReaderLayout } from './composables/ui/useReaderLayout';
import { useKeyboardShortcuts } from './composables/ui/useKeyboardShortcuts';
import { useContextMenu } from './composables/ui/useContextMenu';
import { useResizablePanels } from './composables/ui/useResizablePanels';
import { useArticleTableSplit } from './composables/ui/useArticleTableSplit';
import { useWindowState } from './composables/core/useWindowState';
import { useTickerNavigation } from './composables/core/useTickerNavigation';
import {
  useTickerPreferences,
  tickerPreferencesKey,
} from './components/ticker/useTickerPreferences';
import { useAppUpdates } from './composables/core/useAppUpdates';
import { useSettings } from './composables/core/useSettings';
import { useCustomCSS } from './composables/ui/useCustomCSS';
import { normalizeThemeColor } from './config/themeColors';
import { resolveFontFamily } from './utils/fontDetector';
import type { Feed } from './types/models';
import type { TabName } from './types/settings';

const store = useAppStore();
const advertisements = useAdvertisementsStore();
const { t } = useI18n();
const { settings } = useSettings();
if (System.IsDesktop()) {
  const tickerPreferences = useTickerPreferences(settings);
  provide(tickerPreferencesKey, tickerPreferences);
  watch(tickerPreferences.status, (status) => {
    if (status === 'error') window.showToast?.(t('setting.ticker.saveFailed'), 'error');
  });
}
useCustomCSS(() => settings.value.custom_css_file);

watch(
  () => settings.value.theme_color,
  (color) => {
    document.documentElement.dataset.themeColor = normalizeThemeColor(color);
  },
  { immediate: true }
);

const uiFontSize = computed(() => {
  const value = Number(settings.value.ui_font_size);
  return Number.isFinite(value) ? Math.min(20, Math.max(12, value)) : 16;
});

watchEffect(() => {
  const rootStyle = document.documentElement.style;
  rootStyle.setProperty('--ui-font-family', resolveFontFamily(settings.value.ui_font_family));
  rootStyle.setProperty('--ui-font-size', `${uiFontSize.value}px`);
  rootStyle.setProperty('--ui-font-scale', String(uiFontSize.value / 16));
});

onUnmounted(() => {
  advertisements.stop();
  store.startAutoRefresh(0);
  store.stopProgressPolling();
  store.stopFreshRSSStatusPolling();
  delete document.documentElement.dataset.themeColor;
  const rootStyle = document.documentElement.style;
  rootStyle.removeProperty('--ui-font-family');
  rootStyle.removeProperty('--ui-font-size');
  rootStyle.removeProperty('--ui-font-scale');
});

const showAddFeed = ref(false);
const showEditFeed = ref(false);
const feedToEdit = ref<Feed | null>(null);
const showSettings = ref(false);
const settingsInitialTab = ref<TabName>();
const settingsModalRef = ref<InstanceType<typeof SettingsModal> | null>(null);
useTickerNavigation(store, async () => {
  settingsInitialTab.value = 'general';
  showSettings.value = true;
  await nextTick();
  await settingsModalRef.value?.focusTickerSettings();
});
const showDiscoverBlogs = ref(false);
const feedToDiscover = ref<Feed | null>(null);
const { layout, singlePane, overlay, sidebarOpen, drawerOpen, toggleSidebar } = useReaderLayout();
const detail = ref<InstanceType<typeof ArticleDetail> | null>(null);
const list = ref<InstanceType<typeof ArticleList> | null>(null);
const reading = computed(() => singlePane.value && !!detail.value?.article);
useMobileBackButton(
  () => Number(reading.value) + Number(drawerOpen.value) + Number(singlePane.value && !!list.value?.searching),
  () => {
    if (drawerOpen.value) drawerOpen.value = false;
    else if (reading.value) detail.value?.close();
    else list.value?.exitSearch();
  },
  () => overlay.value
);

// Check if we're in image gallery mode
const isImageGalleryMode = computed(() => store.currentFilter === 'imageGallery');

// Check if we're in card mode
const isCardMode = ref(false);
const isTableMode = ref(false);
const readerPanes = ref<HTMLElement | null>(null);
const tableSplit = useArticleTableSplit(readerPanes);
watch([isTableMode, isImageGalleryMode, singlePane], () => tableSplit.stop());

// Use composables
const {
  confirmDialog,
  inputDialog,
  multiSelectDialog,
  toasts,
  removeToast,
  installGlobalHandlers,
} = useNotifications();

const { contextMenu, openContextMenu, handleContextMenuAction } = useContextMenu();

const { sidebarWidth, articleListWidth, startResizeArticleList, stopResizeArticleList, setCompactMode } =
  useResizablePanels();
watch([layout, isImageGalleryMode], () => stopResizeArticleList());

// Use app updates composable
const {
  updateInfo,
  checkForUpdates,
  downloadAndInstallUpdate,
  downloadingUpdate,
  installingUpdate,
  downloadProgress,
  downloadProgressKnown,
  downloadBytesWritten,
  downloadTotalBytes,
  downloadErrorCode,
} = useAppUpdates();

// Update dialog state
const showUpdateDialog = ref(false);

// Initialize window state management
const windowState = useWindowState();
windowState.init();

// Initialize keyboard shortcuts
const { shortcuts, shortcutsEnabled } = useKeyboardShortcuts({
  onOpenSettings: () => {
    settingsInitialTab.value = undefined;
    showSettings.value = true;
  },
  onAddFeed: () => {
    showAddFeed.value = true;
  },
  onMarkAllRead: async () => {
    // Reuse the article-list action so the shortcut has the same scope,
    // confirmation dialog, and filtered-article handling as the toolbar button.
    window.dispatchEvent(new CustomEvent('mark-all-as-read'));
  },
  onToggleTicker: System.IsDesktop()
    ? () => {
        void Call.ByName('MrRSS/internal/desktopapi.DesktopCapabilities.ToggleTickerVisibility').catch(
          () => window.showToast(t('setting.ticker.openFailed'), 'error')
        );
      }
    : undefined,
});

onMounted(async () => {
  // Install global notification handlers
  installGlobalHandlers();
  advertisements.start();

  // Initialize theme system immediately (lightweight)
  store.initTheme();
  store.pollProgress();
  void store.startFreshRSSStatusPolling();

  // Load remaining settings (theme and other settings are already loaded in main.ts)
  let updateInterval = 10;
  let refreshMode = 'fixed';
  let lastGlobalRefresh = '';
  let updateCheckEnabled = true;

  try {
    const res = await fetch('/api/settings');
    const data = await res.json();

    // Set initial article list width based on layout mode setting
    const layoutMode = data.layout_mode || 'normal';
    const isCompactModeLayout = layoutMode === 'compact';
    isCardMode.value = layoutMode === 'card';
    isTableMode.value = layoutMode === 'table';
    // Restore the user's width for this layout.
    setCompactMode(isCompactModeLayout);

    // Notify all components that settings have been loaded
    window.dispatchEvent(new CustomEvent('settings-loaded'));

    // Apply saved theme preference (already applied in main.ts, but ensure it's set)
    if (data.theme) {
      store.setTheme(data.theme);
    }

    // Apply other settings
    refreshMode = data.refresh_mode || 'fixed';
    if (data.update_interval) {
      updateInterval = parseInt(data.update_interval);
    }
    store.startAutoRefresh(getAutoRefreshInterval(refreshMode, updateInterval));

    if (data.last_global_refresh) {
      lastGlobalRefresh = data.last_global_refresh;
    }

    updateCheckEnabled = data.update_check_enabled !== 'false';

    shortcutsEnabled.value = data.shortcuts_enabled !== 'false';

    // Load saved shortcuts
    if (data.shortcuts) {
      try {
        const parsed = JSON.parse(data.shortcuts);
        shortcuts.value = { ...shortcuts.value, ...parsed };
      } catch (e) {
        console.error('Error parsing shortcuts:', e);
      }
    }
  } catch (e) {
    console.error('Error loading initial settings:', e);
  }

  if (updateCheckEnabled && !mobileControls.value) {
    // Check for updates on startup (silent mode - don't show toast if up to date)
    setTimeout(async () => {
      if (mobileControls.value) return;
      try {
        await checkForUpdates(true);

        // If update is available, show dialog for user to manually confirm
        if (updateInfo.value && updateInfo.value.has_update) {
          showUpdateDialog.value = true;
        }
      } catch (e) {
        console.error('Error checking for updates:', e);
      }
    }, 3000); // Check 3 seconds after startup
  }

  // Defer heavy operations to allow UI to render first
  setTimeout(() => {
    // Load feeds and articles in background
    store.fetchFeeds();
    store.fetchArticles();

    // Check if backend is already refreshing (e.g., from auto-refresh on startup)
    // and start polling progress if so
    setTimeout(async () => {
      try {
        const progressRes = await fetch('/api/progress');
        const progressData = await progressRes.json();

        if (progressData.is_running) {
          // Backend is already refreshing, start polling
          store.refreshProgress = {
            ...store.refreshProgress,
            isRunning: true,
            pool_task_count: progressData.pool_task_count,
            article_click_count: progressData.article_click_count,
            queue_task_count: progressData.queue_task_count,
          };
          store.pollProgress();
          return; // Don't trigger another refresh
        }
      } catch (e) {
        console.error('Error checking initial refresh progress:', e);
      }

      // Only trigger feed refresh if enough time has passed since last update
      // and backend is not already refreshing

      // Re-fetch the latest last_global_refresh from backend to ensure we have
      // the most recent value (in case a previous update just completed)
      let latestLastGlobalRefresh = lastGlobalRefresh;
      try {
        const settingsRes = await fetch('/api/settings');
        const settingsData = await settingsRes.json();
        if (settingsData.last_global_refresh) {
          latestLastGlobalRefresh = settingsData.last_global_refresh;
        }
      } catch (e) {
        console.error('Error fetching latest last_global_refresh:', e);
      }

      const shouldRefresh =
        refreshMode === 'fixed' && shouldTriggerRefresh(latestLastGlobalRefresh, updateInterval);
      if (shouldRefresh) {
        store.refreshFeeds();
      }
    }, 500);
  }, 100);
});

// Listen for events from Sidebar (moved outside onMounted to ensure proper capture)
window.addEventListener('show-add-feed', () => {
  showAddFeed.value = true;
});
window.addEventListener('show-edit-feed', (e) => {
  const customEvent = e as CustomEvent<any>;
  feedToEdit.value = customEvent.detail;
  showEditFeed.value = true;
});
window.addEventListener('show-settings', (e) => {
  const requestedTab = (e as CustomEvent<{ tab?: TabName }>).detail?.tab;
  settingsInitialTab.value = requestedTab;
  showSettings.value = true;
});
window.addEventListener('show-discover-blogs', (e) => {
  const customEvent = e as CustomEvent<any>;
  feedToDiscover.value = customEvent.detail;
  showDiscoverBlogs.value = true;
});

// Listen for compact mode changes to update article list width
window.addEventListener('layout-mode-changed', (e) => {
  const customEvent = e as CustomEvent<{ mode: string }>;
  const mode = customEvent.detail.mode;
  const isCompactModeLayout = mode === 'compact';
  isCardMode.value = mode === 'card';
  isTableMode.value = mode === 'table';
  setCompactMode(isCompactModeLayout);
});

// Global Context Menu Event Listener
window.addEventListener('open-context-menu', (e) => {
  openContextMenu(e as CustomEvent<any>);
});

// Check if we should trigger refresh based on last update time and interval
function shouldTriggerRefresh(lastUpdate: string, intervalMinutes: number): boolean {
  if (!lastUpdate) {
    return true; // Never updated, should refresh
  }

  try {
    const lastUpdateTime = new Date(lastUpdate).getTime();
    const now = Date.now();
    const intervalMs = intervalMinutes * 60 * 1000;

    // Refresh if more than interval time has passed since last update
    return now - lastUpdateTime >= intervalMs;
  } catch {
    return true; // Invalid date, should refresh
  }
}

async function onFeedAdded(feedId?: number): Promise<void> {
  await store.fetchFeeds();
  if (feedId) {
    drawerOpen.value = false;
    await store.setFilter('all');
    store.setFeed(feedId);
  }
  // Start polling for progress as the backend is now fetching articles for the new feed
  if (!feedId) {
    store.pollProgress();
  }
}

function onFeedUpdated(): void {
  store.fetchFeeds();
  // Refresh articles to immediately apply hide_from_timeline changes
  store.fetchArticles();
}
</script>

<template>
  <div
    class="app-container flex h-dvh w-full bg-bg-primary text-text-primary overflow-hidden"
    :data-layout="layout"
    :class="{ 'flex-col-reverse': singlePane }"
    :style="{
      '--sidebar-width': sidebarWidth + 'px',
      '--article-list-width': articleListWidth + 'px',
    }"
  >
    <Sidebar
      v-show="!singlePane || !list?.selecting"
      :is-open="sidebarOpen"
      :overlay="overlay"
      :single-pane="singlePane"
      :reading="reading"
      @toggle="toggleSidebar"
    />

    <!-- Show ImageGalleryView when in image gallery mode -->
    <template v-if="isImageGalleryMode">
      <ImageGalleryView :inert="drawerOpen" :is-sidebar-open="sidebarOpen" @toggle-sidebar="toggleSidebar" />
    </template>

    <!-- Show ArticleList and ArticleDetail when not in image gallery mode -->
    <div
      v-else
      ref="readerPanes"
      class="reader-panes"
      :inert="drawerOpen"
      :class="{ 'table-mode': isTableMode }"
      :style="{ '--table-list-height': tableSplit.split.value + '%' }"
    >
      <ArticleList
        ref="list"
        :single-pane="singlePane"
        :reading="reading"
        :is-sidebar-open="sidebarOpen"
        @toggle-sidebar="toggleSidebar"
      />

      <!-- Hide resizer and ArticleDetail when in card mode -->
      <template v-if="!isCardMode">
        <div
          v-if="isTableMode && !singlePane"
          class="table-resizer focus-visible:outline-2 focus-visible:outline-accent"
          role="separator"
          tabindex="0"
          aria-orientation="horizontal"
          :aria-label="t('article.table.resize')"
          :aria-valuenow="tableSplit.split.value"
          :aria-valuemin="25"
          :aria-valuemax="75"
          @pointerdown="tableSplit.start"
          @keydown="tableSplit.keydown"
        ></div>
        <div v-else-if="!singlePane" class="resizer" @pointerdown="startResizeArticleList"></div>

        <ArticleDetail ref="detail" />
      </template>
    </div>
    <div
      v-if="tableSplit.resizing.value"
      class="fixed inset-0 z-50 cursor-row-resize"
      aria-hidden="true"
    ></div>

    <PartnerAdvertisement
      v-if="!showSettings && !advertisements.popupDismissed && advertisements.visibleAds.length"
      :ad="advertisements.visibleAds[0]"
      popup
      class="fixed bottom-4 right-4 z-40 w-80 max-w-[calc(100vw-2rem)] max-h-[calc(100vh-2rem)] overflow-y-auto"
    />
    <AddFeedModal v-if="showAddFeed" @close="showAddFeed = false" @added="onFeedAdded" />
    <EditFeedModal
      v-if="showEditFeed && feedToEdit"
      :feed="feedToEdit"
      @close="showEditFeed = false"
      @updated="onFeedUpdated"
    />
    <SettingsModal
      v-if="showSettings"
      ref="settingsModalRef"
      :single-pane="singlePane"
      :initial-tab="settingsInitialTab"
      @close="showSettings = false"
    />
    <DiscoverFeedsModal
      v-if="showDiscoverBlogs && feedToDiscover"
      :feed="feedToDiscover"
      :show="showDiscoverBlogs"
      @close="showDiscoverBlogs = false"
    />

    <UpdateAvailableDialog
      v-if="showUpdateDialog && updateInfo"
      :update-info="updateInfo"
      :downloading-update="downloadingUpdate"
      :installing-update="installingUpdate"
      :download-progress="downloadProgress"
      :download-progress-known="downloadProgressKnown"
      :download-bytes-written="downloadBytesWritten"
      :download-total-bytes="downloadTotalBytes"
      :download-error-code="downloadErrorCode"
      @close="showUpdateDialog = false"
      @update="downloadAndInstallUpdate"
    />

    <ContextMenu
      v-if="contextMenu.show"
      :x="contextMenu.x"
      :y="contextMenu.y"
      :items="contextMenu.items"
      :subject="contextMenu.subject"
      :label="t('common.contextMenu.label')"
      :cancel-label="t('common.cancel')"
      @close="contextMenu.show = false"
      @action="handleContextMenuAction"
    />

    <!-- Global Notification System -->
    <ConfirmDialog
      v-if="confirmDialog"
      :title="confirmDialog.title"
      :message="confirmDialog.message"
      :confirm-text="confirmDialog.confirmText"
      :cancel-text="confirmDialog.cancelText"
      :is-danger="confirmDialog.isDanger"
      @confirm="confirmDialog.onConfirm"
      @cancel="confirmDialog.onCancel"
      @close="confirmDialog = null"
    />

    <InputDialog
      v-if="inputDialog"
      :title="inputDialog.title"
      :message="inputDialog.message"
      :placeholder="inputDialog.placeholder"
      :default-value="inputDialog.defaultValue"
      :confirm-text="inputDialog.confirmText"
      :cancel-text="inputDialog.cancelText"
      :suggestions="inputDialog.suggestions"
      @confirm="inputDialog.onConfirm"
      @cancel="inputDialog.onCancel"
      @close="inputDialog = null"
    />

    <MultiSelectDialog
      v-if="multiSelectDialog"
      :title="multiSelectDialog.title"
      :message="multiSelectDialog.message"
      :options="multiSelectDialog.options"
      :searchable="multiSelectDialog.searchable"
      :confirm-text="multiSelectDialog.confirmText"
      :cancel-text="multiSelectDialog.cancelText"
      @confirm="multiSelectDialog.onConfirm"
      @cancel="multiSelectDialog.onCancel"
      @close="multiSelectDialog = null"
    />

    <div class="toast-container" :style="{ zIndex: notificationZIndex }">
      <Toast
        v-for="toast in toasts"
        :key="toast.id"
        :message="toast.message"
        :type="toast.type"
        :duration="toast.duration"
        @close="removeToast(toast.id)"
      />
    </div>
  </div>
</template>

<style>
.toast-container {
  position: fixed;
  top: 10px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 60;
  display: flex;
  flex-direction: column;
  width: max-content;
  max-width: min(28rem, calc(100vw - 2rem));
  gap: 8px;
  pointer-events: none;
}

.app-container.macos-padding .toast-container {
  top: 42px;
}

.toast-container > * {
  pointer-events: auto;
}
@media (min-width: 640px) {
  .toast-container {
    top: 20px;
    gap: 10px;
  }
  .app-container.macos-padding .toast-container {
    top: 52px; /* Account for MacOS top padding on larger screens */
  }
}
.resizer,
.table-resizer {
  position: relative;
}

.resizer::after,
.table-resizer::after {
  content: '';
  position: absolute;
  inset: 0;
  margin: auto;
  width: 3px;
  height: min(2rem, 30%);
  border-radius: 3px;
  background-color: var(--border-color);
  pointer-events: none;
}

.table-resizer::after {
  width: min(2rem, 30%);
  height: 3px;
  background-color: var(--text-tertiary);
}

:is(.resizer, .table-resizer):is(:hover, :active, :focus-visible)::after {
  background-color: var(--accent-color);
}

.resizer {
  touch-action: none;
  width: 4px;
  cursor: col-resize;
  background-color: transparent;
  flex-shrink: 0;
  transition: background-color 0.2s;
  z-index: 10;
  margin-left: -2px;
  margin-right: -2px;
}
.reader-panes {
  display: flex;
  flex: 1;
  min-width: 0;
  min-height: 0;
}
@media (pointer: coarse) {
  .resizer {
    width: 16px;
    margin-inline: -8px;
  }
}
@media (min-width: 768px) {
  .reader-panes.table-mode {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
  }
  .reader-panes.table-mode > main {
    height: auto;
    min-height: 0;
    flex: 1 1 0;
  }
  .table-resizer {
    height: 4px;
    flex-shrink: 0;
    cursor: row-resize;
    background: linear-gradient(var(--border-color), var(--border-color)) center / 100% 1px
      no-repeat;
    touch-action: none;
  }
  .table-resizer:hover,
  .table-resizer:focus-visible {
    background-color: var(--accent-color);
  }
}
.resizer:hover,
.resizer:active {
  background-color: var(--accent-color);
}
/* Global styles if needed */
</style>
