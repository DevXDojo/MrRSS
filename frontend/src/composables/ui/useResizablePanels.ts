import { ref, onBeforeUnmount } from 'vue';

export function useResizablePanels() {
  const sidebarWidth = ref<number>(256);
  const articleListWidth = ref<number>(350);
  const isResizingSidebar = ref<boolean>(false);
  let activePointer: number | null = null;
  const compactMode = ref<boolean>(false);

  let previousCursor = '';
  let previousSelect = '';

  const storageKey = () => `articleListWidth:${compactMode.value ? 'compact' : 'normal'}`;

  function restoreArticleListWidth(): void {
    const fallback = compactMode.value ? 500 : 350;
    try {
      const saved = localStorage.getItem(storageKey());
      const width = saved === null ? fallback : Number(saved);
      articleListWidth.value =
        Number.isFinite(width) && width > 0
          ? Math.min(compactMode.value ? 800 : 600, Math.max(compactMode.value ? 300 : 280, width))
          : fallback;
    } catch {
      articleListWidth.value = fallback;
    }
  }

  // Track initial mouse position when starting resize
  const initialMouseX = ref<number>(0);
  const initialArticleListWidth = ref<number>(400);

  function setCompactMode(enabled: boolean): void {
    stopResizeArticleList();
    compactMode.value = enabled;
    restoreArticleListWidth();
  }

  restoreArticleListWidth();

  // Sidebar resize handlers
  function startResizeSidebar(): void {
    isResizingSidebar.value = true;
    document.body.style.cursor = 'col-resize';
    document.body.style.userSelect = 'none';
    window.addEventListener('mousemove', handleResizeSidebar);
    window.addEventListener('mouseup', stopResizeSidebar);
  }

  function handleResizeSidebar(event: MouseEvent): void {
    if (!isResizingSidebar.value) return;
    const newWidth = event.clientX;
    if (newWidth >= 180 && newWidth <= 450) {
      sidebarWidth.value = newWidth;
    }
  }

  function stopResizeSidebar(): void {
    isResizingSidebar.value = false;
    document.body.style.cursor = '';
    document.body.style.userSelect = '';
    window.removeEventListener('mousemove', handleResizeSidebar);
    window.removeEventListener('mouseup', stopResizeSidebar);
  }

  // Article list resize handlers
  function startResizeArticleList(event: PointerEvent): void {
    if (event.button !== 0 || activePointer !== null) return;
    event.preventDefault();
    activePointer = event.pointerId;
    if (event.currentTarget instanceof HTMLElement) {
      event.currentTarget.setPointerCapture(event.pointerId);
    }
    // Store initial mouse position and article list width
    initialMouseX.value = event.clientX;
    const renderedWidth =
      event.currentTarget instanceof HTMLElement
        ? event.currentTarget.previousElementSibling?.getBoundingClientRect().width
        : undefined;
    initialArticleListWidth.value =
      renderedWidth && renderedWidth > 0 ? renderedWidth : articleListWidth.value;
    previousCursor = document.body.style.cursor;
    previousSelect = document.body.style.userSelect;
    document.body.style.cursor = 'col-resize';
    document.body.style.userSelect = 'none';
    window.addEventListener('pointermove', handleResizeArticleList);
    window.addEventListener('pointerup', finishPointerResize);
    window.addEventListener('pointercancel', finishPointerResize);
    window.addEventListener('blur', stopResizeArticleList);
  }

  function handleResizeArticleList(event: PointerEvent): void {
    if (event.pointerId !== activePointer) return;
    const currentMouseX = event.clientX;
    // Calculate the delta from the initial position and apply to initial width
    const deltaX = currentMouseX - initialMouseX.value;
    const newWidth = initialArticleListWidth.value + deltaX;
    // In compact mode, allow wider range (300-800), in normal mode (250-600)
    const minWidth = compactMode.value ? 300 : 280;
    const maxWidth = compactMode.value ? 800 : 600;
    if (newWidth >= minWidth && newWidth <= maxWidth) {
      articleListWidth.value = newWidth;
    }
  }

  function finishPointerResize(event: PointerEvent) {
    if (event.pointerId === activePointer) stopResizeArticleList();
  }

  function stopResizeArticleList(): void {
    if (activePointer === null) return;
    activePointer = null;
    document.body.style.cursor = previousCursor;
    document.body.style.userSelect = previousSelect;
    window.removeEventListener('pointermove', handleResizeArticleList);
    window.removeEventListener('pointerup', finishPointerResize);
    window.removeEventListener('pointercancel', finishPointerResize);
    window.removeEventListener('blur', stopResizeArticleList);
    try {
      localStorage.setItem(storageKey(), String(articleListWidth.value));
    } catch {
      // Keep resizing usable when browser storage is unavailable.
    }
  }

  // Cleanup
  onBeforeUnmount(() => {
    stopResizeArticleList();
    window.removeEventListener('mousemove', handleResizeSidebar);
    window.removeEventListener('mouseup', stopResizeSidebar);
  });

  return {
    sidebarWidth,
    articleListWidth,
    startResizeSidebar,
    startResizeArticleList,
    stopResizeArticleList,
    setCompactMode,
  };
}
