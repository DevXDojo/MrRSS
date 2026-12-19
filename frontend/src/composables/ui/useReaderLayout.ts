import { computed, onMounted, onUnmounted, ref } from 'vue';

// Touch-only tablets may have room for two panes without a mouse or a keyboard.
// Keep input capabilities separate from the number of visible panes.
export const mobileControls = ref(false);

// Reserve room for the activity rail, feeds, list and a readable article before docking.
function layoutForWidth(width: number) {
  if (width < 768) return 'single';
  if (width < 1120) return 'split';
  return 'wide';
}

export function useReaderLayout() {
  const nativeMobile = !!document.querySelector('meta[name="mrrss-mobile"]');
  const layout = ref(layoutForWidth(window.innerWidth));
  const singlePane = computed(() => layout.value === 'single');
  const overlay = computed(() => layout.value !== 'wide');
  const desktopExpanded = ref(localStorage.getItem('FeedListExpanded') !== 'false');
  const drawerOpen = ref(false);
  const sidebarOpen = computed(() => (overlay.value ? drawerOpen.value : desktopExpanded.value));

  function toggleSidebar() {
    if (overlay.value) {
      drawerOpen.value = !drawerOpen.value;
    } else {
      desktopExpanded.value = !desktopExpanded.value;
      localStorage.setItem('FeedListExpanded', String(desktopExpanded.value));
    }
  }

  const touchOnly = window.matchMedia?.(
    '(pointer: coarse) and (hover: none) and (not (any-pointer: fine))'
  );
  let pressed: Element | null = null;
  function releasePress() {
    pressed?.removeAttribute('data-pressing');
    pressed = null;
  }

  function updatePointer(event: PointerEvent) {
    // Compatibility mouse events after a tap do not produce mouse pointer events.
    document.documentElement.toggleAttribute('data-touch-input', event.pointerType === 'touch');
    if (event.type !== 'pointerdown') return;
    releasePress();
    // Scrollable surfaces can defer :active until release. Show the press now,
    // and let pointercancel clear it when scrolling or zooming takes over.
    if (event.pointerType !== 'touch' || !event.isPrimary || !(event.target instanceof Element)) return;
    pressed = event.target.closest(
      'button, .article-card, .article-card-item, .feed-item, .category-header, .feed-entry, .select-option, .setting-item'
    );
    pressed?.setAttribute('data-pressing', '');
  }
  function resize() {
    mobileControls.value = nativeMobile || window.innerWidth < 768 || !!touchOnly?.matches;
    layout.value = layoutForWidth(window.innerWidth);
    if (!overlay.value) drawerOpen.value = false;
  }
  resize();
  onMounted(() => {
    document.documentElement.toggleAttribute('data-touch-input', !!touchOnly?.matches);
    window.addEventListener('pointerover', updatePointer, true);
    window.addEventListener('pointerdown', updatePointer, true);
    window.addEventListener('pointerup', releasePress, true);
    window.addEventListener('pointercancel', releasePress, true);
    window.addEventListener('blur', releasePress);
    window.addEventListener('resize', resize);
    touchOnly?.addEventListener?.('change', resize);
  });
  onUnmounted(() => {
    document.documentElement.removeAttribute('data-touch-input');
    window.removeEventListener('pointerover', updatePointer, true);
    window.removeEventListener('pointerdown', updatePointer, true);
    window.removeEventListener('pointerup', releasePress, true);
    window.removeEventListener('pointercancel', releasePress, true);
    window.removeEventListener('blur', releasePress);
    releasePress();
    window.removeEventListener('resize', resize);
    touchOnly?.removeEventListener?.('change', resize);
  });

  return { layout, singlePane, overlay, sidebarOpen, drawerOpen, toggleSidebar };
}
