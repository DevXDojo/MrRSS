<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, shallowRef, useId, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhCalendar, PhCaretLeft, PhCaretRight } from '@phosphor-icons/vue';
import { useSettings } from '@/composables/core/useSettings';
import { formatCalendarDate } from '@/utils/date';
import PickerLayer from './PickerLayer.vue';

const sheet = ref(false);
const props = withDefaults(
  defineProps<{
    modelValue?: string;
    min?: string;
    max?: string;
    disabled?: boolean;
    placeholder?: string;
    ariaLabel?: string;
  }>(),
  {
    modelValue: '',
    min: '',
    max: '',
    disabled: false,
    placeholder: '',
    ariaLabel: '',
  }
);

const emit = defineEmits<{
  'update:modelValue': [value: string];
  change: [value: string];
}>();

const { t, locale } = useI18n();
const { settings } = useSettings();

const PANEL_WIDTH = 272;
const PANEL_HEIGHT = 300;
const PANEL_MARGIN = 6;

const rootRef = ref<HTMLElement>();
const inputRef = ref<HTMLInputElement>();
const triggerRef = ref<HTMLButtonElement>();
const panelRef = ref<HTMLElement>();
const panelId = useId();
const panelTarget = shallowRef<HTMLElement | string>('body');
const isOpen = ref(false);
const isEditing = ref(false);
const panelStyle = ref<Record<string, string>>({
  position: 'fixed',
  top: '0px',
  left: '0px',
  width: `${PANEL_WIDTH}px`,
  zIndex: '70',
});

const localeTag = computed(() => String(locale.value || 'en-US'));
const dateFormat = computed(() => String(settings.value?.date_format || 'locale'));

type DateField = 'year' | 'month' | 'day';

function pad(value: number): string {
  return String(value).padStart(2, '0');
}

function toIso(date: Date): string {
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

function parseIso(value: string): Date | null {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value || '');
  if (!match) return null;
  const date = new Date(Number(match[1]), Number(match[2]) - 1, Number(match[3]));
  return Number.isNaN(date.getTime()) ? null : date;
}

function formatIso(value: string): string {
  const date = parseIso(value);
  return date ? formatCalendarDate(date, localeTag.value, dateFormat.value) : '';
}

const valueDate = computed(() => parseIso(props.modelValue));
const displayValue = computed(() => formatIso(props.modelValue));

function outOfRange(iso: string): boolean {
  if (!iso) return false;
  if (props.min && iso < props.min) return true;
  if (props.max && iso > props.max) return true;
  return false;
}

// ---- Text input (typed dates follow the same i18n format as the display) ----

const text = ref(displayValue.value);

watch(
  displayValue,
  (value) => {
    if (!isEditing.value) text.value = value;
  },
  { immediate: true }
);

// Derive the field order of the active format from a sample date, so typed input
// is parsed with the same order the user sees (e.g. 10/31/2026 vs 2026/10/31).
const formatTokens = computed(() => {
  const sample = formatCalendarDate(new Date(2001, 10, 22), localeTag.value, dateFormat.value);
  const roles: DateField[] = [];
  let pattern = '';
  for (const chunk of sample.match(/\d+|\D+/g) || []) {
    if (/^\d+$/.test(chunk)) {
      if (chunk.length === 4) {
        roles.push('year');
        pattern += '(\\d{4})';
      } else if (chunk === '11') {
        roles.push('month');
        pattern += '(\\d{1,2})';
      } else {
        roles.push('day');
        pattern += '(\\d{1,2})';
      }
    } else {
      pattern += chunk.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    }
  }
  return { pattern, roles };
});

function parseText(value: string): Date | null {
  const { pattern, roles } = formatTokens.value;
  const match = new RegExp(`^\\s*${pattern}\\s*$`).exec(value.trim());
  if (!match) return null;
  const fields: Record<string, number> = {};
  roles.forEach((role, index) => {
    fields[role] = Number(match[index + 1]);
  });
  const date = new Date(fields.year, fields.month - 1, fields.day);
  if (
    date.getFullYear() !== fields.year ||
    date.getMonth() !== fields.month - 1 ||
    date.getDate() !== fields.day
  ) {
    return null;
  }
  return date;
}

function commit(nextIso?: string): void {
  if (nextIso === undefined && !isEditing.value) return;
  isEditing.value = false;

  let iso: string;
  if (nextIso !== undefined) {
    iso = nextIso;
  } else {
    const raw = text.value.trim();
    if (!raw) {
      iso = '';
    } else {
      const parsed = parseText(raw);
      if (!parsed) {
        window.showToast?.(t('common.datePicker.invalid'), 'warning');
        text.value = displayValue.value;
        return;
      }
      iso = toIso(parsed);
    }
  }

  if (iso && outOfRange(iso)) {
    window.showToast?.(t('common.datePicker.invalid'), 'warning');
    text.value = displayValue.value;
    return;
  }

  text.value = formatIso(iso);
  if (iso !== (props.modelValue || '')) {
    emit('update:modelValue', iso);
    emit('change', iso);
  }
}

function onInput(event: Event): void {
  isEditing.value = true;
  text.value = (event.target as HTMLInputElement).value;
}

function onBlur(): void {
  commit();
}

function cancelEdit(): void {
  isEditing.value = false;
  text.value = displayValue.value;
  close();
}

// ---- Calendar panel ----

const todayIso = ref(toIso(new Date()));
const viewYear = ref(new Date().getFullYear());
const viewMonth = ref(new Date().getMonth());

function syncView(): void {
  const date = valueDate.value || new Date();
  viewYear.value = date.getFullYear();
  viewMonth.value = date.getMonth();
}

function updatePosition(): void {
  const element = inputRef.value;
  if (!element) return;
  const rect = element.getBoundingClientRect();
  const width = Math.min(PANEL_WIDTH, window.innerWidth - 16);
  const left = Math.max(8, Math.min(rect.left, window.innerWidth - width - 8));
  const below = window.innerHeight - rect.bottom - PANEL_MARGIN - 8;
  const above = rect.top - PANEL_MARGIN - 8;
  const opensUp = below < PANEL_HEIGHT && above > below;
  const maxHeight = Math.max(0, opensUp ? above : below);
  panelStyle.value = {
    position: 'fixed',
    ...(opensUp
      ? { bottom: `${window.innerHeight - rect.top + PANEL_MARGIN}px` }
      : { top: `${rect.bottom + PANEL_MARGIN}px` }),
    left: `${left}px`,
    width: `${width}px`,
    maxHeight: `${maxHeight}px`,
    zIndex: '70',
  };
}

function addListeners(): void {
  document.addEventListener('pointerdown', onPointerDown, true);
  window.addEventListener('resize', updatePosition);
  window.addEventListener('scroll', updatePosition, true);
}

function removeListeners(): void {
  document.removeEventListener('pointerdown', onPointerDown, true);
  window.removeEventListener('resize', updatePosition);
  window.removeEventListener('scroll', updatePosition, true);
}

function windowWidthIsSmall() {
  return window.innerWidth < 768;
}

function open(): void {
  if (props.disabled || isOpen.value) return;
  todayIso.value = toIso(new Date());
  syncView();
  panelTarget.value = rootRef.value?.closest<HTMLElement>('[data-modal-open="true"]') ?? 'body';
  sheet.value = windowWidthIsSmall();
  isOpen.value = true;
  if (sheet.value) return;
  updatePosition();
  addListeners();
}

function focusDay(): void {
  void nextTick(() => {
    const panel = panelRef.value;
    const choice = panel?.querySelector<HTMLElement>('.is-selected:not(:disabled)') ??
      panel?.querySelector<HTMLElement>('.is-today:not(:disabled)') ??
      panel?.querySelector<HTMLElement>('.date-picker-day:not(:disabled)');
    choice?.focus({ preventScroll: true });
  });
}

function close(): void {
  if (!isOpen.value) return;
  isOpen.value = false;
  removeListeners();
}

function toggle(event: MouseEvent): void {
  if (isOpen.value) {
    // Keep whatever the user typed before closing the panel
    commit();
    close();
    return;
  }
  open();
  if (sheet.value || event.detail === 0) focusDay();
}

function onPointerDown(event: PointerEvent): void {
  const target = event.target as Node;
  if (rootRef.value?.contains(target) || panelRef.value?.contains(target)) return;
  commit();
  close();
}

function onKeydown(event: KeyboardEvent): void {
  if (event.isComposing) return;
  const target = event.target;
  if (!(target instanceof Node)) return;
  const inPanel = panelRef.value?.contains(target);
  if (event.key === 'Escape') {
    if (!isOpen.value && !isEditing.value) return;
    event.preventDefault();
    event.stopPropagation();
    cancelEdit();
    if (inPanel) triggerRef.value?.focus({ preventScroll: true });
    return;
  }
  if (event.key === 'ArrowDown' && target === triggerRef.value && !props.disabled) {
    event.preventDefault();
    open();
    focusDay();
    return;
  }
  if (!isOpen.value || target === inputRef.value) return;
  if (event.key === 'ArrowLeft') {
    event.preventDefault();
    changeMonth(-1);
  } else if (event.key === 'ArrowRight') {
    event.preventDefault();
    changeMonth(1);
  }
}

function changeMonth(delta: number): void {
  const next = new Date(viewYear.value, viewMonth.value + delta, 1);
  viewYear.value = next.getFullYear();
  viewMonth.value = next.getMonth();
}

function selectDate(iso: string): void {
  if (outOfRange(iso)) return;
  commit(iso);
  close();
  triggerRef.value?.focus({ preventScroll: true });
}

function selectToday(): void {
  selectDate(todayIso.value);
}

function clear(): void {
  commit('');
  close();
  triggerRef.value?.focus({ preventScroll: true });
}

const weekStart = computed(() => {
  try {
    const info = (
      new Intl.Locale(localeTag.value) as unknown as { weekInfo?: { firstDay?: number } }
    ).weekInfo;
    return typeof info?.firstDay === 'number' ? info.firstDay : 7;
  } catch {
    return 7;
  }
});

const weekdayLabels = computed(() => {
  const formatter = new Intl.DateTimeFormat(localeTag.value, { weekday: 'short' });
  // 2024-01-01 is a Monday, so this walks the local first day of week.
  return Array.from({ length: 7 }, (_, index) =>
    formatter.format(new Date(2024, 0, 1 + ((weekStart.value - 1 + index) % 7)))
  );
});

const monthLabel = computed(() =>
  new Intl.DateTimeFormat(localeTag.value, { month: 'long', year: 'numeric' }).format(
    new Date(viewYear.value, viewMonth.value, 1)
  )
);

const cells = computed(() => {
  const first = new Date(viewYear.value, viewMonth.value, 1);
  const offset = (first.getDay() - (weekStart.value % 7) + 7) % 7;
  const start = new Date(viewYear.value, viewMonth.value, 1 - offset);
  return Array.from({ length: 42 }, (_, index) => {
    const date = new Date(start.getFullYear(), start.getMonth(), start.getDate() + index);
    const iso = toIso(date);
    return {
      iso,
      day: date.getDate(),
      inMonth: date.getMonth() === viewMonth.value,
      isToday: iso === todayIso.value,
      isSelected: iso === (props.modelValue || ''),
      disabled: outOfRange(iso),
    };
  });
});

onBeforeUnmount(removeListeners);
</script>

<template>
  <div ref="rootRef" class="date-picker" @keydown="onKeydown">
    <input
      ref="inputRef"
      class="date-picker-input input-field w-full pr-9 text-xs"
      type="text"
      autocomplete="off"
      spellcheck="false"
      :value="text"
      :placeholder="placeholder || t('common.datePicker.placeholder')"
      :disabled="disabled"
      :aria-label="ariaLabel || placeholder || t('common.datePicker.placeholder')"
      @input="onInput"
      @click="open"
      @pointerdown="windowWidthIsSmall() && $event.preventDefault()"
      @blur="onBlur"
      @keydown.enter.prevent="commit()"
    />
    <button
      ref="triggerRef"
      type="button"
      class="date-picker-trigger"
      :disabled="disabled"
      :aria-label="t('common.datePicker.open')"
      :aria-expanded="isOpen"
      :aria-controls="isOpen ? panelId : undefined"
      @click.stop="toggle"
    >
      <PhCalendar :size="16" :weight="isOpen ? 'fill' : 'regular'" />
    </button>

    <PickerLayer
      v-if="isOpen"
      :target="panelTarget"
      :sheet="sheet"
      :title="ariaLabel || t('common.datePicker.open')"
      @close="close"
    >
      <div :id="panelId" ref="panelRef" class="overlay-popover date-picker-panel" :style="sheet ? undefined : panelStyle" @keydown="onKeydown">
        <div class="date-picker-header">
          <button
            type="button"
            class="date-picker-nav"
            :aria-label="t('common.datePicker.previousMonth')"
            @click="changeMonth(-1)"
          >
            <PhCaretLeft :size="14" />
          </button>
          <span class="date-picker-title">{{ monthLabel }}</span>
          <button
            type="button"
            class="date-picker-nav"
            :aria-label="t('common.datePicker.nextMonth')"
            @click="changeMonth(1)"
          >
            <PhCaretRight :size="14" />
          </button>
        </div>

        <div class="date-picker-weekdays">
          <span v-for="(label, index) in weekdayLabels" :key="index">{{ label }}</span>
        </div>

        <div class="date-picker-grid">
          <button
            v-for="cell in cells"
            :key="cell.iso"
            :aria-current="cell.isToday ? 'date' : undefined"
            :aria-pressed="cell.isSelected"
            :aria-label="formatIso(cell.iso)"
            type="button"
            class="date-picker-day"
            :class="{
              'is-outside': !cell.inMonth,
              'is-today': cell.isToday,
              'is-selected': cell.isSelected,
            }"
            :disabled="cell.disabled"
            @click="selectDate(cell.iso)"
          >
            {{ cell.day }}
          </button>
        </div>

        <div class="date-picker-footer">
          <button type="button" class="date-picker-action" :disabled="outOfRange(todayIso)" @click="selectToday">
            {{ t('common.datePicker.today') }}
          </button>
          <button
            type="button"
            class="date-picker-action"
            :disabled="!props.modelValue"
            @click="clear"
          >
            {{ t('common.datePicker.clear') }}
          </button>
        </div>
      </div>
    </PickerLayer>
  </div>
</template>

<style scoped>
@reference "../../style.css";
.date-picker {
  @apply relative w-full;
}

.date-picker-trigger {
  @apply absolute right-1 top-1/2 -translate-y-1/2 flex items-center justify-center w-7 h-7 rounded border-0 bg-transparent text-text-secondary cursor-pointer transition-colors;
  @apply hover:text-accent;
}

.date-picker-trigger[aria-expanded='true'] {
  color: var(--ui-accent-text);
}

.date-picker-trigger:disabled {
  @apply opacity-50 cursor-not-allowed;
}

.date-picker-panel {
  @apply flex flex-col gap-1.5 overflow-y-auto overscroll-contain p-2;
}

.date-picker-header {
  @apply flex items-center justify-between gap-1;
}

.date-picker-title {
  @apply text-sm font-semibold text-text-primary tabular-nums;
}

.date-picker-nav {
  @apply flex items-center justify-center w-6 h-6 border border-transparent rounded bg-transparent text-text-secondary cursor-pointer transition-colors;
  @apply hover:bg-bg-tertiary hover:text-text-primary;
}

.date-picker-weekdays {
  @apply grid grid-cols-7 text-[0.6875rem] font-medium text-text-secondary text-center;
}

.date-picker-grid {
  @apply grid grid-cols-7 gap-0.5;
}

.date-picker-day {
  @apply flex items-center justify-center h-7 border-0 rounded bg-transparent text-xs tabular-nums text-text-primary cursor-pointer transition-colors;
  @apply hover:bg-bg-tertiary;
}

.date-picker-day.is-outside {
  @apply text-text-tertiary;
}

.date-picker-day {
  position: relative;
  border-radius: 50%;
  justify-self: center;
  width: min(100%, 1.75rem);
}

.date-picker-day.is-today {
  color: var(--ui-accent-text);
  font-weight: 600;
}

.date-picker-day.is-today::after {
  content: '';
  position: absolute;
  bottom: 0.125rem;
  width: 0.1875rem;
  height: 0.1875rem;
  border-radius: 50%;
  background-color: currentColor;
}

.date-picker-day.is-selected {
  background-color: var(--ui-strong-fill);
  color: white;
  box-shadow: none;
  font-weight: 600;
}

.date-picker-day.is-selected:hover {
  background-color: var(--accent-fill-hover);
}

.date-picker-day:disabled {
  @apply opacity-40 cursor-not-allowed hover:bg-transparent;
}

.date-picker-footer {
  @apply flex items-center justify-between border-t border-border pt-1.5;
}

.date-picker-action {
  @apply px-1 py-0.5 border-0 rounded bg-transparent text-xs font-medium cursor-pointer transition-colors;
  color: var(--accent-color);
}

.date-picker-action:hover {
  background-color: color-mix(in srgb, var(--accent-color) 10%, transparent);
}

.date-picker-action:disabled {
  @apply opacity-40 cursor-not-allowed;
  background-color: transparent;
}
@media (width < 768px) {
  .date-picker-day { width: min(100%, 44px); height: 44px; font-size: 0.875rem; }
  .date-picker-trigger, .date-picker-nav, .date-picker-action { width: auto; min-width: 44px; height: 44px; }
  .date-picker-input { padding-right: 48px; }
}
</style>
