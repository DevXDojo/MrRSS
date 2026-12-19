<script setup lang="ts">
import { ref, nextTick, useId, onMounted, onBeforeUnmount } from 'vue';
import { useI18n } from 'vue-i18n';
import { useModalClose } from '@/composables/ui/useModalClose';
import {
  PhDotsThree,
  PhFunnel,
  PhCaretRight,
  PhSortAscending,
  PhSortDescending,
  PhSparkle,
  PhCheckSquare,
  PhCheckCircle,
  PhCircle,
  PhArrowClockwise,
  PhTrash,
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
  mobile?: boolean;
  canClear?: boolean;
  canFilterUnread?: boolean;
  unreadOnly?: boolean;
  markDisabled?: boolean;
}>();
const emit = defineEmits<{
  sort: [value: ArticleSortOrder];
  group: [value: ArticleGroupBy];
  filter: [];
  report: [];
  select: [keyboard: boolean];
  mark: [];
  clear: [];
  refresh: [];
  unread: [];
}>();
const { t } = useI18n();
const id = useId();
const open = ref(false);
const { zIndex } = useModalClose(() => close(true), undefined, () => open.value);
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
      class="more-trigger toolbar-button"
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
        class="list-options-backdrop overlay-scrim fixed inset-0"
        :style="{ zIndex }"
        aria-hidden="true"
        @pointerdown.stop
        @click="close(true)"
      ></div>
      <div
        v-if="open"
        :id="id"
        ref="panel"
        role="dialog"
        tabindex="-1"
        :aria-labelledby="`${id}-title`"
        class="list-options overlay-popover fixed w-72 max-w-[calc(100vw-1rem)] overflow-x-hidden overflow-y-auto overscroll-contain"
        :style="{ ...position, zIndex }"
        @keydown.esc.stop.prevent="close(true)"
        @keydown.enter.stop
        @keydown.space.stop
      >
        <div
          class="overlay-heading flex flex-wrap items-center justify-between gap-x-2 px-3 py-2.5"
        >
          <span :id="`${id}-title`" class="text-sm font-semibold">{{
            t('article.list.options')
          }}</span>
        </div>
        <div class="space-y-2 px-3 pb-2">
          <fieldset class="min-w-0">
            <legend class="mb-1 text-xs font-semibold text-[var(--ui-muted)]">
              {{ t('article.list.sorting.label') }}
            </legend>
            <div class="more-choices ui-segments">
              <label v-for="order in orders" :key="order" class="relative min-w-0 cursor-pointer">
                <input
                  type="radio"
                  :name="`${id}-sort`"
                  :value="order"
                  :checked="sortOrder === order"
                  class="peer sr-only"
                  @change="emit('sort', order)"
                />
                <span class="more-choice ui-segment">
                  <component
                    :is="order === 'newest' ? PhSortDescending : PhSortAscending"
                    :weight="sortOrder === order ? 'bold' : 'regular'"
                    :size="16"
                    aria-hidden="true"
                  />
                  {{ t(`article.list.sorting.${order}`) }}
                </span>
              </label>
            </div>
          </fieldset>
          <fieldset class="min-w-0">
            <legend class="mb-1 text-xs font-semibold text-[var(--ui-muted)]">
              {{ t('article.list.grouping.label') }}
            </legend>
            <div class="more-choices ui-segments">
              <label v-for="mode in modes" :key="mode" class="relative min-w-0 cursor-pointer">
                <input
                  type="radio"
                  :name="`${id}-group`"
                  :value="mode"
                  :checked="groupBy === mode"
                  class="peer sr-only"
                  @change="emit('group', mode)"
                />
                <span class="more-choice ui-segment">
                  {{ t(`article.list.grouping.${mode}`) }}
                </span>
              </label>
            </div>
          </fieldset>
          <p class="text-xs text-text-secondary">{{ t('article.list.appliesImmediately') }}</p>
        </div>
        <div class="overlay-divider border-t p-1.5">
          <template v-if="mobile">
            <button v-if="canFilterUnread" type="button" class="overlay-menu-item" :aria-pressed="unreadOnly" @click="close(true); emit('unread')">
              <PhCircle :size="17" :weight="unreadOnly ? 'fill' : 'regular'" />
              {{ t(unreadOnly ? 'setting.reading.showAllArticles' : 'setting.reading.showOnlyUnread') }}
            </button>
            <button type="button" class="overlay-menu-item" @click="close(true); emit('refresh')">
              <PhArrowClockwise :size="17" /> {{ t('article.action.refresh') }}
            </button>
            <button type="button" class="overlay-menu-item" :disabled="markDisabled" @click="close(true); emit('mark')">
              <PhCheckCircle :size="17" /> {{ t('article.action.markAllRead') }}
            </button>
            <button v-if="canClear" type="button" class="overlay-menu-item is-danger" @click="close(true); emit('clear')">
              <PhTrash :size="17" /> {{ t('common.clearReadLater') }}
            </button>
          </template>
          <button
            type="button"
            class="overlay-menu-item"
            @click="
              close(true);
              emit('filter');
            "
          >
            <PhFunnel
              :size="16"
              :weight="filterCount ? 'fill' : 'regular'"
              :class="filterCount ? 'text-accent' : 'text-text-secondary'"
            />
            <span class="flex-1">{{ t('modal.filter.filter') }}</span>
            <span
              v-if="filterCount"
              class="px-1 text-xs font-semibold tabular-nums text-[var(--ui-accent-text)]"
              >{{ filterCount }}</span
            >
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
            <PhSparkle weight="duotone" :size="16" class="text-accent" />
            <span class="flex-1">{{ t('article.report.title') }}</span>
            <PhCaretRight :size="14" class="text-text-secondary" />
          </button>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.list-options-backdrop {
  display: none;
}

.more-choices {
  --ui-control-height: 1.875rem;
}

.more-choices label {
  flex: 1 1 auto;
}

.more-choice {
  height: 100%;
  padding-inline: 0.25rem;
  font-size: 0.8125rem;
}

@media (width < 768px), (pointer: coarse) {
  .list-options-backdrop {
    display: block;
  }

  .list-options {
    top: auto !important;
    left: 50% !important;
    bottom: 0;
    translate: -50% 0;
    width: 100%;
    max-width: 32rem;
    max-height: 82dvh !important;
    padding: 0.5rem 0.5rem calc(0.5rem + env(safe-area-inset-bottom));
    border-radius: var(--overlay-dialog-radius) var(--overlay-dialog-radius) 0 0;
  }

  .more-choices {
    --ui-control-height: 44px;
  }

  .overlay-menu-item {
    min-height: 48px;
  }
}
</style>
