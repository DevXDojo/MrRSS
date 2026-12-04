import { ref, onBeforeUnmount } from 'vue';

export function useResizablePanels() {
  const sidebarWidth = ref<number>(256);
  const articleListWidth = ref<number>(350);
  const isResizingSidebar = ref<boolean>(false);
  const isResizingArticleList = ref<boolean>(false);
  const compactMode = ref<boolean>(false);
  const listLayoutMode = ref<'normal' | 'compact' | 'magazine'>('normal');

  let previousCursor = '';
  let previousSelect = '';

  const storageKey = () => `articleListWidth:${listLayoutMode.value}`;

  function getBounds(): { fallback: number; min: number; max: number } {
    if (listLayoutMode.value === 'magazine') {
      return { fallback: 480, min: 320, max: 860 };
    }
    if (listLayoutMode.value === 'compact') {
      return { fallback: 500, min: 300, max: 800 };
    }
    return { fallback: 350, min: 280, max: 600 };
  }

  function restoreArticleListWidth(): void {
    const { fallback, min, max } = getBounds();
    try {
      const saved = localStorage.getItem(storageKey());
      const width = saved === null ? fallback : Number(saved);
      articleListWidth.value =
        Number.isFinite(width) && width > 0 ? Math.min(max, Math.max(min, width)) : fallback;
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
    listLayoutMode.value = enabled ? 'compact' : 'normal';
    restoreArticleListWidth();
  }

  function setListLayoutMode(mode: string): void {
    stopResizeArticleList();
    compactMode.value = mode === 'compact';
    listLayoutMode.value =
      mode === 'compact' ? 'compact' : mode === 'magazine' ? 'magazine' : 'normal';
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
  function startResizeArticleList(event: MouseEvent): void {
    if (event.button !== 0 || isResizingArticleList.value) return;
    event.preventDefault();
    isResizingArticleList.value = true;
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
    window.addEventListener('mousemove', handleResizeArticleList);
    window.addEventListener('mouseup', stopResizeArticleList);
    window.addEventListener('blur', stopResizeArticleList);
  }

  function handleResizeArticleList(event: MouseEvent): void {
    if (!isResizingArticleList.value) return;
    const currentMouseX = event.clientX;
    // Calculate the delta from the initial position and apply to initial width
    const deltaX = currentMouseX - initialMouseX.value;
    const newWidth = initialArticleListWidth.value + deltaX;
    const { min: minWidth, max: maxWidth } = getBounds();
    if (newWidth >= minWidth && newWidth <= maxWidth) {
      articleListWidth.value = newWidth;
    }
  }

  function stopResizeArticleList(): void {
    if (!isResizingArticleList.value) return;
    isResizingArticleList.value = false;
    document.body.style.cursor = previousCursor;
    document.body.style.userSelect = previousSelect;
    window.removeEventListener('mousemove', handleResizeArticleList);
    window.removeEventListener('mouseup', stopResizeArticleList);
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
    window.removeEventListener('mousemove', handleResizeArticleList);
    window.removeEventListener('mouseup', stopResizeArticleList);
  });

  return {
    sidebarWidth,
    articleListWidth,
    startResizeSidebar,
    startResizeArticleList,
    setCompactMode,
    setListLayoutMode,
  };
}
