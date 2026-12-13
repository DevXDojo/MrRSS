<script setup lang="ts">
import { useI18n } from 'vue-i18n';
import { PhCircleNotch } from '@phosphor-icons/vue';

const { t } = useI18n();

interface ProgressCounts {
  current: number;
  total: number;
  found: number;
}

interface Props {
  progressMessage: string;
  progressDetail: string;
  progressCounts: ProgressCounts;
}

defineProps<Props>();
</script>

<template>
  <div class="discovery-progress" role="status">
    <div class="progress-heading">
      <PhCircleNotch :size="20" class="text-accent motion-safe:animate-spin" aria-hidden="true" />
      <p>{{ t('modal.discovery.discovering') }}</p>
    </div>
    <p v-if="progressMessage" class="text-sm text-text-secondary">{{ progressMessage }}</p>
    <p v-if="progressDetail" class="break-all text-xs text-text-secondary font-mono">
      {{ progressDetail }}
    </p>
    <div v-if="progressCounts.total > 0" class="min-w-0">
      <div
        class="w-full bg-bg-tertiary rounded-full h-1.5 overflow-hidden mb-2"
        role="progressbar"
        :aria-label="t('modal.discovery.discovering')"
        :aria-valuenow="Math.min(progressCounts.current, progressCounts.total)"
        :aria-valuemax="progressCounts.total"
      >
        <div
          class="progress-fill h-full rounded-full motion-safe:transition-[width] duration-300"
          :style="{ width: Math.min(100, (progressCounts.current / progressCounts.total) * 100) + '%' }"
        ></div>
      </div>
      <div class="flex flex-wrap justify-between gap-1 text-xs tabular-nums text-text-secondary">
        <span>{{ progressCounts.current }}/{{ progressCounts.total }}</span>
        <span v-if="progressCounts.found > 0">
          {{ t('modal.discovery.foundSoFar', { count: progressCounts.found }) }}
        </span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.discovery-progress {
  display: grid;
  gap: 0.75rem;
  padding-block: 0.75rem;
}

.progress-fill {
  background: linear-gradient(90deg, var(--accent-color), var(--accent-companion));
}

.progress-heading {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-weight: 650;
}
</style>
