<script setup lang="ts">
import { computed, nextTick, ref, useId, watch, type Component } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhArrowRight, PhMagnifyingGlass, PhX } from '@phosphor-icons/vue';
import { SettingGroup } from '@/components/settings';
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
const index = ref(-1);
const limit = ref(20);
const listId = useId();

const hasQuery = computed(() => Boolean(query.value.trim()));
const visibleResults = computed(() => props.results.slice(0, limit.value));
const moreResults = computed(() => props.results.length > visibleResults.value.length);

function focus() {
  input.value?.focus();
}
defineExpose({ focus });

function select(result: SettingsSearchResult) {
  index.value = -1;
  emit('select', result);
}

function clear() {
  query.value = '';
  focus();
}

async function onKeydown(event: KeyboardEvent) {
  const count = visibleResults.value.length;
  if (event.isComposing || !hasQuery.value || !count) return;

  if (event.key === 'Enter') {
    event.preventDefault();
    const result = visibleResults.value[Math.max(0, index.value)];
    if (result) select(result);
    return;
  }
  if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return;
  event.preventDefault();
  if (event.key === 'ArrowDown') {
    index.value = (index.value + 1) % count;
  } else {
    index.value = index.value <= 0 ? count - 1 : index.value - 1;
  }
  await nextTick();
  list.value?.children[index.value]?.scrollIntoView({ block: 'nearest' });
}

watch(query, () => {
  limit.value = 20;
  index.value = -1;
});
watch(
  () => props.results,
  () => {
    index.value = -1;
  }
);
</script>

<template>
  <div class="mx-auto w-full max-w-xl">
    <div class="settings-search-main">
      <div class="relative">
        <PhMagnifyingGlass
          :size="17"
          class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-text-secondary"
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
          :aria-activedescendant="hasQuery && index >= 0 ? listId + '-' + index : undefined"
          :aria-label="t('setting.search.placeholder')"
          :placeholder="t('setting.search.promptPlaceholder')"
          class="min-h-[var(--ui-control-height)] w-full rounded-md border border-border bg-bg-primary py-1 pr-9 pl-9 text-sm text-text-primary outline-none transition-[border-color,box-shadow] focus:border-accent focus:ring-2 focus:ring-accent/15"
          @keydown="onKeydown"
        />
        <button
          v-if="query"
          type="button"
          class="absolute right-2 top-1/2 -translate-y-1/2 rounded p-1 text-text-secondary hover:bg-bg-tertiary hover:text-text-primary"
          :aria-label="t('setting.search.clear')"
          :title="t('setting.search.clear')"
          @click="clear"
        >
          <PhX :size="19" />
        </button>
      </div>

      <div
        v-if="hasQuery"
        class="mt-2 rounded-lg border border-border bg-bg-primary"
        :aria-busy="searching || undefined"
      >
        <ul
          v-if="visibleResults.length"
          :id="listId"
          ref="list"
          class="m-0 list-none p-1"
          role="listbox"
        >
          <li
            v-for="(result, resultIndex) in visibleResults"
            :id="listId + '-' + resultIndex"
            :key="result.id"
            role="option"
            :aria-selected="index === resultIndex"
            @mouseenter="index = resultIndex"
          >
            <button
              type="button"
              tabindex="-1"
              :class="index === resultIndex ? 'bg-bg-tertiary' : 'hover:bg-bg-secondary'"
              class="flex min-h-9 w-full items-center gap-2 rounded-md px-3 py-1 text-left transition-colors"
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
              <PhArrowRight :size="15" class="shrink-0 text-text-secondary" />
            </button>
          </li>
        </ul>
        <p v-else role="status" class="m-0 px-3 py-2 text-sm text-text-secondary">
          {{ t(searching ? 'setting.search.matchingIntent' : 'setting.search.noResults') }}
        </p>

        <button
          v-if="moreResults"
          type="button"
          class="w-full border-t border-border px-3 py-1.5 text-sm font-medium text-accent hover:bg-bg-secondary"
          @click="limit += 20"
        >
          {{ t('setting.search.showMore') }}
        </button>
      </div>

      <div v-else class="mt-3 space-y-3">
        <SettingGroup v-for="group in suggestionGroups" :key="group.kind" :title="group.label">
          <div class="divide-y divide-border">
            <button
              v-for="suggestion in group.items"
              :key="suggestion.id"
              type="button"
              class="group flex min-h-9 w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-sm text-text-primary transition-colors hover:bg-bg-secondary focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-accent"
              @click="
                emit(
                  'suggest',
                  suggestion.id,
                  group.kind === 'question' ? suggestion.title : undefined
                )
              "
            >
              <span
                class="flex size-5 shrink-0 items-center justify-center text-text-secondary"
              >
                <component :is="suggestion.icon" :size="15" aria-hidden="true" />
              </span>
              <span class="min-w-0 flex-1 break-words leading-5">
                <span class="block">{{ suggestion.title }}</span>
                <span v-if="suggestion.subtitle" class="block text-xs text-text-secondary">
                  {{ suggestion.subtitle }}
                </span>
              </span>
              <PhArrowRight
                :size="14"
                aria-hidden="true"
                class="shrink-0 text-text-secondary group-hover:text-accent"
              />
            </button>
          </div>
        </SettingGroup>
      </div>
    </div>
  </div>
</template>
