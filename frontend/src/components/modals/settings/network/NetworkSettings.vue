<script setup lang="ts">
import { computed, ref, onMounted, useId } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhArrowClockwise, PhGauge, PhTimer } from '@phosphor-icons/vue';
import { SettingGroup, StatusBoxGroup } from '@/components/settings';
import '@/components/settings/styles.css';
import type { NetworkInfo } from '@/types/settings';

const { t } = useI18n();
const globeId = useId();

const networkInfo = ref<NetworkInfo>({
  speed_level: 'medium',
  bandwidth_mbps: 0,
  latency_ms: 0,
  max_concurrency: 5,
  detection_time: '',
  detection_success: false,
});

const isDetecting = ref(false);
const errorMessage = ref('');
const lastDetection = computed(() => formatTime(networkInfo.value.detection_time));

async function loadNetworkInfo() {
  try {
    const response = await fetch('/api/network/info');
    if (response.ok) {
      const data = await response.json();
      networkInfo.value = data;
    }
  } catch (error) {
    console.error('Failed to load network info:', error);
  }
}

async function detectNetwork() {
  isDetecting.value = true;
  errorMessage.value = '';

  try {
    const response = await fetch('/api/network/detect', {
      method: 'POST',
    });

    if (response.ok) {
      const data = await response.json();
      networkInfo.value = data;

      if (!data.detection_success) {
        errorMessage.value = t('setting.network.detectionFailed');
      } else {
        window.showToast(t('setting.network.detectionComplete'), 'success');
      }
    } else {
      errorMessage.value = t('setting.network.detectionFailed');
    }
  } catch (error) {
    console.error('Network detection error:', error);
    errorMessage.value = t('setting.network.detectionFailed');
  } finally {
    isDetecting.value = false;
  }
}

function formatTime(timeStr: string): string {
  if (!timeStr) return '';

  const date = new Date(timeStr);

  // Check if the date is invalid or is the Unix epoch (zero time)
  if (isNaN(date.getTime()) || date.getTime() === 0) {
    return '';
  }

  const now = new Date();
  const diff = now.getTime() - date.getTime();

  // If the date is in the future or too far in the past (more than 10 years),
  // it's likely an invalid/uninitialized timestamp
  const maxReasonableDiff = 10 * 365 * 24 * 60 * 60 * 1000; // 10 years in milliseconds
  if (diff < 0 || diff > maxReasonableDiff) {
    return '';
  }

  const minutes = Math.floor(diff / 60000);
  const hours = Math.floor(minutes / 60);
  const days = Math.floor(hours / 24);

  if (days > 0) {
    return t('common.time.daysAgo', { count: days });
  } else if (hours > 0) {
    return t('common.time.hoursAgo', { count: hours });
  } else if (minutes > 0) {
    return t('common.time.minutesAgo', { count: minutes });
  } else {
    return t('common.time.justNow');
  }
}

onMounted(() => {
  loadNetworkInfo();
});
</script>

<template>
  <SettingGroup
    data-setting-id="setting.network.networkSettings"
    :title="t('setting.network.networkSettings')"
    :description="t('setting.network.tunModeInfo')"
  >
    <!-- Network Status Display -->
    <StatusBoxGroup
      class="network-metrics"
      data-setting-id="setting.network.reDetectNetwork"
      :aria-busy="isDetecting"
      :statuses="[
        {
          label: t('setting.network.bandwidthLabel'),
          icon: PhGauge,
          value: networkInfo.detection_success ? networkInfo.bandwidth_mbps.toFixed(1) : '—',
          unit: t('setting.network.bandwidthMbps'),
        },
        {
          label: t('setting.network.latencyLabel'),
          icon: PhTimer,
          value: networkInfo.detection_success ? networkInfo.latency_ms : '—',
          unit: t('setting.network.latencyMs'),
        },
      ]"
      :action-button="{
        label: isDetecting ? t('modal.discovery.detecting') : t('setting.network.reDetectNetwork'),
        icon: PhArrowClockwise,
        loading: isDetecting,
        onClick: detectNetwork,
      }"
      :status-info="
        lastDetection
          ? {
              label: t('setting.network.lastDetection'),
              time: lastDetection,
            }
          : undefined
      "
    >
      <template #visual>
        <svg class="network-globe" viewBox="48 16 124 124" aria-hidden="true" fill="none">
          <defs>
            <radialGradient :id="globeId + '-glow'" cx="35%" cy="25%" r="78%">
              <stop stop-color="var(--bg-primary)" />
              <stop offset=".52" stop-color="var(--accent-companion)" stop-opacity=".18" />
              <stop offset="1" stop-color="var(--accent-color)" stop-opacity=".38" />
            </radialGradient>
            <pattern :id="globeId + '-land'" width="3.6" height="3.6" patternUnits="userSpaceOnUse">
              <circle r="1.15" cx="1.8" cy="1.8" fill="var(--ui-accent-text)" />
            </pattern>
            <clipPath :id="globeId"><circle cx="110" cy="78" r="61" /></clipPath>
          </defs>
          <circle
            cx="110"
            cy="78"
            r="61"
            :fill="'url(#' + globeId + '-glow)'"
            stroke="currentColor"
            stroke-opacity=".42"
          />
          <g :clip-path="'url(#' + globeId + ')'">
            <path
              :fill="'url(#' + globeId + '-land)'"
              opacity=".72"
              d="M40 38 77 23l22 8-16 9 3 9-12 7-6 8 5 6-6 9-17-18ZM64 78l16-1 20 11-2 12-10 6-2 17-5 3-7-21-12-14ZM98 21l21-6-8 14-9 6ZM104 61l13-8-1-6 7-10 23-7 20 10 11 22-13 9-13 1-3 11-9-11-5 5-7-10-13 1-7-2ZM107 72l17-2 8 7 7 11-9 14-4 11-9 4-3-20-13-5-2-10ZM149 104l12-7 4 8-10 9-13-3Z"
            />
          </g>
        </svg>
      </template>
    </StatusBoxGroup>

    <!-- Error Message -->
    <div v-if="errorMessage" role="alert" class="setting-error mx-3 mb-2 text-xs">
      {{ errorMessage }}
    </div>
  </SettingGroup>
</template>

<style scoped>
.network-metrics {
  background:
    radial-gradient(
      ellipse 40% 95% at 10% 102%,
      color-mix(in srgb, var(--accent-companion) 10%, transparent),
      transparent
    ),
    linear-gradient(110deg, var(--ui-tint), transparent 75%);
  padding-inline: clamp(1rem, 3cqi, 2rem);
}

.network-metrics :deep(.status-measures) {
  gap: clamp(1rem, 4cqi, 2rem);
}

.network-metrics :deep(.status-value) {
  font-size: clamp(1.25rem, 4cqi, 1.875rem);
}

.network-globe {
  width: clamp(4.5rem, 13cqi, 5.5rem);
  flex: none;
  color: var(--ui-ink);
}

.network-metrics :deep(.status-box dt svg) {
  color: var(--ui-accent-text);
}

@container settings-pane (max-width: 32rem) {
  .network-metrics {
    padding: 0.875rem;
  }
  .network-metrics :deep(.status-measures) {
    width: 100%;
    justify-content: space-evenly;
  }
  .network-metrics :deep(dl) {
    gap: 0.5rem 1.125rem;
  }
  .network-globe {
    width: min(25%, 4.5rem);
  }
  .network-metrics :deep(.status-actions) {
    margin-top: 0.375rem;
  }
}
</style>
