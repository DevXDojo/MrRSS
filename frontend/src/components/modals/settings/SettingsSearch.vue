<script setup lang="ts">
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
defineExpose({ focus });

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
          :placeholder="t('setting.search.promptPlaceholder')"
          class="w-full rounded-xl border border-border bg-bg-primary py-3 pe-10 ps-10 text-sm text-text-primary placeholder:text-text-secondary transition-[border-color,box-shadow]"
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
          class="overlay-divider border-b last:border-0"
          role="option"
          :aria-selected="activeIndex === resultIndex"
          @mouseenter="activeId = result.id"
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
              class="max-w-32 break-all rounded border border-border bg-bg-secondary px-1.5 py-0.5 text-xs text-text-secondary"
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
      <section
        v-for="group in suggestionGroups"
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
            <span class="suggestion-icon">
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
  @apply mb-8 grid gap-5;
}

.search-heading h2 {
  @apply m-0 text-2xl leading-tight font-semibold tracking-tight text-text-primary sm:text-3xl;
}

.search-field {
  @apply relative rounded-xl;
  box-shadow: 0 6px 20px color-mix(in srgb, var(--accent-color) 9%, transparent);
}

.search-field input {
  min-height: 3.25rem;
}

.search-field input:focus {
  outline: none;
  border-color: var(--accent-color);
  box-shadow: var(--ui-focus);
}

.search-suggestions {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 0.75rem;
}

.search-row {
  @apply flex min-h-11 w-full cursor-pointer items-center gap-3 px-3 py-2.5 text-left text-sm text-text-primary transition-colors;
}

.search-list,
.search-suggestion {
  border: 1px solid var(--overlay-line);
  border-radius: var(--ui-radius-surface);
  background-color: var(--bg-primary);
  box-shadow: var(--ui-shadow);
}

.search-list {
  @apply overflow-hidden;
}

.search-suggestion {
  @apply min-h-16 font-medium;
}

.suggestion-icon {
  @apply grid size-9 shrink-0 place-items-center text-accent;
  background: var(--ui-selected);
  border-radius: var(--ui-radius-control);
}

.search-row:hover,
.search-result-active {
  background-color: var(--ui-hover);
}

.search-suggestion:hover {
  border-color: color-mix(in srgb, var(--accent-color) 40%, var(--border-color));
}

@container settings-pane (min-width: 32rem) {
  .search-suggestions {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
