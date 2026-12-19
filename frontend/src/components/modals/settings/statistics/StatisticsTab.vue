<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, computed } from 'vue';
import { useI18n } from 'vue-i18n';
import {
  PhArrowCounterClockwise,
  PhArrowsClockwise,
  PhBookOpenText,
  PhCaretLeft,
  PhCaretRight,
  PhChatCircleDots,
  PhEye,
  PhSparkle,
  PhStar,
} from '@phosphor-icons/vue';
import { ButtonControl, SettingGroup } from '@/components/settings';
import BaseDatePicker from '@/components/common/BaseDatePicker.vue';
import { formatCalendarDate } from '@/utils/date';
import ReadingTrend from './ReadingTrend.vue';
import ReadingLandscape from './ReadingLandscape.vue';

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

const periods = [
  { value: 'week', label: 'week', title: 'byWeek', id: 'statistic.week' },
  { value: 'month', label: 'month', title: 'byMonth', id: 'statistic.month' },
  { value: 'year', label: 'year', title: 'byYear', id: 'statistic.year' },
] as const;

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

const statIcons = {
  article_read: PhBookOpenText,
  article_view: PhEye,
  article_favorite: PhStar,
  feed_refresh: PhArrowsClockwise,
  ai_chat: PhChatCircleDots,
  ai_summary: PhSparkle,
};

// Use computed for statLabels to avoid top-level t() calls
const statLabels = computed<Record<string, string>>(() => ({
  feed_refresh: t('modal.feed.refreshes'),
  article_read: t('setting.statistic.articlesRead'),
  article_view: t('setting.statistic.articlesViewed'),
  ai_chat: t('setting.statistic.aiChats'),
  ai_summary: t('setting.statistic.aiSummaries'),
  article_favorite: t('setting.statistic.articlesFavorited'),
}));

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
    stats.value = undefined;
    failed.value = false;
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
    <SettingGroup :title="t('setting.statistic.overview')">
      <template #actions>
        <button
          type="button"
          class="statistics-reset btn-secondary"
          data-setting-id="setting.statistic.resetToDefault"
          :disabled="isResetting"
          @click="resetStatistics"
        >
          <PhArrowCounterClockwise :size="15" aria-hidden="true" />
          {{ t('setting.statistic.resetToDefault') }}
        </button>
      </template>
      <div class="statistics-toolbar">
        <div
          class="statistics-periods ui-segments"
          role="group"
          data-setting-id="statisticInterval"
          :aria-label="t('setting.feed.fixedInterval')"
        >
          <button
            v-for="period in periods"
            :key="period.value"
            type="button"
            class="ui-segment"
            :title="t('setting.statistic.' + period.title)"
            :aria-pressed="selectedPeriod === period.value"
            :data-setting-id="period.id"
            @click="setPeriod(period.value)"
          >
            {{ t('setting.statistic.' + period.label) }}
          </button>
          <button
            type="button"
            class="ui-segment"
            data-setting-id="setting.statistic.allTime"
            :aria-pressed="selectedPeriod === 'all'"
            @click="setPeriod('all')"
          >
            {{ t('setting.statistic.allTime') }}
          </button>
          <button
            type="button"
            class="ui-segment"
            data-setting-id="setting.statistic.customRange"
            :aria-pressed="showCustomDatePickers"
            :title="t('setting.statistic.customRange')"
            @click="setPeriod('custom')"
          >
            {{ t('setting.statistic.custom') }}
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
        <dl v-else-if="stats" class="statistics-totals">
          <div
            v-for="stat in totalStats"
            :key="stat.key"
            :data-metric="stat.key"
            :data-setting-id="'statistic.' + stat.key"
          >
            <dt>
              <ReadingLandscape v-if="stat.key === 'article_read'" />
              <component :is="statIcons[stat.key]" :size="16" weight="duotone" aria-hidden="true" />
              <span>{{ stat.label }}</span>
            </dt>
            <dd>{{ n(stat.value) }}</dd>
          </div>
        </dl>
      </div>
    </SettingGroup>

    <ReadingTrend
      v-if="!failed && !loading && stats?.start_date && stats.end_date"
      :start-date="stats.start_date"
      :end-date="stats.end_date"
      :daily-data="stats.daily_data"
    />
  </section>
</template>

<style scoped>
.statistics-reset {
  display: inline-flex;
  align-items: center;
  gap: 0.375rem;
  color: var(--text-secondary);
}

.statistics-reset:enabled:hover {
  color: var(--overlay-danger);
}

.statistics-toolbar,
.statistics-dates {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  padding: 0.625rem var(--settings-row-inline);
}

.statistics-periods .ui-segment {
  font-size: 0.8125rem;
  padding-inline: clamp(0.375rem, 1.7cqi, 1rem);
}

.statistics-periods [aria-pressed='true'] {
  background: var(--accent-fill);
  color: white;
}

.statistics-navigation {
  display: flex;
  align-items: center;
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
  gap: 0.5rem;
  justify-content: flex-start;
  padding-block-start: 0;
}

.statistics-dates > div {
  display: grid;
  flex: 1 1 7rem;
  min-width: 0;
  max-width: 14rem;
  gap: 0.375rem;
  color: var(--text-secondary);
  font-size: 0.75rem;
}

.statistics-body:not(:empty) {
  border-block-start: 1px solid var(--ui-line);
}

.statistics-body p {
  padding: 1rem var(--settings-row-inline);
}

.statistics-totals {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
}

.statistics-totals > div {
  display: grid;
  align-content: start;
  min-width: 0;
  gap: 0.375rem;
  padding: 1rem clamp(0.625rem, 2cqi, 1.5rem);
  overflow-wrap: anywhere;
}

.statistics-totals > [data-metric='article_read'] {
  grid-column: 1 / -1;
  position: relative;
  isolation: isolate;
  align-content: center;
  min-height: 7.25rem;
  padding-inline: clamp(1rem, 3cqi, 2.5rem);
  background: linear-gradient(
    110deg,
    var(--ui-tint),
    var(--ui-selected) 70%,
    color-mix(in srgb, var(--accent-companion) 22%, var(--ui-tint))
  );
}

.statistics-totals .reading-landscape {
  z-index: -1;
}

.statistics-totals [data-metric='article_read'] dd {
  color: var(--ui-accent-text);
  font-weight: 700;
  font-size: clamp(1.75rem, 6cqi, 2.5rem);
  letter-spacing: -0.035em;
}

.statistics-totals dt {
  display: flex;
  align-items: center;
  gap: 0.375rem;
  font-weight: 500;
  color: var(--ui-muted);
  font-size: 0.8125rem;
}

.statistics-totals [data-metric='article_favorite'] {
  --metric-color: var(--ui-warm);
}

.statistics-totals [data-metric='feed_refresh'] {
  --metric-color: var(--overlay-success);
}

.statistics-totals [data-metric^='ai_'] {
  --metric-color: color-mix(in srgb, #946be5 76%, var(--text-primary));
}

.statistics-totals dt svg:not(.reading-landscape) {
  flex: none;
  color: var(--metric-color, var(--ui-accent-text));
}

.statistics-totals dd {
  color: var(--text-primary);
  font-size: calc(1.375rem * var(--ui-font-scale));
  line-height: 1.15;
  font-weight: 650;
  font-variant-numeric: lining-nums tabular-nums;
}

.statistics-page :deep(.reading-trend) {
  margin-block-start: 1rem;
}

@container settings-pane (max-width: 30rem) {
  .statistics-dates > div {
    flex-basis: 100%;
    max-width: none;
  }
  .statistics-periods { flex-wrap: wrap; }
  .statistics-periods .ui-segment { flex: 1 1 auto; min-height: 44px; }
}

@container settings-pane (max-width: 40rem) {
  .statistics-periods {
    flex: 1 1 100%;
  }

  .statistics-navigation {
    margin-inline: auto;
  }

  .statistics-toolbar {
    gap: 0.25rem;
  }

  .statistics-totals {
    grid-template-columns: 100%;
    padding-bottom: 0.375rem;
  }

  .statistics-totals > [data-metric='article_read'] {
    min-height: 5.75rem;
    margin-block-end: 0.375rem;
  }

  .statistics-totals > div:not(:first-child) {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 0.3125rem var(--settings-row-inline);
  }

  .statistics-totals dd {
    font-size: 0.9375rem;
  }

  .statistics-totals dt {
    font-size: 0.75rem;
  }
}
</style>
