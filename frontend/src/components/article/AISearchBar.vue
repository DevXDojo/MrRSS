<script setup lang="ts">
import { withShortcut } from '@/composables/ui/shortcutBindings';
import { ref, computed, onMounted, onBeforeUnmount } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhMagnifyingGlass, PhX, PhSparkle, PhSpinner } from '@phosphor-icons/vue';
import type { Article } from '@/types/models';
import { getAIErrorMessage } from '@/utils/aiError';

const { t } = useI18n();
defineProps<{ cloudEnabled: boolean }>();
const emit = defineEmits<{
  search: [articles: Article[], local: boolean];
  clear: [];
}>();

const searchQuery = ref('');
const isSearching = ref(false);
const resultMode = ref<'local' | 'cloud' | null>(null);
let currentRequest: AbortController | undefined;
const canSearch = computed(() => searchQuery.value.trim().length > 0 && !isSearching.value);

async function performSearch(mode: 'local' | 'cloud') {
  if (!canSearch.value) return;
  const query = searchQuery.value.trim();
  const request = new AbortController();
  currentRequest = request;
  isSearching.value = true;

  try {
    const response =
      mode === 'local'
        ? await fetch('/api/articles/search?' + new URLSearchParams({ q: query }), {
            signal: request.signal,
          })
        : await fetch('/api/ai/search', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ query }),
            signal: request.signal,
          });
    const data = await response.json();
    if (request !== currentRequest) return;
    if (!response.ok || (mode === 'cloud' && !data.success)) {
      window.showToast(
        mode === 'local' ? t('localSearch.failed') : getAIErrorMessage(data, response.status),
        'error'
      );
      return;
    }
    const articles: Article[] = mode === 'local' ? data : (data.articles ?? []);
    if (!Array.isArray(articles)) throw new Error('Invalid article search response');
    const local = mode === 'local' || data.local === true;
    resultMode.value = local ? 'local' : 'cloud';
    emit('search', articles, local);
    if (mode === 'cloud' && data.fallback_code) {
      window.showToast(
        t('aiSearch.localFallback', {
          reason: getAIErrorMessage({ error_code: data.fallback_code }),
        }),
        'warning'
      );
    }
  } catch {
    if (request !== currentRequest) return;
    window.showToast(t(mode === 'local' ? 'localSearch.failed' : 'aiSearch.searchFailed'), 'error');
  } finally {
    if (request === currentRequest) {
      currentRequest = undefined;
      isSearching.value = false;
    }
  }
}

function clearSearch() {
  cancelPendingSearch();
  searchQuery.value = '';
  resultMode.value = null;
  emit('clear');
}

function cancelPendingSearch() {
  currentRequest?.abort();
  currentRequest = undefined;
  isSearching.value = false;
}

function handleKeyDown(event: KeyboardEvent) {
  if (event.isComposing) return;
  if (event.key === 'Enter') {
    event.preventDefault();
    void performSearch('local');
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
  <div class="ai-search-bar shrink-0 border-b border-border bg-bg-primary" :aria-busy="isSearching">
    <div class="flex items-center">
      <div class="relative flex-1 min-w-0">
        <input
          v-model="searchQuery"
          data-search-input
          :title="withShortcut(t('localSearch.placeholder'), 'focusSearch')"
          :aria-label="t('localSearch.placeholder')"
          type="search"
          maxlength="300"
          :placeholder="t('localSearch.placeholder')"
          class="w-full bg-bg-tertiary py-2 pl-3 pr-8 text-sm focus:outline-none [&::-webkit-search-cancel-button]:hidden"
          @input="cancelPendingSearch"
          @keydown="handleKeyDown"
        />
        <button
          v-if="searchQuery || resultMode"
          type="button"
          class="absolute right-2 top-1/2 -translate-y-1/2 p-1 text-text-secondary hover:text-text-primary"
          :title="t('common.clear')"
          :aria-label="t('common.clear')"
          @click="clearSearch"
        >
          <PhX :size="12" />
        </button>
      </div>
      <button
        type="button"
        class="px-2.5 py-2 text-text-secondary hover:text-accent disabled:opacity-50"
        :disabled="!canSearch"
        :title="t('localSearch.button')"
        :aria-label="t('localSearch.button')"
        @click="performSearch('local')"
      >
        <PhSpinner v-if="isSearching" :size="16" class="animate-spin" />
        <PhMagnifyingGlass v-else :size="16" />
      </button>
      <button
        v-if="cloudEnabled"
        type="button"
        class="ai-search-button flex items-center gap-1 px-2.5 py-2 text-sm shrink-0 text-accent hover:bg-accent/10 disabled:opacity-50"
        :disabled="!canSearch"
        :title="t('aiSearch.buttonTitle')"
        @click="performSearch('cloud')"
      >
        <PhSparkle :size="16" />
        <span class="hidden sm:inline">{{ t('aiSearch.button') }}</span>
      </button>
    </div>

    <div
      v-if="resultMode"
      class="px-3 py-1.5 text-xs text-accent flex items-center gap-1 border-t border-border/50"
      role="status"
    >
      <PhMagnifyingGlass v-if="resultMode === 'local'" :size="12" />
      <PhSparkle v-else :size="12" />
      <span>{{
        t(resultMode === 'local' ? 'localSearch.showingResults' : 'aiSearch.showingResults')
      }}</span>
      <button type="button" class="ml-1 underline hover:text-accent/80" @click="clearSearch">
        {{ t('aiSearch.clearResults') }}
      </button>
    </div>
  </div>
</template>
