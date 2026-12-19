<script setup lang="ts">
import { withShortcut } from '@/composables/ui/shortcutBindings';
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhMagnifyingGlass, PhX, PhSpinner } from '@phosphor-icons/vue';
import type { Article } from '@/types/models';

const { t } = useI18n();
const emit = defineEmits<{
  search: [articles: Article[], query: string];
  clear: [];
}>();

const searchQuery = ref('');
const input = ref<HTMLInputElement>();
defineExpose({ focus: () => input.value?.focus(), clearSearch });
const query = computed(() => searchQuery.value.trim());
const isSearching = ref(false);
const hasResults = ref(false);
let searchTimer: ReturnType<typeof setTimeout> | undefined;
let currentRequest: AbortController | undefined;

async function performSearch(query: string) {
  const request = new AbortController();
  currentRequest = request;
  isSearching.value = true;

  try {
    const response = await fetch('/api/articles/search?' + new URLSearchParams({ q: query }), {
      signal: request.signal,
    });
    if (!response.ok) throw new Error(`HTTP ${response.status}`);
    const articles: Article[] = await response.json();
    if (request !== currentRequest) return;
    if (!Array.isArray(articles)) throw new Error('Invalid article search response');
    hasResults.value = true;
    emit('search', articles, query);
  } catch {
    if (request !== currentRequest) return;
    window.showToast(t('localSearch.failed'), 'error');
  } finally {
    if (request === currentRequest) {
      currentRequest = undefined;
      isSearching.value = false;
    }
  }
}

function clearSearch() {
  searchQuery.value = '';
}

function cancelPendingSearch() {
  clearTimeout(searchTimer);
  searchTimer = undefined;
  currentRequest?.abort();
  currentRequest = undefined;
  isSearching.value = false;
}

watch(
  query,
  (value) => {
    cancelPendingSearch();
    if (!value) {
      hasResults.value = false;
      emit('clear');
      return;
    }
    searchTimer = setTimeout(() => {
      searchTimer = undefined;
      void performSearch(value);
    }, 300);
  },
  { flush: 'sync' }
);

function handleKeyDown(event: KeyboardEvent) {
  if (event.isComposing) return;
  if (event.key === 'Enter') {
    event.preventDefault();
    if (query.value && !isSearching.value) {
      clearTimeout(searchTimer);
      searchTimer = undefined;
      void performSearch(query.value);
    }
  } else if (event.key === 'Escape') {
    clearSearch();
  }
}

onMounted(() => window.addEventListener('article-feed-selected', clearSearch));
onBeforeUnmount(() => {
  cancelPendingSearch();
  window.removeEventListener('article-feed-selected', clearSearch);
});
</script>

<template>
  <div class="shrink-0 border-b border-border" :aria-busy="isSearching">
    <div class="list-search-row relative">
      <input
        ref="input"
        enterkeyhint="search"
        v-model="searchQuery"
        data-search-input
        :title="withShortcut(t('localSearch.label'), 'focusSearch')"
        :aria-label="t('localSearch.label')"
        type="search"
        maxlength="300"
        :placeholder="t('localSearch.placeholder')"
        class="input-field list-search-input"
        @keydown="handleKeyDown"
      />
      <button
        v-if="searchQuery"
        type="button"
        class="list-search-clear"
        :title="t('common.clear')"
        :aria-label="t('common.clear')"
        @click="clearSearch"
      >
        <PhX :size="12" />
      </button>
      <span class="list-search-icon" aria-hidden="true">
        <PhSpinner v-if="isSearching" :size="16" class="animate-spin" />
        <PhMagnifyingGlass v-else :size="16" weight="bold" />
      </span>
    </div>

    <div
      v-if="hasResults"
      class="px-3 py-1.5 text-xs text-[var(--ui-accent-text)] flex items-center gap-1.5"
      role="status"
    >
      <PhMagnifyingGlass :size="12" />
      <span>{{ t('localSearch.showingResults') }}</span>
      <button
        type="button"
        class="ms-auto shrink-0 font-medium hover:underline"
        @click="clearSearch"
      >
        {{ t('common.clear') }}
      </button>
    </div>
  </div>
</template>
