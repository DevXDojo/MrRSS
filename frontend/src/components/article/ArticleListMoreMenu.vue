<script setup lang="ts">
import { ref, nextTick, useId, onMounted, onBeforeUnmount } from 'vue';
import { useI18n } from 'vue-i18n';
import {
  PhDotsThree,
  PhFunnel,
  PhCaretRight,
  PhSortAscending,
  PhSortDescending,
  PhSparkle,
  PhCheckSquare,
} from '@phosphor-icons/vue';
import type { ArticleSortOrder } from '@/stores/app';
import type { ArticleGroupBy } from '@/utils/articleGrouping';

defineProps<{
  sortOrder: ArticleSortOrder;
  groupBy: ArticleGroupBy;
  filterCount: number;
  reportDisabled?: boolean;
  selectionDisabled?: boolean;
  selectionActive?: boolean;
}>();
const emit = defineEmits<{
  sort: [value: ArticleSortOrder];
  group: [value: ArticleGroupBy];
  filter: [];
  report: [];
  select: [keyboard: boolean];
}>();
const { t } = useI18n();
const id = useId();
const open = ref(false);
const trigger = ref<HTMLButtonElement | null>(null);
const panel = ref<HTMLElement | null>(null);
const position = ref({ left: '0px', top: '0px', maxHeight: 'none' });
const orders: ArticleSortOrder[] = ['newest', 'oldest'];
const modes: ArticleGroupBy[] = ['none', 'date', 'feed'];

function close(restoreFocus = false) {
  open.value = false;
  if (restoreFocus) trigger.value?.focus();
}

defineExpose({ focusTrigger: () => trigger.value?.focus({ preventScroll: true }) });

function contains(target: EventTarget | null) {
  return (
    target instanceof Node && (trigger.value?.contains(target) || panel.value?.contains(target))
  );
}

function outside(event: Event) {
  if (open.value && !contains(event.target)) close();
}

function placePanel() {
  if (!trigger.value || !panel.value) return;
  const anchor = trigger.value.getBoundingClientRect();
  const height = panel.value.getBoundingClientRect().height;
  const margin = 8;
  const gap = 6;
  const below = window.innerHeight - anchor.bottom - gap - margin;
  const above = anchor.top - gap - margin;
  const useAbove = height > below && above > below;
  position.value = {
    left: `${Math.max(margin, Math.min(anchor.right - panel.value.offsetWidth, window.innerWidth - panel.value.offsetWidth - margin))}px`,
    top: `${Math.max(margin, useAbove ? anchor.top - gap - Math.min(height, above) : anchor.bottom + gap)}px`,
    maxHeight: `${Math.max(0, useAbove ? above : below)}px`,
  };
}

async function show(keyboard = false) {
  open.value = true;
  await nextTick();
  if (!open.value) return;
  placePanel();
  const target = keyboard ? panel.value?.querySelector<HTMLInputElement>('input:checked') : null;
  (target ?? panel.value)?.focus({ preventScroll: true });
}

function viewportChanged(event: Event) {
  // Article reloads may scroll the list; only dismiss if the anchor itself moves.
  const target = event.target;
  if (
    open.value &&
    (target === window ||
      target === document ||
      (target instanceof Element && trigger.value && target.contains(trigger.value)))
  )
    close();
}

onMounted(() => {
  document.addEventListener('pointerdown', outside);
  document.addEventListener('focusin', outside);
  document.addEventListener('scroll', viewportChanged, true);
  window.addEventListener('resize', viewportChanged);
});
onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', outside);
  document.removeEventListener('focusin', outside);
  document.removeEventListener('scroll', viewportChanged, true);
  window.removeEventListener('resize', viewportChanged);
});
</script>

<template>
  <div @keydown.esc.stop.prevent="close(true)" @keydown.enter.stop @keydown.space.stop>
    <button
      ref="trigger"
      type="button"
      class="more-trigger overlay-icon-button"
      :class="{ 'is-active': open || filterCount }"
      :title="t('article.list.more')"
      :aria-label="t('article.list.more')"
      :aria-expanded="open"
      :aria-controls="open ? id : undefined"
      aria-haspopup="dialog"
      @click="open ? close() : show($event.detail === 0)"
      @keydown.down.prevent="show(true)"
    >
      <PhDotsThree :size="18" class="sm:h-5 sm:w-5" weight="bold" />
    </button>
    <Teleport to="body">
      <div
        v-if="open"
        :id="id"
        ref="panel"
        role="dialog"
        tabindex="-1"
        :aria-labelledby="`${id}-title`"
        class="overlay-popover fixed z-50 w-72 max-w-[calc(100vw-1rem)] overflow-x-hidden overflow-y-auto overscroll-contain"
        :style="position"
        @keydown.esc.stop.prevent="close(true)"
        @keydown.enter.stop
        @keydown.space.stop
      >
        <div
          class="overlay-heading overlay-heading--soft flex flex-wrap items-center justify-between gap-x-2 px-3 py-2.5"
        >
          <span :id="`${id}-title`" class="text-sm font-semibold">{{
            t('article.list.options')
          }}</span>
        </div>
        <div class="space-y-2 px-3 pb-2">
          <fieldset class="min-w-0">
            <legend class="mb-1 text-xs font-medium text-text-secondary">
              {{ t('article.list.sorting.label') }}
            </legend>
            <div class="more-choices">
              <label v-for="order in orders" :key="order" class="relative min-w-0 cursor-pointer">
                <input
                  type="radio"
                  :name="`${id}-sort`"
                  :value="order"
                  :checked="sortOrder === order"
                  class="peer sr-only"
                  @change="emit('sort', order)"
                />
                <span class="more-choice">
                  <component
                    :is="order === 'newest' ? PhSortDescending : PhSortAscending"
                    :size="16"
                    aria-hidden="true"
                  />
                  {{ t(`article.list.sorting.${order}`) }}
                </span>
              </label>
            </div>
          </fieldset>
          <fieldset class="min-w-0">
            <legend class="mb-1 text-xs font-medium text-text-secondary">
              {{ t('article.list.grouping.label') }}
            </legend>
            <div class="more-choices">
              <label v-for="mode in modes" :key="mode" class="relative min-w-0 cursor-pointer">
                <input
                  type="radio"
                  :name="`${id}-group`"
                  :value="mode"
                  :checked="groupBy === mode"
                  class="peer sr-only"
                  @change="emit('group', mode)"
                />
                <span class="more-choice">
                  {{ t(`article.list.grouping.${mode}`) }}
                </span>
              </label>
            </div>
          </fieldset>
          <p class="text-xs text-text-secondary">{{ t('article.list.appliesImmediately') }}</p>
        </div>
        <div class="overlay-divider border-t p-1.5">
          <button
            type="button"
            class="overlay-menu-item"
            @click="
              close(true);
              emit('filter');
            "
          >
            <PhFunnel :size="16" :class="filterCount ? 'text-accent' : 'text-text-secondary'" />
            <span class="flex-1">{{ t('modal.filter.filter') }}</span>
            <span v-if="filterCount" class="text-xs font-medium tabular-nums text-accent">{{
              filterCount
            }}</span>
            <PhCaretRight :size="14" class="text-text-secondary" />
          </button>
          <button
            type="button"
            class="overlay-menu-item"
            :disabled="selectionDisabled && !selectionActive"
            @click="
              close(true);
              emit('select', $event.detail === 0);
            "
          >
            <PhCheckSquare
              :size="16"
              :weight="selectionActive ? 'fill' : 'regular'"
              :class="selectionActive ? 'text-accent' : 'text-text-secondary'"
            />
            <span class="flex-1">{{
              t(
                selectionActive
                  ? 'article.action.exitArticleSelection'
                  : 'article.action.selectArticles'
              )
            }}</span>
          </button>
          <button
            type="button"
            class="overlay-menu-item"
            :disabled="reportDisabled"
            @click="
              close(true);
              emit('report');
            "
          >
            <PhSparkle :size="16" class="text-accent" />
            <span class="flex-1">{{ t('article.report.title') }}</span>
            <PhCaretRight :size="14" class="text-text-secondary" />
          </button>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.more-trigger {
  inline-size: 1.75rem;
  min-block-size: 1.75rem;
}
.more-trigger.is-active {
  background: var(--overlay-hover);
  color: var(--accent-color);
}
.more-choices {
  display: flex;
  flex-wrap: wrap;
  gap: 0.15rem 0.5rem;
  border-bottom: 1px solid var(--overlay-line);
}
.more-choice {
  display: flex;
  align-items: center;
  gap: 0.25rem;
  min-height: 2rem;
  margin-bottom: -1px;
  padding: 0.2rem 0.125rem;
  border-bottom: 2px solid transparent;
  color: var(--text-secondary);
  font-size: 0.8125rem;
}
.more-choice:hover,
.peer:checked + .more-choice {
  color: var(--accent-color);
}
.peer:checked + .more-choice {
  border-color: var(--accent-color);
  font-weight: 600;
}
.peer:focus-visible + .more-choice {
  border-radius: 0.2rem;
  outline: 1px solid var(--accent-color);
  outline-offset: -1px;
}
@media (pointer: coarse) {
  .more-choice {
    min-height: 2.75rem;
  }
}
</style>
