<script setup lang="ts">
import type { Component } from 'vue';

interface Props {
  label?: string;
  icon?: Component;
  type?: 'primary' | 'secondary' | 'danger';
  disabled?: boolean;
  loading?: boolean;
  onClick?: () => void | Promise<void>;
}

defineProps<Props>();

const emit = defineEmits<{
  click: [];
}>();

async function handleClick() {
  emit('click');
}
</script>

<template>
  <button
    type="button"
    class="btn max-w-full shrink-0"
    :class="
      type === 'primary'
        ? 'overlay-button overlay-primary'
        : ['btn-secondary', { 'is-danger': type === 'danger' }]
    "
    :disabled="disabled || loading"
    :aria-busy="loading"
    @click="handleClick"
  >
    <component
      :is="icon"
      v-if="icon"
      :size="16"
      class="shrink-0"
      :class="{ 'animate-spin': loading }"
    />
    <span v-if="label" class="min-w-0 wrap-anywhere">{{ label }}</span>
    <span v-if="loading && !icon">{{ '...' }}</span>
  </button>
</template>
