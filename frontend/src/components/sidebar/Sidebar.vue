<script setup lang="ts">
import { nextTick, ref, watch, onMounted, onUnmounted } from 'vue';
import ActivityBar from './ActivityBar.vue';
import FeedList from './FeedList.vue';

interface Props {
  isOpen: boolean;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  toggle: [];
}>();

const isFeedListPinned = ref(localStorage.getItem('FeedListPinned') !== 'false');
const sidebarRoot = ref<HTMLElement | null>(null);
const hoveredFilter = ref<string | null>(null);
let drawerOpener: HTMLElement | null = null;
let hoverOpenTimer: ReturnType<typeof setTimeout> | null = null;
let hoverCloseTimer: ReturnType<typeof setTimeout> | null = null;

function clearHoverTimers() {
  if (hoverOpenTimer) {
    clearTimeout(hoverOpenTimer);
    hoverOpenTimer = null;
  }
  if (hoverCloseTimer) {
    clearTimeout(hoverCloseTimer);
    hoverCloseTimer = null;
  }
}

function handleHoverFeedDrawer(filterType: string) {
  if (hoverCloseTimer) {
    clearTimeout(hoverCloseTimer);
    hoverCloseTimer = null;
  }
  hoveredFilter.value = filterType;
  if (props.isOpen) return;
  if (hoverOpenTimer) clearTimeout(hoverOpenTimer);
  hoverOpenTimer = setTimeout(() => {
    hoverOpenTimer = null;
    if (!props.isOpen) {
      handleFeedListExpand();
    }
  }, 80);
}

function handleLeaveFeedDrawerButton() {
  if (hoverOpenTimer) {
    clearTimeout(hoverOpenTimer);
    hoverOpenTimer = null;
    if (!props.isOpen) {
      hoveredFilter.value = null;
    }
  }
}

function handleSidebarMouseEnter() {
  if (hoverCloseTimer) {
    clearTimeout(hoverCloseTimer);
    hoverCloseTimer = null;
  }
}

function handleSidebarMouseLeave() {
  if (hoverOpenTimer) {
    clearTimeout(hoverOpenTimer);
    hoverOpenTimer = null;
  }
  if (isFeedListPinned.value) {
    hoveredFilter.value = null;
    return;
  }
  if (!props.isOpen) {
    hoveredFilter.value = null;
    return;
  }
  if (hoverCloseTimer) clearTimeout(hoverCloseTimer);
  hoverCloseTimer = setTimeout(() => {
    hoverCloseTimer = null;
    hoveredFilter.value = null;
    if (isFeedListPinned.value || !props.isOpen) return;
    if (document.querySelector('.context-menu, [data-modal-open="true"]')) return;
    handleFeedListCollapse();
  }, 250);
}

function handleSelectFilter() {
  hoveredFilter.value = null;
}
watch(() => props.isOpen, async (open) => {
  if (!open || (isFeedListPinned.value && window.innerWidth >= 768)) return;
  drawerOpener = document.activeElement instanceof HTMLElement ? document.activeElement : null;
  await nextTick();
  sidebarRoot.value?.querySelector<HTMLElement>('.feed-drawer-wrapper')?.focus({ preventScroll: true });
});
watch(isFeedListPinned, (pinned) => {
  localStorage.setItem('FeedListPinned', String(pinned));
});

function handleFeedListExpand() {
  if (!props.isOpen) emit('toggle');
}

function handleFeedListCollapse() {
  if (props.isOpen) emit('toggle');
}

function handlePinFeedList() {
  isFeedListPinned.value = true;
  handleFeedListExpand();
}

function handleUnpinFeedList() {
  isFeedListPinned.value = false;
}

const emitShowAddFeed = () => window.dispatchEvent(new CustomEvent('show-add-feed'));
const emitShowSettings = () => window.dispatchEvent(new CustomEvent('show-settings'));
const toggleFeedList = () => emit('toggle');
function collapseFloatingFeedList(event?: Event) {
  if (isFeedListPinned.value || !props.isOpen) return;
  if (
    event?.target instanceof Element &&
    (sidebarRoot.value?.contains(event.target) ||
      event.target.closest('.context-menu, .setting-info-text, [data-modal-open="true"]'))
  ) return;
  handleFeedListCollapse();
}

function handleDrawerEscape(event: KeyboardEvent) {
  if (event.defaultPrevented || event.isComposing || event.repeat) return;
  if (isFeedListPinned.value && window.innerWidth >= 768) return;
  event.preventDefault();
  event.stopPropagation();
  handleFeedListCollapse();
  if (drawerOpener?.isConnected) drawerOpener.focus({ preventScroll: true });
}
onMounted(() => {
  window.addEventListener('toggle-feed-list', toggleFeedList);
  document.addEventListener('pointerdown', collapseFloatingFeedList, true);
  document.addEventListener('focusin', collapseFloatingFeedList);
  window.addEventListener('blur', collapseFloatingFeedList);
});
onUnmounted(() => {
  clearHoverTimers();
  window.removeEventListener('toggle-feed-list', toggleFeedList);
  document.removeEventListener('pointerdown', collapseFloatingFeedList, true);
  document.removeEventListener('focusin', collapseFloatingFeedList);
  window.removeEventListener('blur', collapseFloatingFeedList);
});
</script>

<template>
  <div
    ref="sidebarRoot"
    class="compact-sidebar-wrapper flex h-full relative"
    @mouseenter="handleSidebarMouseEnter"
    @mouseleave="handleSidebarMouseLeave"
  >
    <div class="sidebar-toggle-container">
      <ActivityBar
        :is-feed-list-expanded="isOpen"
        @select-filter="handleSelectFilter"
        @add-feed="emitShowAddFeed"
        @settings="emitShowSettings"
        @toggle-feed-drawer="emit('toggle')"
        @hover-feed-drawer="handleHoverFeedDrawer"
        @leave-feed-drawer-button="handleLeaveFeedDrawerButton"
      />
    </div>

    <!-- Feed Drawer -->
    <Transition name="drawer-position">
      <div
        v-if="isOpen"
        class="feed-drawer-wrapper"
        :class="{ pinned: isFeedListPinned }"
        tabindex="-1"
        @keydown.esc="handleDrawerEscape"
      >
        <FeedList
          :is-expanded="isOpen"
          :is-pinned="isFeedListPinned"
          :preview-filter="hoveredFilter"
          @expand="handleFeedListExpand"
          @collapse="handleFeedListCollapse"
          @pin="handlePinFeedList"
          @unpin="handleUnpinFeedList"
        />
      </div>
    </Transition>

    <!-- Overlay for mobile -->
    <Transition name="overlay-fade">
      <div
        v-if="isOpen"
        class="overlay-scrim fixed inset-0 z-10 md:hidden"
        @click="handleFeedListCollapse"
      ></div>
    </Transition>
  </div>
</template>

<style scoped>
.compact-sidebar-wrapper {
  position: relative;
  z-index: 20;
  display: flex;
  align-items: stretch;
}

/* Fixed-width navigation stays available while the feed drawer is closed. */
.sidebar-toggle-container {
  position: relative;
  width: 56px;
  min-width: 56px;
  height: 100%;
  flex-shrink: 0;
}

/* Smaller screens (laptops, tablets) */
@media (max-width: 1400px) {
  .sidebar-toggle-container {
    width: 48px;
    min-width: 48px;
  }
}

/* Mobile devices */
@media (max-width: 767px) {
  .sidebar-toggle-container {
    width: 44px;
    min-width: 44px;
  }
}

.feed-drawer-wrapper {
  position: relative;
  z-index: 20;
  height: 100%;
  flex-shrink: 0;
}

.feed-drawer-wrapper:not(.pinned) {
  position: absolute;
  left: 56px;
  top: 0;
  bottom: 0;
  z-index: 20;
}

/* Smaller screens (laptops, tablets) */
@media (max-width: 1400px) {
  .feed-drawer-wrapper:not(.pinned) {
    left: 48px;
  }
}

/* Mobile devices */
@media (max-width: 767px) {
  .feed-drawer-wrapper,
  .feed-drawer-wrapper:not(.pinned) {
    position: absolute;
    left: 44px;
    inset-block: 0;
  }
}

/* Drawer position transition */
.drawer-position-enter-active {
  transition:
    transform 0.3s cubic-bezier(0.4, 0, 0.2, 1),
    opacity 0.2s ease;
  will-change: transform, opacity;
}

.drawer-position-leave-active {
  transition:
    transform 0.25s cubic-bezier(0.4, 0, 0.2, 1),
    opacity 0.2s ease;
  will-change: transform, opacity;
}

.drawer-position-enter-from {
  opacity: 0;
  transform: translateX(-16px);
}

.drawer-position-leave-to {
  opacity: 0;
  transform: translateX(-16px);
}

.drawer-position-enter-to,
.drawer-position-leave-from {
  opacity: 1;
  transform: translateX(0);
}

/* Optimize feed drawer rendering */
.feed-drawer-wrapper {
  backface-visibility: hidden;
  -webkit-font-smoothing: antialiased;
  transform: translateZ(0);
}

/* Overlay transition */
.overlay-fade-enter-active,
.overlay-fade-leave-active {
  transition: opacity 0.25s cubic-bezier(0.4, 0, 0.2, 1);
  will-change: opacity;
}

.overlay-fade-enter-from,
.overlay-fade-leave-to {
  opacity: 0;
}

.overlay-fade-enter-to,
.overlay-fade-leave-from {
  opacity: 1;
}
</style>
