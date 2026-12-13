<script setup lang="ts">
import { computed } from 'vue';
import type { Component } from 'vue';
import { PhCheckCircle, PhWarningCircle } from '@phosphor-icons/vue';

export interface Status {
  type?: 'success' | 'error' | 'neutral' | 'warning';
  label: string;
  value: string | number;
  unit?: string;
  icon?: Component;
}

interface Props {
  status: Status;
  showIcon?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  showIcon: true,
});

// Export for StatusBoxGroup import
defineOptions({
  name: 'StatusBox',
});

const statusClass = computed(() => {
  switch (props.status.type) {
    case 'success':
      return 'text-[var(--overlay-success)]';
    case 'error':
      return 'text-[var(--overlay-danger)]';
    case 'warning':
      return 'text-[var(--overlay-warning)]';
    default:
      return 'text-text-secondary';
  }
});

const displayIcon = computed(() => {
  if (props.status.type === 'success') return PhCheckCircle;
  if (props.status.type === 'error' || props.status.type === 'warning') return PhWarningCircle;
  return props.status.icon;
});
</script>

<template>
  <div class="status-box flex min-w-0 flex-wrap items-baseline gap-x-2">
    <dt class="text-xs text-text-secondary">{{ status.label }}</dt>
    <dd class="m-0 flex flex-wrap items-center gap-x-1.5">
      <component :is="displayIcon" v-if="showIcon && displayIcon" :size="14" class="shrink-0" :class="statusClass" aria-hidden="true" />
      <span class="break-words text-sm leading-tight font-semibold text-text-primary tabular-nums">{{ status.value }}</span>
      <span v-if="status.unit" class="text-xs text-text-secondary">{{ status.unit }}</span>
    </dd>
  </div>
</template>
