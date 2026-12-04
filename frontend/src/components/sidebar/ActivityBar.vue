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
} from '@phosphor-icons/vue';
import { ref, computed, onMounted } from 'vue';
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
  'hover-feed-drawer': [filterType: string];
  'leave-feed-drawer-button': [];
}>();

interface NavItem {
  id: string;
  icon: any;
  label: string;
  activeIcon?: any;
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

const NAV_ORDER_STORAGE_KEY = 'activityBarNavOrder';
const defaultNavOrder = navItems.map((item) => item.id);
const navItemMap = new Map(navItems.map((item) => [item.id, item]));

function loadNavOrder(): string[] {
  try {
    const raw = localStorage.getItem(NAV_ORDER_STORAGE_KEY);
    if (!raw) return [...defaultNavOrder];
    const parsed = JSON.parse(raw);
    if (!Array.isArray(parsed)) return [...defaultNavOrder];
    const valid = parsed.filter((id): id is string => typeof id === 'string' && navItemMap.has(id));
    const unique = [...new Set(valid)];
    for (const id of defaultNavOrder) {
      if (!unique.includes(id)) unique.push(id);
    }
    return unique;
  } catch {
    return [...defaultNavOrder];
  }
}

const navOrder = ref<string[]>(loadNavOrder());
const orderedNavItems = computed(() =>
  navOrder.value.map((id) => navItemMap.get(id)).filter((item): item is NavItem => Boolean(item))
);

const draggingId = ref<string | null>(null);
const dragOverId = ref<string | null>(null);
const dragPosition = ref<'before' | 'after'>('before');

function saveNavOrder(order: string[]) {
  try {
    localStorage.setItem(NAV_ORDER_STORAGE_KEY, JSON.stringify(order));
  } catch {
    // Ignore storage errors when unavailable
  }
}

function onNavDragStart(event: DragEvent, id: string) {
  draggingId.value = id;
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = 'move';
    event.dataTransfer.setData('text/plain', id);
  }
}

function onNavDragOver(event: DragEvent, targetId: string) {
  if (!draggingId.value || draggingId.value === targetId) return;
  if (event.dataTransfer) {
    event.dataTransfer.dropEffect = 'move';
  }
  const el = event.currentTarget as HTMLElement | null;
  if (el) {
    const rect = el.getBoundingClientRect();
    dragPosition.value = event.clientY < rect.top + rect.height / 2 ? 'before' : 'after';
  }
  dragOverId.value = targetId;
}

function onNavDrop(targetId: string) {
  const sourceId = draggingId.value;
  if (!sourceId || sourceId === targetId) {
    onNavDragEnd();
    return;
  }
  const next = navOrder.value.filter((id) => id !== sourceId);
  let targetIndex = next.indexOf(targetId);
  if (targetIndex < 0) {
    onNavDragEnd();
    return;
  }
  if (dragPosition.value === 'after') {
    targetIndex += 1;
  }
  next.splice(targetIndex, 0, sourceId);
  navOrder.value = next;
  saveNavOrder(next);
  onNavDragEnd();
}

function onNavDragEnd() {
  draggingId.value = null;
  dragOverId.value = null;
}

function handleNavHover(filterType: string) {
  if (draggingId.value) return;
  emit('hover-feed-drawer', filterType);
}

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
    class="smart-activity-bar flex flex-col items-center py-3 bg-bg-tertiary border-r border-border h-full select-none shrink-0 relative z-30"
  >
    <!-- Navigation Items -->
    <div
      class="flex-1 flex flex-col items-center w-full overflow-y-auto overflow-x-hidden nav-items-container"
    >
      <div
        class="flex flex-col items-center gap-1 w-full"
        @mouseleave="emit('leave-feed-drawer-button')"
      >
        <TransitionGroup name="nav-item">
          <button
            v-for="item in orderedNavItems"
            v-show="item.id !== 'imageGallery' || imageGalleryEnabled"
            :key="item.id"
            draggable="true"
            :class="[
              'relative flex items-center justify-center text-text-secondary flex-shrink-0 transition-all hover:text-accent cursor-grab active:cursor-grabbing',
              store.currentFilter === item.filterType ? 'text-accent' : '',
              draggingId === item.id ? 'opacity-40' : '',
              dragOverId === item.id && dragPosition === 'before' ? 'nav-drop-before' : '',
              dragOverId === item.id && dragPosition === 'after' ? 'nav-drop-after' : '',
            ]"
            style="width: 44px; height: 44px"
            :title="item.shortcut ? withShortcut(item.label, item.shortcut) : item.label"
            @click="handleNavClick(item)"
            @mouseenter="handleNavHover(item.filterType)"
            @dragstart="onNavDragStart($event, item.id)"
            @dragover.prevent="onNavDragOver($event, item.id)"
            @drop.prevent="onNavDrop(item.id)"
            @dragend="onNavDragEnd"
          >
            <!-- Icon -->
            <component
              :is="store.currentFilter === item.filterType ? item.activeIcon || item.icon : item.icon"
              :size="24"
              :weight="store.currentFilter === item.filterType ? 'fill' : 'regular'"
              :class="[
                store.currentFilter === item.filterType ? 'text-accent' : '',
                'transition-colors',
              ]"
            />

            <!-- Unread Badge (only for 'all' button) -->
            <span
              v-if="settings.show_unread_counts && item.id === 'all' && store.unreadCounts?.total > 0"
              class="absolute bottom-0.5 right-0.5 min-w-[14px] h-[14px] px-0.5 text-[9px] font-semibold flex items-center justify-center rounded-full bg-accent text-white ring-1 ring-bg-primary"
            >
              {{ store.unreadCounts?.total > 99 ? '99+' : store.unreadCounts?.total }}
            </span>
          </button>
        </TransitionGroup>
      </div>
    </div>

    <!-- Bottom Actions -->
    <div class="flex flex-col items-center gap-1 mt-auto w-full">
      <button
        class="relative flex items-center justify-center text-text-secondary flex-shrink-0 transition-all hover:text-accent"
        style="width: 44px; height: 44px"
        :title="withShortcut(t('sidebar.activity.addFeed'), 'addFeed')"
        @click="emit('add-feed')"
      >
        <PhPlus :size="24" weight="regular" class="transition-all" />
      </button>

      <button
        class="relative flex items-center justify-center text-text-secondary flex-shrink-0 transition-all hover:text-accent"
        style="width: 44px; height: 44px"
        :title="withShortcut(t('setting.tab.settings'), 'openSettings')"
        @click="emit('settings')"
      >
        <PhGear :size="24" weight="regular" class="transition-all" />
      </button>
    </div>
  </div>
</template>

<style scoped>
.smart-activity-bar {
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

.nav-drop-before::before,
.nav-drop-after::after {
  content: '';
  position: absolute;
  left: 6px;
  right: 6px;
  height: 2px;
  border-radius: 9999px;
  background-color: var(--accent-color);
  pointer-events: none;
}

.nav-drop-before::before {
  top: -2px;
}

.nav-drop-after::after {
  bottom: -2px;
}

/* Ensure smooth transitions for icon scale changes */
.smart-activity-bar button .ph,
.smart-activity-bar button svg {
  display: block;
  shape-rendering: geometricPrecision;
  transition: color 0.2s ease;
}

/* Improve button hover transition */
.smart-activity-bar button {
  transition:
    color 0.2s ease,
    background-color 0.2s ease;
  will-change: color, background-color;
}

/* Smaller screens (laptops, tablets) */
@media (max-width: 1400px) {
  .smart-activity-bar {
    width: 48px;
    min-width: 48px;
  }

  button[style*='width: 44px'] {
    width: 40px !important;
    height: 40px !important;
  }
}

/* Mobile devices */
@media (max-width: 767px) {
  .smart-activity-bar {
    width: 44px;
    min-width: 44px;
  }

  button[style*='width: 44px'] {
    width: 36px !important;
    height: 36px !important;
  }
}
</style>
