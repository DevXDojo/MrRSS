<script setup lang="ts">
import { mobileControls } from '@/composables/ui/useReaderLayout';
import { useModalClose } from '@/composables/ui/useModalClose';
import { ref, watch, onMounted, onBeforeUnmount, nextTick } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhMagnifyingGlass, PhCaretUp, PhCaretDown, PhX } from '@phosphor-icons/vue';

const { t } = useI18n();

interface Props {
  containerSelector: string; // CSS selector for the content container to search in
  articleId?: number | null; // Article ID to trigger re-search when switching
}

const props = defineProps<Props>();

const emit = defineEmits<{
  close: [];
}>();

useModalClose(close, undefined, () => mobileControls.value);

// Persistent search query that survives article switches
const searchQuery = ref('');
const currentIndex = ref(0);
const totalMatches = ref(0);
const searchInput = ref<HTMLInputElement | null>(null);

// Track current highlights
let currentMarkElements: HTMLElement[] = [];

// Focus input when mounted
onMounted(() => {
  nextTick(() => {
    searchInput.value?.focus();
  });
});

// Cancel deferred highlighting when the user switches articles again or leaves.
watch(() => props.articleId, (_, __, onCleanup) => {
  const timer = setTimeout(() => {
    if (searchQuery.value.trim()) performSearch(searchQuery.value);
  }, 100);
  onCleanup(() => clearTimeout(timer));
});

// Clean up highlights when closing or changing query
function clearHighlights() {
  currentMarkElements.forEach((mark) => {
    const parent = mark.parentNode;
    if (parent) {
      // Replace the mark element with its text content
      parent.replaceChild(document.createTextNode(mark.textContent || ''), mark);
      // Normalize the parent to merge adjacent text nodes
      parent.normalize();
    }
  });
  currentMarkElements = [];
  currentIndex.value = 0;
  totalMatches.value = 0;
}

// Watch for search query changes
watch(searchQuery, (newQuery) => {
  if (!newQuery.trim()) {
    clearHighlights();
    return;
  }
  performSearch(newQuery);
});

function performSearch(query: string) {
  // Clear previous highlights
  clearHighlights();

  if (!query.trim()) {
    return;
  }

  // Find the content container
  const container = document.querySelector(props.containerSelector);
  if (!container) {
    console.warn('Search container not found:', props.containerSelector);
    return;
  }

  // Use TreeWalker to find all text nodes
  const walker = document.createTreeWalker(container, NodeFilter.SHOW_TEXT, {
    acceptNode: (node) => {
      // Skip if parent is script, style, or our own mark elements
      const parent = node.parentElement;
      if (!parent) return NodeFilter.FILTER_REJECT;
      if (['SCRIPT', 'STYLE', 'MARK', 'CODE', 'PRE'].includes(parent.tagName)) {
        return NodeFilter.FILTER_REJECT;
      }
      // Only accept if contains search text
      if (node.textContent?.toLowerCase().includes(query.toLowerCase())) {
        return NodeFilter.FILTER_ACCEPT;
      }
      return NodeFilter.FILTER_REJECT;
    },
  });

  const textNodes: Text[] = [];
  let node: Node | null;
  while ((node = walker.nextNode())) {
    textNodes.push(node as Text);
  }

  // Highlight matches
  const regex = new RegExp(`(${escapeRegex(query)})`, 'gi');
  const allHighlights: HTMLElement[] = [];

  textNodes.forEach((textNode) => {
    const text = textNode.textContent || '';
    // The captured delimiters occupy odd positions, including adjacent matches.

    // Split text and wrap matches
    const fragments = text.split(regex);
    const parent = textNode.parentNode;
    if (!parent) return;

    const newNodes: Node[] = [];
    fragments.forEach((fragment, index) => {
      if (index % 2) {
        const mark = document.createElement('mark');
        mark.className = 'search-highlight';
        mark.textContent = fragment;
        newNodes.push(mark);
        allHighlights.push(mark);
      } else if (fragment) {
        newNodes.push(document.createTextNode(fragment));
      }
    });

    // Replace text node with new nodes
    parent.insertBefore(document.createDocumentFragment(), textNode);
    newNodes.forEach((newNode) => {
      parent.insertBefore(newNode, textNode);
    });
    parent.removeChild(textNode);
  });

  currentMarkElements = allHighlights;
  totalMatches.value = allHighlights.length;
  currentIndex.value = allHighlights.length > 0 ? 1 : 0;

  // Scroll to first match
  if (allHighlights.length > 0) {
    scrollToHighlight(0);
  }
}

function escapeRegex(string: string): string {
  return string.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

function scrollToHighlight(index: number) {
  if (index < 0 || index >= currentMarkElements.length) return;

  const element = currentMarkElements[index];
  element.scrollIntoView({
    behavior: 'smooth',
    block: 'center',
  });

  // Update active state
  currentMarkElements.forEach((mark, i) => {
    if (i === index) {
      mark.classList.add('search-highlight-active');
    } else {
      mark.classList.remove('search-highlight-active');
    }
  });
}

function goToNext() {
  if (currentMarkElements.length === 0) return;

  const nextIndex = currentIndex.value % currentMarkElements.length;
  currentIndex.value = nextIndex + 1;
  scrollToHighlight(nextIndex);
}

function goToPrevious() {
  if (currentMarkElements.length === 0) return;

  const prevIndex =
    (currentIndex.value - 2 + currentMarkElements.length) % currentMarkElements.length;
  currentIndex.value = prevIndex + 1;
  scrollToHighlight(prevIndex);
}

function close() {
  clearHighlights();
  emit('close');
}

function findMatch(event: KeyboardEvent) {
  if (event.isComposing) return;
  event.preventDefault();
  if (event.shiftKey) goToPrevious();
  else goToNext();
}

function clearQuery() {
  searchQuery.value = '';
  searchInput.value?.focus();
}

function handleEscape(event: KeyboardEvent) {
  if (
    event.key !== 'Escape' ||
    event.repeat ||
    event.defaultPrevented ||
    event.isComposing ||
    document.querySelector('[data-modal-open="true"], [data-image-viewer="true"]')
  )
    return;
  event.preventDefault();
  event.stopPropagation();
  close();
}

onMounted(() => {
  document.addEventListener('keydown', handleEscape);
});

onBeforeUnmount(() => {
  clearHighlights();
  document.removeEventListener('keydown', handleEscape);
});
</script>

<template>
  <div
    class="find-in-page-bar"
    :class="{ 'find-empty': searchQuery && !totalMatches }"
    role="search"
    :aria-label="t('common.findInPage.findInPagePlaceholder')"
  >
    <div class="find-input-wrapper">
      <PhMagnifyingGlass :size="16" class="search-icon" />
      <input
        ref="searchInput"
        enterkeyhint="search"
        v-model="searchQuery"
        type="text"
        class="find-input input-field w-full px-8"
        :placeholder="t('common.findInPage.findInPagePlaceholder')"
        :aria-label="t('common.findInPage.findInPagePlaceholder')"
        @keydown.enter="findMatch"
      />
      <button
        v-if="searchQuery"
        type="button"
        class="clear-icon overlay-icon-button"
        :aria-label="t('common.clear')"
        @click="clearQuery"
      >
        <PhX :size="14" aria-hidden="true" />
      </button>
    </div>

    <div v-if="searchQuery" class="find-navigation">
      <span class="find-count" role="status">
        <strong>{{ currentIndex }}</strong> <span class="opacity-75">/ {{ totalMatches }}</span>
      </span>
      <button
        class="nav-button toolbar-button size-7"
        :disabled="totalMatches === 0"
        :title="t('common.findInPage.previousMatch')"
        @click="goToPrevious"
      >
        <PhCaretUp :size="16" />
      </button>
      <button
        class="nav-button toolbar-button size-7"
        :disabled="totalMatches === 0"
        :title="t('common.findInPage.nextMatch')"
        @click="goToNext"
      >
        <PhCaretDown :size="16" />
      </button>
    </div>

    <button
      type="button"
      class="nav-button toolbar-button size-7"
      :title="t('common.close')"
      :aria-label="t('common.close')"
      @click="close"
    >
      <PhX :size="16" />
    </button>
  </div>
</template>

<style scoped>
@reference "../../style.css";
.find-in-page-bar {
  @apply flex shrink-0 items-center gap-1.5 px-2 py-1.5 sm:px-3;
  border-bottom: 1px solid var(--overlay-line);
  background-color: var(--overlay-paper);
}

.find-input-wrapper {
  @apply relative flex min-w-0 flex-1 items-center;
  max-width: 24rem;
}

.search-icon {
  @apply absolute left-2 text-text-secondary pointer-events-none;
}

.find-input-wrapper:focus-within .search-icon {
  color: var(--ui-accent-text);
}

.find-input {
  --ui-control-height: 2.125rem;
}

.clear-icon {
  @apply absolute right-0.5;
}

.find-navigation {
  @apply flex items-center gap-1;
}

.find-count {
  @apply px-1.5 py-0.5 text-center text-xs font-medium tabular-nums whitespace-nowrap;
  color: var(--ui-accent-text);
}
.find-empty .find-count,
.find-empty .find-input-wrapper .search-icon {
  color: var(--overlay-danger);
}

.find-empty .find-input {
  border-color: var(--overlay-danger);
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--overlay-danger) 14%, transparent);
}
@media (width < 768px) {
  .find-in-page-bar { padding-top: calc(0.375rem + env(safe-area-inset-top)); gap: 0; }
  .find-navigation { gap: 0; }
  .nav-button, .clear-icon { width: 44px; height: 44px; }
  .find-input { --ui-control-height: 44px; font-size: 16px; }
}
</style>
