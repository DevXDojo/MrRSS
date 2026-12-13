<script setup lang="ts">
import type { Component } from 'vue';
import StatusBox from './StatusBox.vue';
import type { Status } from './StatusBox.vue';

interface ActionButton {
  label: string;
  icon?: Component;
  loading?: boolean;
  disabled?: boolean;
  onClick: () => void;
}

interface StatusInfo {
  label: string;
  time?: string;
}

interface Props {
  statuses: Status[];
  actionButton?: ActionButton;
  statusInfo?: StatusInfo;
}

defineProps<Props>();

// Export for component usage
defineOptions({
  name: 'StatusBoxGroup',
});
</script>

<template>
  <div
    class="status-box-group flex min-w-0 flex-wrap items-center justify-between gap-x-3 gap-y-2 px-[var(--settings-row-inline,0.75rem)] py-2"
  >
    <div class="status-measures">
      <slot name="visual" />
      <dl>
        <StatusBox v-for="(status, index) in statuses" :key="index" :status="status" />
      </dl>
    </div>

    <div
      v-if="actionButton || statusInfo"
      class="status-actions ms-auto flex min-w-0 max-w-full flex-wrap items-center justify-end gap-2"
    >
      <div v-if="statusInfo" class="flex flex-wrap items-center gap-x-1.5">
        <span class="text-xs text-text-secondary">{{ statusInfo.label }}</span>
        <span
          v-if="statusInfo.time"
          class="whitespace-nowrap text-xs font-medium text-text-primary tabular-nums"
          >{{ statusInfo.time }}</span
        >
      </div>
      <button
        v-if="actionButton"
        type="button"
        class="btn-secondary text-xs"
        :disabled="actionButton.disabled || actionButton.loading"
        @click="actionButton.onClick"
      >
        <component
          :is="actionButton.icon"
          v-if="actionButton.icon"
          :size="15"
          :class="{ 'motion-safe:animate-spin': actionButton.loading }"
          aria-hidden="true"
        />
        {{ actionButton.label }}
      </button>
    </div>
  </div>
</template>

<style scoped>
@reference "../../../style.css";

.status-measures {
  display: flex;
  align-items: center;
  gap: clamp(0.75rem, 3cqi, 1.5rem);
  min-width: 0;
  padding-block: 0.375rem;
}

.status-measures dl {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem clamp(1rem, 5cqi, 3.5rem);
  min-width: 0;
}

@container settings-pane (min-width: 36rem) {
  .status-actions {
    flex-direction: column-reverse;
    align-items: flex-end;
  }
}

@container settings-pane (max-width: 30rem) {
  .status-actions:has(> div) {
    width: 100%;
    justify-content: space-between;
  }
}

@keyframes spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}

.animate-spin {
  animation: spin 1s linear infinite;
}
</style>
