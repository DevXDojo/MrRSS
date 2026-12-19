import { computed, onBeforeMount, onMounted, onUnmounted, ref, shallowReactive, watch } from 'vue';

// Global modal stack to track nested modals
const modalStack = shallowReactive<Array<{ zIndex: number; close: () => void }>>([]);

// Notifications must stay above every active modal, including nested dialogs.
export const notificationZIndex = computed(
  () => Math.max(BASE_Z_INDEX, ...modalStack.map((modal) => modal.zIndex)) + Z_INDEX_INCREMENT
);

export const openModalCount = computed(() => modalStack.length);

export function closeTopModal(): boolean {
  const top = modalStack.at(-1);
  top?.close();
  return Boolean(top);
}

// Base z-index for modals
// Regular modal base layer. Nested modals are raised above the active stack automatically.
const BASE_Z_INDEX = 50;
// Z-index increment for nested modals
const Z_INDEX_INCREMENT = 10;

// Large application modals must cover floating panels such as AI chat (z-50).
export const LARGE_MODAL_Z_INDEX = 60;

// Get the next available z-index
function getNextZIndex(baseZIndex?: number): number {
  if (modalStack.length === 0) {
    return baseZIndex || BASE_Z_INDEX;
  }

  const highestZIndex = Math.max(...modalStack.map((m) => m.zIndex));
  return Math.max(highestZIndex + Z_INDEX_INCREMENT, baseZIndex || BASE_Z_INDEX);
}

export function useModalClose(onClose: () => void, modalZIndex?: number, active?: () => boolean) {
  const zIndex = ref(modalZIndex ?? BASE_Z_INDEX);
  const entry = { zIndex: zIndex.value, close: onClose };
  const isTop = () => modalStack.at(-1) === entry;

  function handleKeyDown(event: KeyboardEvent) {
    if (event.key !== 'Escape' || event.defaultPrevented || event.isComposing || !isTop()) return;
    event.preventDefault();
    event.stopPropagation();
    if (!event.repeat) onClose();
  }

  function unregister() {
    const index = modalStack.indexOf(entry);
    if (index !== -1) modalStack.splice(index, 1);
  }

  function register(open: boolean) {
    if (!open) return unregister();
    entry.zIndex = getNextZIndex(modalZIndex);
    zIndex.value = entry.zIndex;
    modalStack.push(entry);
  }
  onBeforeMount(() => register(active?.() ?? true));
  if (active) watch(active, register);

  onMounted(() => {
    // Nested controls get the first chance to dismiss themselves.
    document.addEventListener('keydown', handleKeyDown);
  });

  onUnmounted(() => {
    unregister();
    document.removeEventListener('keydown', handleKeyDown);
  });

  return {
    zIndex,
    isTop,
  };
}
