<script setup lang="ts">
import { computed, nextTick, ref, watch, onMounted, onUnmounted } from 'vue';
import ActivityBar from './ActivityBar.vue';
import FeedList from './FeedList.vue';

interface Props {
  isOpen: boolean;
  overlay?: boolean;
  singlePane?: boolean;
  reading?: boolean;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  toggle: [];
}>();

const isFeedListPinned = ref(localStorage.getItem('FeedListPinned') !== 'false');
const pinned = computed(() => !props.overlay && isFeedListPinned.value);
const sidebarRoot = ref<HTMLElement | null>(null);
let drawerOpener: HTMLElement | null = null;
watch(
  () => props.isOpen,
  async (open) => {
    if (!open) {
      await nextTick();
      if (props.overlay && drawerOpener?.isConnected) drawerOpener.focus({ preventScroll: true });
      drawerOpener = null;
      return;
    }
    if (pinned.value) return;
    drawerOpener = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    await nextTick();
    sidebarRoot.value
      ?.querySelector<HTMLElement>('.feed-drawer-wrapper')
      ?.focus({ preventScroll: true });
  }
);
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
  if (props.overlay || pinned.value || !props.isOpen) return;
  if (
    event?.target instanceof Element &&
    (sidebarRoot.value?.contains(event.target) ||
      event.target.closest('.context-menu, .setting-info-text, [data-modal-open="true"]'))
  )
    return;
  handleFeedListCollapse();
}

function handleDrawerEscape(event: KeyboardEvent) {
  if (event.defaultPrevented || event.isComposing || event.repeat) return;
  if (pinned.value) return;
  event.preventDefault();
  event.stopPropagation();
  handleFeedListCollapse();
  if (!props.overlay && drawerOpener?.isConnected) drawerOpener.focus({ preventScroll: true });
}
onMounted(() => {
  window.addEventListener('toggle-feed-list', toggleFeedList);
  document.addEventListener('pointerdown', collapseFloatingFeedList, true);
  document.addEventListener('focusin', collapseFloatingFeedList);
  window.addEventListener('blur', collapseFloatingFeedList);
});
onUnmounted(() => {
  window.removeEventListener('toggle-feed-list', toggleFeedList);
  document.removeEventListener('pointerdown', collapseFloatingFeedList, true);
  document.removeEventListener('focusin', collapseFloatingFeedList);
  window.removeEventListener('blur', collapseFloatingFeedList);
});
</script>

<template>
  <div
    ref="sidebarRoot"
    class="compact-sidebar-wrapper"
    :class="{ mobile: singlePane, overlay, 'drawer-open': overlay && isOpen }"
  >
    <div class="sidebar-toggle-container" :inert="reading || (overlay && isOpen)">
      <ActivityBar
        :is-feed-list-expanded="isOpen"
        :bottom="singlePane"
        @select-filter="!pinned && handleFeedListCollapse()"
        @add-feed="emitShowAddFeed"
        @settings="emitShowSettings"
        @toggle-feed-drawer="emit('toggle')"
      />
    </div>

    <!-- Feed Drawer -->
    <Transition name="drawer-position">
      <div
        v-if="isOpen"
        class="feed-drawer-wrapper"
        :class="{ pinned }"
        :data-modal-open="overlay || undefined"
        tabindex="-1"
        @keydown.esc="handleDrawerEscape"
      >
        <FeedList
          :is-expanded="isOpen"
          :is-pinned="pinned"
          :can-pin="!overlay"
          :single-pane="singlePane"
          @expand="handleFeedListExpand"
          @collapse="handleFeedListCollapse"
          @add-feed="emitShowAddFeed"
          @settings="emitShowSettings"
          @pin="handlePinFeedList"
          @unpin="handleUnpinFeedList"
        />
      </div>
    </Transition>

    <!-- Overlay for mobile -->
    <Transition name="overlay-fade">
      <div
        v-if="isOpen && overlay"
        class="overlay-scrim fixed inset-0 z-10"
        @click="handleFeedListCollapse"
      ></div>
    </Transition>
  </div>
</template>

<style scoped>
.compact-sidebar-wrapper {
  --rail-width: 56px;
  position: relative;
  z-index: 20;
  display: flex;
  flex: none;
}

@media (max-width: 1400px) {
  .compact-sidebar-wrapper {
    --rail-width: 48px;
  }
}

.sidebar-toggle-container {
  position: relative;
  z-index: 1;
  width: var(--rail-width);
  flex: none;
}

.mobile .sidebar-toggle-container {
  width: 100%;
}

.drawer-open {
  z-index: 45;
}

.feed-drawer-wrapper {
  position: relative;
  z-index: 20;
  height: 100%;
  flex: none;
}

.feed-drawer-wrapper:not(.pinned) {
  position: absolute;
  left: var(--rail-width);
  inset-block: 0;
}

.overlay .feed-drawer-wrapper {
  position: fixed;
  left: 0;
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
@media (prefers-reduced-motion: reduce) {
  .drawer-position-enter-active,
  .drawer-position-leave-active,
  .overlay-fade-enter-active,
  .overlay-fade-leave-active {
    transition: none;
  }
}
</style>
