<script setup lang="ts">
import { computed } from 'vue';
import type { Component } from 'vue';
import { PhCheckCircle, PhWarningCircle } from '@phosphor-icons/vue';

export interface Status {
  type?: 'success' | 'error' | 'neutral' | 'warning';
  label: string;
  value: string | number;
  unit?: string;
  limit?: string;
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
  <div class="status-box grid min-w-0 gap-1">
    <dt class="flex items-center gap-1.5 text-xs text-[var(--ui-muted)]">
      <component
        :is="displayIcon"
        v-if="showIcon && displayIcon"
        :size="14"
        class="shrink-0"
        :class="statusClass"
        aria-hidden="true"
      />
      {{ status.label }}
    </dt>
    <dd class="flex min-w-0 items-baseline gap-1.5 tabular-nums">
      <span
        class="status-value min-w-0 wrap-anywhere font-semibold leading-tight text-[var(--ui-heading)]"
        >{{ status.value
        }}<span v-if="status.limit" class="text-sm font-normal text-text-secondary">
          / {{ status.limit }}</span
        ></span
      >
      <span v-if="status.unit" class="shrink-0 text-xs text-text-secondary">{{ status.unit }}</span>
    </dd>
  </div>
</template>

<style scoped>
.status-value {
  font-size: clamp(1.25rem, 3.75cqi, 1.625rem);
  letter-spacing: -0.02em;
}
</style>
