<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhChartLine, PhArrowCounterClockwise, PhInfinity } from '@phosphor-icons/vue';
import { SettingGroup, SettingItem, StatusBoxGroup } from '@/components/settings';
import '@/components/settings/styles.css';
import type { SettingsData } from '@/types/settings';

const { t } = useI18n();

interface Props {
  settings: SettingsData;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  'update:settings': [settings: SettingsData];
}>();

const usageRefreshIntervalMs = 15_000;
let usageRefreshTimer: ReturnType<typeof setInterval> | null = null;
let usageRequestInFlight: Promise<void> | null = null;
let usageRefreshQueued = false;
let usageMounted = false;
let usageFetchErrorShown = false;

// AI usage tracking
const aiUsage = ref<{
  usage: number;
  limit: number;
  limit_reached: boolean;
}>({
  usage: 0,
  limit: 0,
  limit_reached: false,
});

async function fetchAIUsage(): Promise<void> {
  if (usageRequestInFlight) {
    usageRefreshQueued = true;
    return usageRequestInFlight;
  }

  usageRequestInFlight = (async () => {
    try {
      const response = await fetch('/api/ai-usage');
      if (!response.ok) {
        throw new Error(`Failed to fetch AI usage: HTTP ${response.status}`);
      }
      const result = await response.json();
      aiUsage.value = {
        usage: Number.isFinite(Number(result.usage)) ? Number(result.usage) : 0,
        limit: Number.isFinite(Number(result.limit)) ? Number(result.limit) : 0,
        limit_reached: Boolean(result.limit_reached),
      };
      usageFetchErrorShown = false;
    } catch (error) {
      console.error('Failed to fetch AI usage:', error);
      if (!usageFetchErrorShown) {
        usageFetchErrorShown = true;
        window.showToast(t('common.errors.loadingSettings'), 'error');
      }
    } finally {
      usageRequestInFlight = null;
      if (usageRefreshQueued && usageMounted) {
        usageRefreshQueued = false;
        queueMicrotask(() => void fetchAIUsage());
      }
    }
  })();

  return usageRequestInFlight;
}

async function resetAIUsage() {
  const confirmed = await window.showConfirm({
    title: t('common.confirm'),
    message: t('setting.ai.aiUsageResetConfirm'),
    isDanger: true,
  });
  if (!confirmed) return;

  try {
    const response = await fetch('/api/ai-usage/reset', { method: 'POST' });
    if (!response.ok) {
      throw new Error(`Failed to reset AI usage: HTTP ${response.status}`);
    }

    aiUsage.value.usage = 0;
    await fetchAIUsage();
    // Reset the local settings value as well
    emit('update:settings', {
      ...props.settings,
      ai_usage_tokens: '0',
    });
    window.showToast(t('setting.ai.aiUsageResetSuccess'), 'success');
  } catch (error) {
    console.error('Failed to reset AI usage:', error);
    window.showToast(t('setting.ai.aiUsageResetError'), 'error');
  }
}

const currentUsageLimit = computed(() => {
  const parsed = Number(props.settings.ai_usage_limit.trim());
  return Number.isSafeInteger(parsed) && parsed > 0 ? parsed : 0;
});

const usageLimitReached = computed(
  () => currentUsageLimit.value > 0 && aiUsage.value.usage >= currentUsageLimit.value
);

// Calculate usage percentage from the current input value so the card updates
// immediately, before the debounced settings request finishes.
const usagePercentage = computed(() => {
  if (currentUsageLimit.value === 0) return 0;
  return Math.min(100, (aiUsage.value.usage / currentUsageLimit.value) * 100);
});

// Status box type based on usage
const statusType = computed(() => {
  if (currentUsageLimit.value === 0) return 'neutral';
  if (usageLimitReached.value) return 'error';
  if (usagePercentage.value > 80) return 'warning';
  return 'success';
});

function handleSettingsUpdated() {
  void fetchAIUsage();
}

onMounted(() => {
  usageMounted = true;
  void fetchAIUsage();
  window.addEventListener('settings-updated', handleSettingsUpdated);
  usageRefreshTimer = setInterval(() => void fetchAIUsage(), usageRefreshIntervalMs);
});

onUnmounted(() => {
  usageMounted = false;
  usageRefreshQueued = false;
  window.removeEventListener('settings-updated', handleSettingsUpdated);
  if (usageRefreshTimer) {
    clearInterval(usageRefreshTimer);
    usageRefreshTimer = null;
  }
});
</script>

<template>
  <SettingGroup
    data-setting-id="setting.ai.aiUsage"
    :title="t('setting.ai.aiUsage')"
    :description="t('setting.ai.aiUsageCounting')"
  >
    <!-- AI Usage Display -->
    <StatusBoxGroup
      data-testid="ai-usage-status"
      class="usage-meter"
      :style="{ '--usage': usagePercentage + '%', '--usage-turn': usagePercentage / 100 }"
      :data-status="statusType"
      :statuses="[
        {
          label: t('setting.ai.aiUsageTokens'),
          value: aiUsage.usage.toLocaleString(),
          limit: currentUsageLimit ? currentUsageLimit.toLocaleString() : '∞',
          type: statusType,
        },
      ]"
      :action-button="{
        label: t('setting.ai.aiUsageReset'),
        icon: PhArrowCounterClockwise,
        onClick: resetAIUsage,
      }"
    >
      <template #visual>
        <div
          v-if="currentUsageLimit"
          class="usage-dial"
          role="meter"
          :aria-label="t('setting.ai.aiUsageTokens')"
          :aria-valuenow="usagePercentage"
          aria-valuemin="0"
          aria-valuemax="100"
        >
          <span>{{ usagePercentage.toFixed(2) }}%</span>
          <span v-if="usagePercentage" class="usage-tip" aria-hidden="true"></span>
        </div>
        <div v-else class="usage-dial unlimited" aria-hidden="true">
          <PhInfinity :size="30" weight="bold" />
        </div>
      </template>
    </StatusBoxGroup>
    <!-- Set AI Usage Limit -->
    <SettingItem
      data-setting-id="setting.ai.setUsageLimit"
      :icon="PhChartLine"
      :title="t('setting.ai.setUsageLimit')"
      :description="t('setting.ai.setUsageLimitDesc')"
      class="border-t border-border"
    >
      <input
        data-testid="ai-usage-limit-input"
        :value="props.settings.ai_usage_limit"
        type="number"
        min="0"
        :placeholder="t('setting.ai.aiUsageLimitPlaceholder')"
        class="input-field setting-numeric-field text-sm tabular-nums"
        @input="
          (e) =>
            emit('update:settings', {
              ...props.settings,
              ai_usage_limit: (e.target as HTMLInputElement).value,
            })
        "
      />
    </SettingItem>
  </SettingGroup>
</template>

<style scoped>
.usage-meter {
  --meter-color: var(--accent-color);
  --meter-start: var(--accent-companion);
  padding-inline: clamp(0.875rem, 3cqi, 1.625rem);
  background:
    radial-gradient(
      ellipse 40% 120% at 5% 115%,
      color-mix(in srgb, var(--accent-companion) 11%, transparent),
      transparent
    ),
    linear-gradient(110deg, var(--ui-tint), transparent 80%);
}

.usage-meter :deep(.status-value) {
  font-size: clamp(1.375rem, 4cqi, 1.875rem);
}

.usage-meter :deep(.status-measures) {
  gap: clamp(0.75rem, 3.5cqi, 1.75rem);
}

.usage-meter :deep(.status-value span) {
  font-size: 0.6em;
}

.usage-dial {
  position: relative;
  display: grid;
  place-items: center;
  isolation: isolate;
  flex: none;
  width: clamp(5rem, 14cqi, 5.875rem);
  border-radius: 50%;
  background:
    radial-gradient(circle, var(--bg-primary) 53%, transparent 54%),
    repeating-conic-gradient(var(--ui-control-border) 0deg 1deg, transparent 1deg 6deg);
  box-shadow: 0 8px 24px color-mix(in srgb, var(--accent-color) 8%, transparent);
  aspect-ratio: 1;
  font-size: clamp(0.75rem, 2cqi, 0.875rem);
  font-weight: 650;
  font-variant-numeric: tabular-nums;
  color: var(--ui-heading);
}

.usage-dial::before {
  content: '';
  position: absolute;
  inset: 6%;
  z-index: -1;
  border-radius: 50%;
  background: conic-gradient(
    var(--meter-start),
    var(--meter-color) var(--usage),
    var(--ui-line) var(--usage)
  );
  mask-image: radial-gradient(circle closest-side, transparent 80%, black 82%);
}

.usage-tip {
  position: absolute;
  inset: 10% 0;
  rotate: calc(var(--usage-turn) * 1turn);
}

.usage-tip::before {
  content: '';
  display: block;
  width: 0.625rem;
  aspect-ratio: 1;
  margin: -0.3125rem auto;
  border-radius: 50%;
  background: var(--meter-color);
  box-shadow:
    0 0 0 2px var(--bg-primary),
    0 0 9px var(--meter-color);
}

.usage-dial.unlimited {
  color: var(--ui-accent-text);
}

.usage-dial.unlimited::before {
  background: linear-gradient(145deg, var(--meter-start), var(--meter-color));
  opacity: 0.38;
}

.usage-meter:is([data-status='warning'], [data-status='error']) {
  --meter-start: var(--meter-color);
}

.usage-meter[data-status='warning'] {
  --meter-color: var(--overlay-warning);
}

.usage-meter[data-status='error'] {
  --meter-color: var(--overlay-danger);
}

@container settings-pane (max-width: 24rem) {
  .usage-meter {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    gap: 0.5rem 1rem;
    padding-block: 0.875rem;
  }

  .usage-meter :deep(.status-measures) {
    display: contents;
  }

  .usage-dial {
    grid-row: 1 / 3;
  }

  .usage-meter :deep(.status-actions) {
    margin-inline-start: 0;
    justify-content: flex-start;
  }
}
</style>
