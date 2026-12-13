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
    <dl class="m-0 flex min-w-0 flex-wrap items-center gap-x-4 gap-y-1">
      <StatusBox v-for="(status, index) in statuses" :key="index" :status="status" />
    </dl>

    <div v-if="actionButton || statusInfo" class="ml-auto flex flex-wrap items-center justify-end gap-2">
      <div v-if="statusInfo" class="flex flex-wrap items-center gap-x-1.5">
        <span class="text-xs text-text-secondary">{{ statusInfo.label }}</span>
        <span v-if="statusInfo.time" class="text-xs font-medium text-text-primary tabular-nums">{{ statusInfo.time }}</span>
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
          :class="{ 'animate-spin': actionButton.loading }"
          aria-hidden="true"
        />
        {{ actionButton.label }}
      </button>
    </div>
  </div>
</template>

<style scoped>
@reference "../../../style.css";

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
