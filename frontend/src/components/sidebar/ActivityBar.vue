<script setup lang="ts">
import { withShortcut } from '@/composables/ui/shortcutBindings';
import {
  PhListDashes,
  PhSquaresFour,
  PhTray,
  PhStar,
  PhClockCountdown,
  PhImages,
  PhPlus,
  PhGear,
  PhSidebar,
} from '@phosphor-icons/vue';
import { computed, type Component } from 'vue';
import { useAppStore } from '@/stores/app';
import { useI18n } from 'vue-i18n';
import { useArticleFilter } from '@/composables/article/useArticleFilter';
import { useSettings } from '@/composables/core/useSettings';

const store = useAppStore();
const { t } = useI18n();
const { clearAllFilters } = useArticleFilter();
const { settings } = useSettings();

interface Props {
  isFeedListExpanded: boolean;
  bottom?: boolean;
}

defineProps<Props>();

const emit = defineEmits<{
  'select-filter': [filterType: string];
  'add-feed': [];
  settings: [];
  'toggle-feed-drawer': [];
}>();

interface NavItem {
  id: string;
  icon: Component;
  activeIcon?: Component;
  label: string;
  shortcut?: (keyof import('@/composables/ui/shortcutBindings').KeyboardShortcuts)[];
  filterType: 'all' | 'unread' | 'favorites' | 'readLater' | 'imageGallery';
}

const navItems = computed<NavItem[]>(() => [
  {
    id: 'all',
    shortcut: ['goToAllArticles'],
    icon: PhListDashes,
    activeIcon: PhSquaresFour,
    label: t('sidebar.activity.allArticles'),
    filterType: 'all',
  },
  {
    id: 'unread',
    shortcut: ['goToUnread', 'toggleUnreadFilter'],
    icon: PhTray,
    label: t('sidebar.feedList.unread'),
    filterType: 'unread',
  },
  {
    id: 'favorites',
    shortcut: ['goToFavorites', 'toggleFavoritesFilter'],
    icon: PhStar,
    label: t('sidebar.activity.favorites'),
    filterType: 'favorites',
  },
  {
    id: 'readLater',
    shortcut: ['goToReadLater', 'toggleReadLaterFilter'],
    icon: PhClockCountdown,
    label: t('sidebar.activity.readLater'),
    filterType: 'readLater',
  },
  {
    id: 'imageGallery',
    icon: PhImages,
    label: t('sidebar.activity.imageGallery'),
    filterType: 'imageGallery',
  },
]);

function handleNavClick(item: NavItem) {
  // Clear any active saved filters when clicking main filter buttons
  clearAllFilters();
  store.setFilter(item.filterType);
  emit('select-filter', item.filterType);
}
</script>

<template>
  <nav
    :class="{ bottom }"
    class="smart-activity-bar flex flex-col items-center py-3 border-r border-border h-full select-none shrink-0 relative z-30"
  >
    <!-- Navigation Items -->
    <div
      class="flex-1 flex flex-col items-center gap-1 w-full overflow-y-auto overflow-x-hidden nav-items-container"
    >
      <TransitionGroup name="nav-item">
        <button
          v-for="item in navItems"
          v-show="item.id !== 'imageGallery' || settings.image_gallery_enabled"
          :key="item.id"
          class="activity-button"
          :aria-label="item.label"
          :aria-current="store.currentFilter === item.filterType ? 'page' : undefined"
          :title="item.shortcut ? withShortcut(item.label, item.shortcut) : item.label"
          @click="handleNavClick(item)"
        >
          <!-- Icon -->
          <component
            :is="
              store.currentFilter === item.filterType && item.activeIcon
                ? item.activeIcon
                : item.icon
            "
            :size="24"
            :weight="store.currentFilter === item.filterType ? 'fill' : 'regular'"
          />

          <span v-if="bottom" class="tab-label">{{ t(`sidebar.activity.tabs.${item.id}`) }}</span>

          <!-- Unread Badge (only for 'all' button) -->
          <span
            v-if="settings.show_unread_counts && item.id === 'all' && store.unreadCounts?.total > 0"
            class="activity-count"
          >
            {{ store.unreadCounts?.total > 99 ? '99+' : store.unreadCounts?.total }}
          </span>
        </button>
      </TransitionGroup>
    </div>

    <!-- Bottom Actions -->
    <div v-if="!bottom" class="flex flex-col items-center gap-1 mt-auto w-full">
      <button
        class="activity-button activity-add"
        :title="withShortcut(t('sidebar.activity.addFeed'), 'addFeed')"
        @click="emit('add-feed')"
      >
        <PhPlus :size="24" weight="bold" />
      </button>

      <!-- Feed List Button -->
      <button
        class="activity-button"
        :title="
          withShortcut(
            isFeedListExpanded
              ? t('sidebar.activity.collapseFeedList')
              : t('sidebar.activity.expandFeedList'),
            'toggleFeedList'
          )
        "
        :aria-expanded="isFeedListExpanded"
        @click="emit('toggle-feed-drawer')"
      >
        <PhSidebar :size="24" :weight="isFeedListExpanded ? 'fill' : 'regular'" />
      </button>

      <button
        class="activity-button"
        :title="withShortcut(t('setting.tab.settings'), 'openSettings')"
        @click="emit('settings')"
      >
        <PhGear :size="24" />
      </button>
    </div>
  </nav>
</template>

<style scoped>
.smart-activity-bar {
  background: linear-gradient(
    180deg,
    color-mix(in srgb, var(--accent-color) 7%, var(--bg-tertiary)),
    var(--bg-tertiary) 18rem,
    var(--bg-tertiary) 78%,
    color-mix(in srgb, var(--accent-companion) 5%, var(--bg-tertiary))
  );
  width: 100%;
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  z-index: 15;
  /* Prevent layout shift during animations */
  backface-visibility: hidden;
  -webkit-font-smoothing: antialiased;
}

/* Navigation items smooth transitions */
.nav-items-container {
  /* Smooth height transition when items are added/removed */
  transition: height 0.25s cubic-bezier(0.4, 0, 0.2, 1);
  /* Keep scrolling without reserving a native gutter in WKWebView. */
  scrollbar-width: none;
  -ms-overflow-style: none;
}

.nav-items-container::-webkit-scrollbar {
  display: none;
}

/* Nav item enter/leave transitions */
.nav-item-enter-active,
.nav-item-leave-active {
  transition: all 0.25s cubic-bezier(0.4, 0, 0.2, 1);
  will-change: opacity, transform;
}

.nav-item-enter-from {
  opacity: 0;
  transform: scale(0.9) translateY(-10px);
}

.nav-item-leave-to {
  opacity: 0;
  transform: scale(0.9) translateY(10px);
}

.nav-item-move {
  transition: transform 0.25s cubic-bezier(0.4, 0, 0.2, 1);
  will-change: transform;
}

.activity-button {
  position: relative;
  flex: none;
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
  color: var(--text-secondary);
  cursor: pointer;
  transition: color var(--ui-transition-fast);
}

.activity-add {
  color: var(--ui-ink);
}

@media (hover: hover) and (prefers-reduced-motion: no-preference) {
  .activity-button > svg {
    transition: transform var(--ui-transition-fast);
  }

  .activity-button:hover > svg {
    transform: translateY(-1px);
  }
}

.activity-button:hover,
.activity-button[aria-current] {
  color: var(--accent-color);
}

.activity-button:focus-visible {
  outline-offset: -2px;
}

/* Reserve the same slot even when the last unread article is opened. */
.nav-items-container .activity-button:first-child {
  height: 44px;
}

.activity-count {
  position: absolute;
  /* Anchor the badge to the icon, independent of the rail width. */
  inset-inline-end: max(0px, 50% - 19px);
  top: calc(50% + 5px);
  min-width: 14px;
  padding-inline: 2.5px;
  text-align: center;
  border-radius: 999px;
  background-color: var(--accent-fill);
  box-shadow:
    0 0 0 1px var(--bg-primary),
    0 1px 3px rgb(0 0 0 / 16%);
  color: white;
  font-size: 10px;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
  line-height: 14px;
  pointer-events: none;
}

@media (prefers-reduced-motion: reduce) {
  .activity-button,
  .nav-items-container,
  .nav-item-enter-active,
  .nav-item-leave-active,
  .nav-item-move {
    transition: none;
  }
}

.smart-activity-bar.bottom {
  position: relative;
  height: auto;
  padding: 6px 4px calc(5px + env(safe-area-inset-bottom));
  border: none;
  border-top: 1px solid var(--ui-line);
  background: var(--bg-primary);
}

.bottom .nav-items-container {
  flex-direction: row;
  gap: 0;
}

.bottom .activity-button,
.bottom .activity-button:first-child {
  flex: 1 1 0;
  min-width: 0;
  height: auto;
  min-height: 52px;
  align-content: center;
  gap: 2px;
  border-radius: var(--ui-radius-control);
}

.bottom .activity-button[aria-current] {
  background: transparent;
  color: var(--ui-accent-text);
}

.bottom .activity-button[aria-current] .tab-label { font-weight: 650; }

.tab-label {
  font-size: clamp(11px, 0.75rem, 13px);
  font-weight: 500;
  line-height: 1.3;
}

.bottom .activity-count {
  inset-inline-end: calc(50% - 24px);
  top: 0;
}
</style>
