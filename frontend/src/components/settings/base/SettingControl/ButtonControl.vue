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
    class="btn shrink-0"
    :class="
      type === 'primary'
        ? 'overlay-button overlay-primary'
        : ['btn-secondary', { 'is-danger': type === 'danger' }]
    "
    :disabled="disabled || loading"
    @click="handleClick"
  >
    <component
      :is="icon"
      v-if="icon"
      :size="16"
      class="shrink-0"
      :class="{ 'animate-spin': loading }"
    />
    <span v-if="label">{{ label }}</span>
    <span v-if="loading">{{ '...' }}</span>
  </button>
</template>
