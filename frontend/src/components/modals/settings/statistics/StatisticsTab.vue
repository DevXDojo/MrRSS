<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, computed, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhArrowCounterClockwise, PhCaretLeft, PhCaretRight } from '@phosphor-icons/vue';
import { ButtonControl } from '@/components/settings';
import BaseSelect from '@/components/common/BaseSelect.vue';
import BaseDatePicker from '@/components/common/BaseDatePicker.vue';
import { formatCalendarDate } from '@/utils/date';
import ReadingTrend from './ReadingTrend.vue';

const { t, n } = useI18n();

type Period = 'week' | 'month' | 'year' | 'all' | 'custom';

interface StatSummary {
  period: Period;
  start_date: string;
  end_date: string;
  totals: Record<string, number>;
  daily_data?: Record<string, Record<string, number>>;
  can_navigate: boolean;
  has_previous: boolean;
  has_next: boolean;
  display_label: string;
}

const selectedPeriod = ref<Period>('week');
const currentOffset = ref(0);
const loading = ref(false);
const failed = ref(false);
const stats = ref<StatSummary>();
const isResetting = ref(false);

// Separate state for the select dropdown to preserve value when switching away
const selectedInterval = ref<Period>('week');

// Watch for period changes and sync the interval select
watch(
  () => selectedPeriod.value,
  (newPeriod) => {
    if (['week', 'month', 'year'].includes(newPeriod)) {
      selectedInterval.value = newPeriod;
    }
  }
);

// Custom date range
const today = new Date();
const customEndDate = ref(formatCalendarDate(today, '', 'yyyy-mm-dd'));
const customStartDate = ref(`${customEndDate.value.slice(0, 7)}-01`);
const hasCustomRange = computed(() => Boolean(customStartDate.value && customEndDate.value));
let statisticsRequest: AbortController | undefined;

// All stat types to display (even if zero)
const allStatTypes = [
  'article_read',
  'article_view',
  'article_favorite',
  'feed_refresh',
  'ai_chat',
  'ai_summary',
] as const;

// Use computed for statLabels to avoid top-level t() calls
const statLabels = computed<Record<string, string>>(() => ({
  feed_refresh: t('modal.feed.refreshes'),
  article_read: t('setting.statistic.articlesRead'),
  article_view: t('setting.statistic.articlesViewed'),
  ai_chat: t('setting.statistic.aiChats'),
  ai_summary: t('setting.statistic.aiSummaries'),
  article_favorite: t('setting.statistic.articlesFavorited'),
}));

const intervalOptions = computed(() => [
  { value: 'week', label: t('setting.statistic.byWeek') },
  { value: 'month', label: t('setting.statistic.byMonth') },
  { value: 'year', label: t('setting.statistic.byYear') },
]);

// Whether the fixed-interval group is the active period
const isIntervalPeriod = computed(() => ['week', 'month', 'year'].includes(selectedPeriod.value));

const totalStats = computed(() => {
  const currentStats = stats.value;
  if (!currentStats?.totals) return [];

  return allStatTypes.map((key) => ({
    key,
    label: statLabels.value[key] || key,
    value: currentStats.totals[key] ?? 0,
  }));
});

const showCustomDatePickers = computed(() => selectedPeriod.value === 'custom');
const showNavigation = computed(
  () =>
    stats.value?.can_navigate &&
    (selectedPeriod.value === 'week' ||
      selectedPeriod.value === 'month' ||
      selectedPeriod.value === 'year')
);
const displayLabel = computed(() => stats.value?.display_label || '');

async function fetchStatistics() {
  statisticsRequest?.abort();
  if (selectedPeriod.value === 'custom' && !hasCustomRange.value) {
    loading.value = false;
    return;
  }
  const request = new AbortController();
  statisticsRequest = request;
  loading.value = true;
  failed.value = false;

  try {
    let url = `/api/statistics?period=${selectedPeriod.value}`;

    if (selectedPeriod.value !== 'custom' && selectedPeriod.value !== 'all') {
      url += `&offset=${currentOffset.value}`;
    } else if (selectedPeriod.value === 'custom' && customStartDate.value && customEndDate.value) {
      url += `&start_date=${customStartDate.value}&end_date=${customEndDate.value}`;
    }

    const response = await fetch(url, { signal: request.signal });
    if (!response.ok) throw new Error('Failed to fetch statistics');
    const result: StatSummary = await response.json();
    if (!request.signal.aborted) stats.value = result;
  } catch (e) {
    if (request.signal.aborted) return;
    failed.value = true;
    console.error('Error fetching statistics:', e);
  } finally {
    if (!request.signal.aborted) loading.value = false;
  }
}

function navigatePeriod(direction: number) {
  currentOffset.value += direction;
  fetchStatistics();
}

function setPeriod(period: Period) {
  selectedPeriod.value = period;
  currentOffset.value = 0;
  fetchStatistics();
}

function handleIntervalClick() {
  // If clicking the interval button but not on one of the interval modes,
  // switch to the interval that's currently selected in the dropdown
  if (!['week', 'month', 'year'].includes(selectedPeriod.value)) {
    setPeriod(selectedInterval.value);
  }
}

function onIntervalChange(value: string | number) {
  selectedInterval.value = value as Period;
  setPeriod(selectedInterval.value);
}

async function resetStatistics() {
  const confirmed = await window.showConfirm({
    title: t('setting.statistic.resetToDefault'),
    message: t('setting.statistic.resetConfirm'),
    isDanger: true,
  });
  if (!confirmed) return;

  isResetting.value = true;
  try {
    const response = await fetch('/api/statistics', {
      method: 'DELETE',
    });

    if (response.ok) {
      window.showToast(t('setting.statistic.resetSuccess'), 'success');
      // Refresh statistics after reset
      await fetchStatistics();
    } else {
      console.error('Server error:', response.status);
      window.showToast(t('setting.statistic.resetFailed'), 'error');
    }
  } catch (error) {
    console.error('Failed to reset statistics:', error);
    window.showToast(t('setting.statistic.resetFailed'), 'error');
  } finally {
    isResetting.value = false;
  }
}

onMounted(fetchStatistics);
onBeforeUnmount(() => statisticsRequest?.abort());
</script>

<template>
  <section class="statistics-page" data-setting-id="setting.statistic.statistics">
    <header class="statistics-heading">
      <h2>{{ t('setting.statistic.statistics') }}</h2>
      <button
        type="button"
        class="statistics-reset"
        data-setting-id="setting.statistic.resetToDefault"
        :disabled="isResetting"
        @click="resetStatistics"
      >
        <PhArrowCounterClockwise :size="15" aria-hidden="true" />
        {{ t('setting.statistic.resetToDefault') }}
      </button>
    </header>

    <div class="statistics-toolbar">
      <div class="statistics-periods ui-segments">
        <div class="statistics-interval" :class="{ 'period-active': isIntervalPeriod }">
          <button
            type="button"
            :aria-pressed="isIntervalPeriod"
            data-setting-id="statisticInterval"
            @click="handleIntervalClick"
          >
            {{ t('setting.feed.fixedInterval') }}
          </button>
          <BaseSelect
            class="statistics-interval-select"
            dropdown-class="select-dropdown-neutral"
            :model-value="selectedInterval"
            :options="intervalOptions"
            :aria-label="t('setting.feed.fixedInterval')"
            width="w-auto"
            size="xs"
            @update:model-value="onIntervalChange"
          />
        </div>

        <button
          type="button"
          :class="{ 'period-active': selectedPeriod === 'all' }"
          :aria-pressed="selectedPeriod === 'all'"
          data-setting-id="setting.statistic.allTime"
          @click="setPeriod('all')"
        >
          {{ t('setting.statistic.allTime') }}
        </button>

        <button
          type="button"
          :class="{ 'period-active': showCustomDatePickers }"
          :aria-pressed="showCustomDatePickers"
          data-setting-id="setting.statistic.customRange"
          @click="setPeriod('custom')"
        >
          {{ t('setting.statistic.customRange') }}
        </button>
      </div>

      <div v-if="showNavigation" class="statistics-navigation">
        <button
          type="button"
          class="setting-icon-action"
          :aria-label="t('setting.statistic.previousPeriod')"
          :disabled="!stats?.has_previous || loading"
          @click="navigatePeriod(-1)"
        >
          <PhCaretLeft :size="15" />
        </button>
        <span>{{ displayLabel }}</span>
        <button
          type="button"
          class="setting-icon-action"
          :aria-label="t('setting.statistic.nextPeriod')"
          :disabled="!stats?.has_next || loading"
          @click="navigatePeriod(1)"
        >
          <PhCaretRight :size="15" />
        </button>
      </div>
    </div>

    <div v-if="showCustomDatePickers" class="statistics-dates">
      <div data-setting-id="setting.statistic.startDate">
        <span>{{ t('setting.statistic.startDate') }}</span>
        <BaseDatePicker
          v-model="customStartDate"
          :max="customEndDate"
          :placeholder="t('common.datePicker.placeholder')"
          :aria-label="t('setting.statistic.startDate')"
          @change="fetchStatistics"
        />
      </div>
      <div data-setting-id="setting.statistic.endDate">
        <span>{{ t('setting.statistic.endDate') }}</span>
        <BaseDatePicker
          v-model="customEndDate"
          :min="customStartDate"
          :placeholder="t('common.datePicker.placeholder')"
          :aria-label="t('setting.statistic.endDate')"
          @change="fetchStatistics"
        />
      </div>
      <ButtonControl
        data-setting-id="common.form.apply"
        type="primary"
        :label="t('common.form.apply')"
        :disabled="!hasCustomRange"
        @click="fetchStatistics"
      />
    </div>

    <div class="statistics-body" :aria-busy="loading">
      <p v-if="loading" class="text-sm text-text-secondary" role="status">
        {{ t('common.state.loading') }}
      </p>
      <p v-else-if="failed" class="text-sm text-text-secondary" role="alert">
        {{ t('setting.statistic.loadFailed') }}
      </p>
      <template v-else-if="stats">
        <dl class="statistics-totals">
          <div
            v-for="stat in totalStats"
            :key="stat.key"
            :data-setting-id="'statistic.' + stat.key"
          >
            <dt>{{ stat.label }}</dt>
            <dd>{{ n(stat.value) }}</dd>
          </div>
        </dl>
        <ReadingTrend
          v-if="stats.start_date && stats.end_date"
          :start-date="stats.start_date"
          :end-date="stats.end_date"
          :daily-data="stats.daily_data"
        />
      </template>
    </div>
  </section>
</template>

<style scoped>
.statistics-heading,
.statistics-toolbar,
.statistics-periods,
.statistics-navigation,
.statistics-dates {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
}

.statistics-heading {
  justify-content: space-between;
  gap: 0.5rem 1rem;
  margin-block-end: 1.25rem;
}

.statistics-heading h2 {
  color: var(--text-primary);
  font-size: 1.5rem;
  line-height: 1.25;
  font-weight: 600;
}

.statistics-reset {
  display: inline-flex;
  align-items: center;
  gap: 0.375rem;
  min-height: var(--ui-control-height);
  color: var(--text-secondary);
  font-size: 0.75rem;
}

.statistics-reset:disabled {
  opacity: 0.55;
}

.statistics-reset:not(:disabled):hover,
.statistics-periods button:hover {
  color: var(--accent-color);
}

.statistics-toolbar {
  justify-content: space-between;
  gap: 0.625rem 1rem;
}

.statistics-periods {
  background: var(--ui-rail);
}

.statistics-periods > button,
.statistics-interval {
  flex: auto;
  padding-inline: 0.5rem;
  border-radius: var(--ui-radius-control);
  color: var(--text-secondary);
}

.statistics-periods button {
  min-height: var(--ui-control-height);
  font-size: 0.8125rem;
  font-weight: 550;
  cursor: pointer;
}

.statistics-periods .period-active {
  background: var(--bg-primary);
  box-shadow: var(--ui-shadow);
  color: var(--text-primary);
}

.statistics-interval {
  display: inline-flex;
  align-items: center;
  gap: 0.375rem;
}

.statistics-interval-select :deep(.select-trigger) {
  min-height: var(--ui-control-height);
  padding-inline: 0.25rem;
  border: 0;
  background-color: transparent;
  color: var(--text-secondary);
  font-size: 0.75rem;
}

.statistics-interval-select :deep(.select-trigger:hover) {
  color: var(--accent-color);
}

.statistics-navigation {
  flex-wrap: nowrap;
  gap: 0.125rem;
  margin-inline-start: auto;
  color: var(--text-secondary);
  font-size: 0.75rem;
  text-align: center;
  font-variant-numeric: tabular-nums;
}

.statistics-dates {
  align-items: flex-end;
  gap: 0.75rem;
  padding-block-start: 1rem;
}

.statistics-dates > div {
  display: grid;
  flex: 1 1 8rem;
  max-width: 14rem;
  gap: 0.375rem;
  color: var(--text-secondary);
  font-size: 0.75rem;
}

.statistics-body {
  padding-block-start: 1.25rem;
}

.statistics-totals {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  border-radius: var(--ui-radius-surface);
  border: 1px solid var(--overlay-line);
  box-shadow: var(--ui-shadow);
  background: var(--ui-line);
  gap: 1px;
  overflow: hidden;
}

.statistics-body :deep(.reading-trend) {
  margin-block-start: 1.25rem;
}

.statistics-totals > div {
  display: flex;
  flex-direction: column-reverse;
  justify-content: flex-end;
  min-width: 0;
  gap: 0.125rem;
  padding: 0.75rem;
  background: var(--bg-primary);
  overflow-wrap: anywhere;
}

.statistics-totals dt {
  color: var(--text-secondary);
  font-size: 0.75rem;
}

.statistics-totals dd {
  color: var(--text-primary);
  font: 700 calc(1.7rem * var(--ui-font-scale)) / 1.15 var(--ui-font-family);
  font-variant-numeric: lining-nums tabular-nums;
}

@container settings-pane (max-width: 23rem) {
  .statistics-totals {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
