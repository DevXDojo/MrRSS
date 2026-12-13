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
import { ref, onMounted, type Component } from 'vue';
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

const navItems: NavItem[] = [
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
];

// Check if image gallery feature is enabled
const imageGalleryEnabled = ref(false);

async function loadImageGallerySetting() {
  try {
    const res = await fetch('/api/settings');
    if (res.ok) {
      const data = await res.json();
      imageGalleryEnabled.value = data.image_gallery_enabled === 'true';
    }
  } catch (e) {
    console.error('Failed to load settings:', e);
  }
}

onMounted(async () => {
  await loadImageGallerySetting();

  // Listen for settings changes
  window.addEventListener('image-gallery-setting-changed', (e: Event) => {
    const customEvent = e as CustomEvent;
    imageGalleryEnabled.value = customEvent.detail.enabled;
  });
});

function handleNavClick(item: NavItem) {
  // Clear any active saved filters when clicking main filter buttons
  clearAllFilters();
  store.setFilter(item.filterType);
  emit('select-filter', item.filterType);

  // Don't auto-expand feed panel when clicking nav items
  // Only expand when clicking the Feed button
}
</script>

<template>
  <div
    class="smart-activity-bar flex flex-col items-center py-3 border-r border-border h-full select-none shrink-0 relative z-30"
  >
    <!-- Navigation Items -->
    <div
      class="flex-1 flex flex-col items-center gap-1 w-full overflow-y-auto overflow-x-hidden nav-items-container"
    >
      <TransitionGroup name="nav-item">
        <button
          v-for="item in navItems"
          v-show="item.id !== 'imageGallery' || imageGalleryEnabled"
          :key="item.id"
          class="activity-button"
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
    <div class="flex flex-col items-center gap-1 mt-auto w-full">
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
  </div>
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
  width: 56px;
  min-width: 56px;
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

/* Smaller screens (laptops, tablets) */
@media (max-width: 1400px) {
  .smart-activity-bar {
    width: 48px;
    min-width: 48px;
  }

  .activity-button {
    width: 40px;
    height: 40px;
  }
}

/* Mobile devices */
@media (max-width: 767px) {
  .smart-activity-bar {
    width: 44px;
    min-width: 44px;
  }

  .activity-button {
    width: 36px;
    height: 36px;
  }
}
</style>
