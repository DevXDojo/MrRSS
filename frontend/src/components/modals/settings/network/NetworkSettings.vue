<script setup lang="ts">
import { computed, ref, onMounted } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhNetwork, PhArrowClockwise } from '@phosphor-icons/vue';
import { SettingGroup, StatusBoxGroup } from '@/components/settings';
import '@/components/settings/styles.css';
import type { NetworkInfo } from '@/types/settings';

const { t } = useI18n();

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
  <SettingGroup data-setting-id="setting.network.networkSettings" :icon="PhNetwork" :title="t('setting.network.networkSettings')" :description="t('setting.network.tunModeInfo')">

    <!-- Network Status Display -->
    <StatusBoxGroup data-setting-id="setting.network.reDetectNetwork"
      :statuses="[
        {
          label: t('setting.network.bandwidthLabel'),
          value: networkInfo.bandwidth_mbps.toFixed(1),
          unit: t('setting.network.bandwidthMbps'),
        },
        {
          label: t('setting.network.latencyLabel'),
          value: networkInfo.latency_ms,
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
    />

    <!-- Error Message -->
    <div
      v-if="errorMessage"
      role="alert"
      class="mx-3 mb-2 rounded bg-red-500/10 px-2 py-1 text-xs text-red-500"
    >
      {{ errorMessage }}
    </div>
  </SettingGroup>
</template>

<style scoped></style>
