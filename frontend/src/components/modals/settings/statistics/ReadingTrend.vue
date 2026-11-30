<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

const props = defineProps<{
  startDate: string;
  endDate: string;
  dailyData?: Record<string, Record<string, number>>;
}>();

const { t, n, d } = useI18n();
const day = 86_400_000;
const maxBars = 31;

function formatDate(timestamp: number) {
  return d(timestamp, { month: 'short', day: 'numeric', timeZone: 'UTC' });
}

const bars = computed(() => {
  const start = Date.parse(`${props.startDate}T00:00:00Z`);
  const end = Date.parse(`${props.endDate}T00:00:00Z`);
  if (!Number.isFinite(start) || !Number.isFinite(end) || end < start) return [];

  const days = (end - start) / day + 1;
  // Include days without any activity and aggregate longer ranges into equal spans.
  const daysPerBar = Math.ceil(days / maxBars);
  const buckets = Array.from({ length: Math.ceil(days / daysPerBar) }, (_, index) => {
    const first = start + index * daysPerBar * day;
    const last = Math.min(end, first + (daysPerBar - 1) * day);
    return {
      first,
      dates: first === last ? formatDate(first) : `${formatDate(first)} – ${formatDate(last)}`,
      count: 0,
    };
  });

  for (const [date, totals] of Object.entries(props.dailyData ?? {})) {
    const timestamp = Date.parse(`${date}T00:00:00Z`);
    if (timestamp >= start && timestamp <= end) {
      const index = Math.floor((timestamp - start) / (daysPerBar * day));
      buckets[index].count += totals.article_read ?? 0;
    }
  }
  return buckets;
});
const peak = computed(() => Math.max(0, ...bars.value.map((bar) => bar.count)));
</script>

<template>
  <figure class="reading-trend">
    <figcaption>{{ t('setting.statistic.readingActivity') }}</figcaption>
    <template v-if="peak > 0">
      <div class="reading-trend-chart">
        <div class="reading-trend-scale" aria-hidden="true">
          <span>{{ n(peak) }}</span>
          <span>{{ n(0) }}</span>
        </div>
        <ol class="reading-trend-bars" role="list">
          <li
            v-for="bar in bars"
            :key="bar.first"
            :title="t('setting.statistic.readingBar', { date: bar.dates, count: n(bar.count) })"
          >
            <span
              class="reading-trend-bar"
              :style="{ height: `${(bar.count / peak) * 100}%` }"
              aria-hidden="true"
            ></span>
            <span class="sr-only">
              {{ t('setting.statistic.readingBar', { date: bar.dates, count: n(bar.count) }) }}
            </span>
          </li>
        </ol>
      </div>
      <div class="reading-trend-dates" aria-hidden="true">
        <span>{{ formatDate(Date.parse(`${startDate}T00:00:00Z`)) }}</span>
        <span v-if="startDate !== endDate">{{
          formatDate(Date.parse(`${endDate}T00:00:00Z`))
        }}</span>
      </div>
    </template>
    <p v-else class="reading-trend-empty">{{ t('setting.statistic.noReadingActivity') }}</p>
  </figure>
</template>

<style scoped>
.reading-trend {
  --chart-height: 6.5rem;
  --scale-width: 2.25rem;
  display: grid;
  gap: 0.5rem;
}

.reading-trend figcaption {
  color: var(--text-primary);
  font-size: 0.9375rem;
  font-weight: 600;
}

.reading-trend-chart {
  display: grid;
  grid-template-columns: var(--scale-width) minmax(0, 1fr);
  padding-block-start: 0.375rem;
}

.reading-trend-scale {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  padding-inline-end: 0.375rem;
  color: var(--text-secondary);
  font-size: 0.6875rem;
  line-height: 1;
  text-align: end;
  font-variant-numeric: tabular-nums;
}

.reading-trend-bars {
  display: flex;
  gap: clamp(2px, 0.75cqi, 8px);
  height: var(--chart-height);
  padding-inline: 0.25rem;
  border-block: 1px solid var(--border-color);
}

.reading-trend-bars li {
  display: flex;
  flex: 1 1 0;
  align-items: flex-end;
  justify-content: center;
  min-width: 0;
}

.reading-trend-bar {
  width: 100%;
  max-width: 3.25rem;
  border-radius: 3px 3px 0 0;
  background: linear-gradient(
    to top,
    var(--accent-color),
    color-mix(in srgb, var(--accent-color) 64%, var(--bg-primary))
  );
}

.reading-trend-dates {
  display: flex;
  justify-content: space-between;
  gap: 0.5rem;
  padding-inline-start: var(--scale-width);
  color: var(--text-secondary);
  font-size: 0.6875rem;
}

.reading-trend-empty {
  color: var(--text-secondary);
  font-size: 0.8125rem;
}
</style>
