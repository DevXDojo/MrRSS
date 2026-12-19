<script setup lang="ts">
import { mobileControls } from '@/composables/ui/useReaderLayout';
import { computed, nextTick, ref, useId, watch, type Component } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhArrowRight, PhArrowUpLeft, PhMagnifyingGlass, PhX } from '@phosphor-icons/vue';
import type { SettingsSearchResult } from '@/utils/settingsSearch';

const props = defineProps<{
  results: readonly SettingsSearchResult[];
  searching?: boolean;
  suggestionGroups: readonly {
    label: string;
    kind: 'question' | 'shortcut';
    items: readonly { id: string; title: string; subtitle?: string; icon: Component }[];
  }[];
}>();
const emit = defineEmits<{
  select: [result: SettingsSearchResult];
  suggest: [id: string, question?: string];
}>();

const query = defineModel<string>({ required: true });
const { t } = useI18n();
const input = ref<HTMLInputElement>();
const list = ref<HTMLElement>();
const pageSize = 20;
const activeId = ref<string>();
const limit = ref(pageSize);
const listId = useId();

const hasQuery = computed(() => Boolean(query.value.trim()));
const visibleResults = computed(() => props.results.slice(0, limit.value));
const moreResults = computed(() => props.results.length > visibleResults.value.length);
const activeIndex = computed(() =>
  visibleResults.value.findIndex(({ id }) => id === activeId.value)
);

function focus() {
  input.value?.focus();
}
const inSearch = ref(false);
watch(mobileControls, (mobile) => {
  if (!mobile) inSearch.value = false;
  else if (!hasQuery.value) input.value?.blur();
});
function cancelSearch() {
  if (!inSearch.value && !hasQuery.value) return false;
  inSearch.value = false;
  query.value = '';
  input.value?.blur();
  return true;
}
defineExpose({ focus, cancelSearch });

function select(result: SettingsSearchResult) {
  activeId.value = result.id;
  emit('select', result);
}

function clear() {
  query.value = '';
  focus();
}

async function activate(index: number) {
  activeId.value = visibleResults.value[index]?.id;
  await nextTick();
  list.value?.children[activeIndex.value]?.scrollIntoView({ block: 'nearest' });
}

function showMore() {
  const firstNewIndex = visibleResults.value.length;
  limit.value += pageSize;
  input.value?.focus({ preventScroll: true });
  void activate(firstNewIndex);
}

function onKeydown(event: KeyboardEvent) {
  if (event.isComposing) return;
  if (event.key === 'Escape' && query.value) {
    event.preventDefault();
    clear();
    return;
  }
  const count = visibleResults.value.length;
  if (!hasQuery.value || !count) return;

  if (event.key === 'Enter') {
    event.preventDefault();
    const result = visibleResults.value[Math.max(0, activeIndex.value)];
    if (result) select(result);
    return;
  }
  if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return;
  event.preventDefault();
  if (event.key === 'ArrowDown') {
    void activate((activeIndex.value + 1) % count);
  } else {
    void activate(activeIndex.value <= 0 ? count - 1 : activeIndex.value - 1);
  }
}

watch(query, () => {
  limit.value = pageSize;
  activeId.value = undefined;
});
</script>

<template>
  <section class="settings-search-main">
    <header class="search-heading">
      <h2>{{ t('setting.search.title') }}</h2>
      <svg
        class="search-waves"
        viewBox="0 0 460 140"
        fill="none"
        aria-hidden="true"
        focusable="false"
      >
        <path
          v-for="i in 12"
          :key="i"
          :d="`M0 ${94 - i * 2.55} C 106 ${131 - i * 4.5}, 145 ${-10 + i * 7.5}, 239 ${53 + i * 3}
               S 368 ${107 - i * 9}, 466 ${8 + i * 7.5}`"
          :stroke="i < 7 ? 'var(--accent-color)' : 'var(--accent-companion)'"
          stroke-width="1.1"
        />
      </svg>
      <div class="search-field">
        <PhMagnifyingGlass
          :size="17"
          class="pointer-events-none absolute start-3 top-1/2 -translate-y-1/2 text-accent"
          aria-hidden="true"
        />
        <input
          ref="input"
          v-model="query"
          type="text"
          maxlength="240"
          autocomplete="off"
          role="combobox"
          aria-autocomplete="list"
          :aria-expanded="hasQuery && visibleResults.length > 0"
          :aria-controls="hasQuery && visibleResults.length ? listId : undefined"
          :aria-activedescendant="
            hasQuery && activeIndex >= 0 ? listId + '-' + activeIndex : undefined
          "
          :aria-label="t('setting.search.placeholder')"
          :placeholder="t(mobileControls ? 'setting.search.placeholder' : 'setting.search.promptPlaceholder')"
          class="w-full rounded-[var(--ui-radius-surface)] border border-border bg-bg-primary py-3 pe-10 ps-10 text-sm text-text-primary placeholder:text-text-secondary transition-[border-color,box-shadow]"
          enterkeyhint="search"
          @focus="inSearch = mobileControls"
          @click="inSearch = mobileControls"
          @keydown="onKeydown"
        />
        <button
          v-if="query"
          type="button"
          class="absolute end-1.5 top-1/2 grid size-9 -translate-y-1/2 cursor-pointer place-items-center rounded-lg text-text-secondary hover:bg-bg-tertiary hover:text-text-primary"
          :aria-label="t('setting.search.clear')"
          :title="t('setting.search.clear')"
          @click="clear"
        >
          <PhX :size="19" />
        </button>
      </div>
      <button v-if="mobileControls && (inSearch || hasQuery)" class="search-cancel" @click="cancelSearch">
        {{ t('common.cancel') }}
      </button>
    </header>

    <div v-if="hasQuery" class="search-results" :aria-busy="searching || undefined">
      <ul
        v-if="visibleResults.length"
        :id="listId"
        ref="list"
        class="search-list m-0 list-none"
        role="listbox"
        :aria-label="t('setting.search.title')"
      >
        <li
          v-for="(result, resultIndex) in visibleResults"
          :id="listId + '-' + resultIndex"
          :key="result.id"
          role="option"
          :aria-selected="activeIndex === resultIndex"
          @pointerenter="$event.pointerType === 'mouse' && (activeId = result.id)"
        >
          <button
            type="button"
            tabindex="-1"
            :class="{ 'search-result-active': activeIndex === resultIndex }"
            class="search-row"
            @mousedown.prevent
            @click="select(result)"
          >
            <span class="min-w-0 flex-1">
              <span class="block break-words text-sm font-medium text-text-primary">{{
                result.label
              }}</span>
              <span
                v-if="result.path !== result.label"
                class="block break-words text-xs text-text-secondary"
              >
                {{ result.path }}
              </span>
              <span v-if="result.hintKey" class="block break-words text-xs text-text-secondary">
                {{ t(result.hintKey) }}
              </span>
            </span>
            <kbd
              v-if="result.shortcut"
              class="max-w-32 break-all px-1 py-0.5 text-xs text-text-secondary"
              >{{ result.shortcut }}</kbd
            >
            <PhArrowRight :size="15" class="shrink-0 text-text-secondary" />
          </button>
        </li>
      </ul>
      <p v-else role="status" class="m-0 py-2 text-sm text-text-secondary">
        {{ t(searching ? 'setting.search.matchingIntent' : 'setting.search.noResults') }}
      </p>

      <button
        v-if="moreResults"
        type="button"
        class="min-h-9 cursor-pointer py-1.5 text-sm font-medium text-accent hover:underline"
        @click="showMore"
      >
        {{ t('setting.search.showMore') }}
      </button>
    </div>

    <div v-else class="space-y-5">
      <slot v-if="!mobileControls || !inSearch" />
      <section
        v-for="group in (mobileControls && !inSearch ? [] : suggestionGroups)"
        :key="group.kind"
        :aria-labelledby="`${listId}-${group.kind}`"
      >
        <h3 :id="`${listId}-${group.kind}`" class="mb-3 text-sm font-semibold text-text-secondary">
          {{ group.label }}
        </h3>
        <div class="search-suggestions">
          <button
            v-for="suggestion in group.items"
            :key="suggestion.id"
            type="button"
            class="search-row group search-suggestion"
            @click="
              emit(
                'suggest',
                suggestion.id,
                group.kind === 'question' ? suggestion.title : undefined
              )
            "
          >
            <span class="suggestion-icon" :data-topic="suggestion.id.split(':')[0]">
              <component :is="suggestion.icon" :size="20" weight="duotone" aria-hidden="true" />
            </span>
            <span class="min-w-0 flex-1 break-words leading-5">
              <span class="block">{{ suggestion.title }}</span>
              <span v-if="suggestion.subtitle" class="block text-xs text-text-secondary">
                {{ suggestion.subtitle }}
              </span>
            </span>
            <component
              :is="group.kind === 'question' ? PhArrowUpLeft : PhArrowRight"
              :size="14"
              aria-hidden="true"
              class="shrink-0 text-text-secondary group-hover:text-accent"
            />
          </button>
        </div>
      </section>
    </div>
  </section>
</template>

<style scoped>
@reference "../../../style.css";

.settings-search-main {
  @apply mx-auto w-full max-w-2xl;
  padding-block: clamp(1rem, 5vh, 3rem);
}

.search-heading {
  @apply relative mb-6 grid gap-5;
}

.search-heading h2 {
  @apply m-0 text-2xl leading-tight font-semibold tracking-tight text-text-primary sm:text-3xl;
}

.search-waves {
  position: absolute;
  width: min(68%, 29rem);
  top: -3rem;
  right: -2rem;
  z-index: -1;
  pointer-events: none;
  opacity: 0.46;
  mask-image: linear-gradient(90deg, transparent, black 55%, black 88%, transparent);
}

@container settings-pane (max-width: 32rem) {
  .search-waves {
    width: 42%;
    top: -1.25rem;
    right: -1rem;
  }
}

.search-field {
  @apply relative;
}

.search-field input {
  min-height: 3.25rem;
  font-size: 0.9375rem;
  text-overflow: ellipsis;
}

.search-field input:focus {
  outline: none;
  border-color: var(--accent-color);
  box-shadow: var(--ui-focus);
}

@media (width < 768px) {
  .settings-search-main {
    padding-block: 0;
  }

  .search-heading {
    margin-bottom: 1rem;
  }

  .search-heading h2,
  .search-waves {
    display: none;
  }

  .search-field input {
    font-size: max(16px, 1rem);
    min-height: 44px;
    padding-block: 0.5rem;
    border-radius: 0.875rem;
    border-color: var(--ui-line);
  }
}

.search-suggestions {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  column-gap: 2rem;
}

.search-row {
  @apply flex min-h-11 w-full cursor-pointer items-center gap-3 px-3 py-2.5 text-left text-sm text-text-primary transition-colors;
}

.search-list {
  @apply overflow-hidden divide-y divide-[var(--ui-line)] bg-bg-primary;
  border-radius: var(--ui-radius-surface);
  box-shadow: var(--ui-shadow);
}

.search-suggestion {
  @apply min-h-14 ps-0 pe-1 font-medium;
  border-block-end: 1px solid var(--ui-line);
}

.suggestion-icon {
  @apply grid size-7 shrink-0 place-items-center;
  --topic: var(--accent-color);
  color: color-mix(in srgb, var(--topic) 72%, var(--text-primary));
}

.suggestion-icon[data-topic='feeds'] {
  --topic: #f59030;
}

.suggestion-icon[data-topic='ai'] {
  --topic: #9772f4;
}

.suggestion-icon[data-topic='content'] {
  --topic: #1cb89c;
}

.search-list .search-row:hover,
.search-result-active {
  background-color: var(--ui-hover);
}

.search-result-active .text-text-primary {
  color: var(--ui-accent-text);
}

.search-result-active > svg {
  color: var(--ui-accent-text);
}

@media (hover: hover) and (prefers-reduced-motion: no-preference) {
  .search-suggestion > svg:last-child {
    transition: transform var(--ui-transition-fast);
  }

  .search-suggestion:hover > svg:last-child {
    transform: translateY(-1px);
  }
}

.search-suggestion:hover {
  color: var(--ui-accent-text);
}

@container settings-pane (min-width: 32rem) {
  .search-suggestions {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
.search-heading:has(.search-cancel) {
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: center;
  gap: 0.625rem;
}
.search-heading:has(.search-cancel) h2 { grid-column: 1 / -1; }
.search-cancel { min-height: 44px; color: var(--ui-accent-text); }
</style>
