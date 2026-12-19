<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { SettingGroup } from '@/components/settings';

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

const trend = computed(() => {
  const start = Date.parse(`${props.startDate}T00:00:00Z`);
  const end = Date.parse(`${props.endDate}T00:00:00Z`);
  if (!Number.isFinite(start) || !Number.isFinite(end) || end < start)
    return { buckets: [], activeDays: 0, dailyPeak: 0 };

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

  let activeDays = 0;
  let dailyPeak = 0;
  for (const [date, totals] of Object.entries(props.dailyData ?? {})) {
    const timestamp = Date.parse(`${date}T00:00:00Z`);
    if (timestamp >= start && timestamp <= end) {
      const index = Math.floor((timestamp - start) / (daysPerBar * day));
      const count = totals.article_read ?? 0;
      buckets[index].count += count;
      if (count > 0) activeDays++;
      dailyPeak = Math.max(dailyPeak, count);
    }
  }
  return { buckets, activeDays, dailyPeak };
});

const bars = computed(() => trend.value.buckets);
const hovered = ref<number>();
watch(bars, () => { hovered.value = undefined; });

function inspectBar(event: PointerEvent) {
  if (event.pointerType === 'mouse') return;
  const rect = (event.currentTarget as HTMLElement).getBoundingClientRect();
  const index = Math.floor((event.clientX - rect.left) / rect.width * bars.value.length);
  hovered.value = bars.value[Math.min(bars.value.length - 1, Math.max(0, index))]?.first;
}
const activeBar = computed(() => bars.value.find((bar) => bar.first === hovered.value));
const showDailyLabels = computed(() => bars.value.length <= 7);
const peak = computed(() => Math.max(0, ...bars.value.map((bar) => bar.count)));
</script>

<template>
  <SettingGroup
    class="reading-trend"
    :title="t('setting.statistic.readingActivity')"
    :plain="!peak"
  >
    <template v-if="peak" #actions>
      <span class="reading-trend-info text-xs tabular-nums">
        <template v-if="activeBar">
          {{
            t('setting.statistic.readingBar', { date: activeBar.dates, count: n(activeBar.count) })
          }}
        </template>
        <template v-else>
          {{ t('setting.statistic.readingDays', { days: n(trend.activeDays) }, trend.activeDays) }}
          <span class="mx-1" aria-hidden="true">·</span>
          {{ t('setting.statistic.dailyPeak', { count: n(trend.dailyPeak) }) }}
        </template>
      </span>
    </template>
    <div v-if="peak" class="reading-trend-plot">
      <div class="reading-trend-chart">
        <div class="reading-trend-scale" aria-hidden="true">
          <span>{{ n(peak) }}</span>
          <span>{{ n(0) }}</span>
        </div>
        <ol
          class="reading-trend-bars"
          role="list"
          @pointerdown="inspectBar"
          @pointermove="inspectBar"
          @pointerleave="$event.pointerType === 'mouse' && (hovered = undefined)"
        >
          <li
            v-for="bar in bars"
            :key="bar.first"
            @pointerenter="$event.pointerType === 'mouse' && (hovered = bar.first)"
            :class="{ inspected: activeBar === bar }"
            :title="t('setting.statistic.readingBar', { date: bar.dates, count: n(bar.count) })"
          >
            <span
              class="reading-trend-bar"
              :class="{ 'is-peak': bar.count === peak }"
              :style="{ height: `${(bar.count / peak) * 100}%` }"
              aria-hidden="true"
            >
              <span v-if="showDailyLabels && peak < 1000" class="reading-bar-value">
                {{ n(bar.count) }}
              </span>
            </span>
            <time v-if="showDailyLabels" class="reading-day" aria-hidden="true">
              {{ d(bar.first, { month: 'numeric', day: 'numeric', timeZone: 'UTC' }) }}
            </time>
            <span class="sr-only">
              {{ t('setting.statistic.readingBar', { date: bar.dates, count: n(bar.count) }) }}
            </span>
          </li>
        </ol>
      </div>
      <div v-if="!showDailyLabels" class="reading-trend-dates" aria-hidden="true">
        <span>{{ formatDate(Date.parse(`${startDate}T00:00:00Z`)) }}</span>
        <span v-if="startDate !== endDate">{{
          formatDate(Date.parse(`${endDate}T00:00:00Z`))
        }}</span>
      </div>
    </div>
    <p v-else class="reading-trend-empty">{{ t('setting.statistic.noReadingActivity') }}</p>
  </SettingGroup>
</template>

<style scoped>
.reading-trend-bars { touch-action: pan-y pinch-zoom; }
.reading-trend-bars .inspected { background: var(--ui-selected); }

.reading-trend-info {
  color: var(--ui-muted);
}

.reading-trend-plot {
  --chart-height: clamp(6rem, 16vh, 9rem);
  --scale-width: 2rem;
  padding: 0.875rem var(--settings-row-inline) 1rem;
}

.reading-trend-chart {
  display: grid;
  grid-template-columns: var(--scale-width) minmax(0, 1fr);
  padding-block-start: 1rem;
}

.reading-trend-scale {
  height: var(--chart-height);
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
  margin-block-end: 1.5rem;
  align-self: start;
  height: var(--chart-height);
  padding-inline: 0.25rem;
  border-block-end: 1px solid var(--border-color);
  background: linear-gradient(var(--ui-line) 1px, transparent 1px) top / 100% 25%;
}

.reading-day {
  position: absolute;
  top: calc(100% + 0.5rem);
  font-size: 0.6875rem;
  color: var(--text-secondary);
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}

.reading-trend-bars li {
  position: relative;
  display: flex;
  flex: 1 1 0;
  align-items: flex-end;
  justify-content: center;
  min-width: 0;
}

.reading-trend-bar {
  width: 100%;
  position: relative;
  max-width: clamp(1.125rem, 6cqi, 2.5rem);
  border-radius: 4px 4px 0 0;
  background: linear-gradient(
    to top,
    color-mix(in srgb, var(--accent-color) 28%, var(--bg-primary)),
    color-mix(in srgb, var(--accent-color) 72%, var(--bg-primary))
  );
}

.reading-trend-bars li:hover .reading-trend-bar {
  box-shadow: inset 0 0 0 2px var(--ui-ink);
}

.reading-trend-bars li:hover .reading-bar-value {
  color: var(--ui-accent-text);
  font-weight: 700;
}

.reading-trend-bar.is-peak {
  background:
    repeating-linear-gradient(-45deg, transparent 0 4px, rgb(255 255 255 / 18%) 4px 6px),
    linear-gradient(to top, var(--accent-fill-hover), var(--accent-color));
}

.reading-bar-value {
  position: absolute;
  inset-block-end: calc(100% + 0.2rem);
  inset-inline: 0;
  font-weight: 600;
  font-size: 0.75rem;
  font-variant-numeric: tabular-nums;
  line-height: 1;
  text-align: center;
  color: var(--ui-muted);
}

.is-peak .reading-bar-value {
  color: var(--ui-accent-text);
}

@container settings-pane (max-width: 32rem) {
  .reading-trend-plot {
    --chart-height: 6rem;
  }
}

@container settings-pane (max-width: 20rem) {
  .reading-trend-plot {
    --scale-width: 1.5rem;
    padding-inline: 0.375rem;
  }

  .reading-bar-value,
  .reading-day {
    font-size: 0.625rem;
  }
}

.reading-trend-dates {
  margin-block-start: -1rem;
  display: flex;
  justify-content: space-between;
  gap: 0.5rem;
  padding-inline-start: var(--scale-width);
  color: var(--text-secondary);
  font-size: 0.6875rem;
}

.reading-trend-empty {
  padding-block: 0.5rem;
  color: var(--text-secondary);
  font-size: 0.8125rem;
}
</style>
