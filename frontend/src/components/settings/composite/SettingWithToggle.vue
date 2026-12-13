<script setup lang="ts">
import type { Component } from 'vue';
import SettingItem from '../base/SettingItem.vue';
import ToggleControl from '../base/SettingControl/ToggleControl.vue';

interface Props {
  icon?: Component;
  title: string;
  description?: string;
  descriptionDisplay?: 'info' | 'inline';
  modelValue: boolean;
  required?: boolean;
  disabled?: boolean;
}

defineProps<Props>();

const emit = defineEmits<{
  'update:modelValue': [value: boolean];
}>();
</script>

<template>
  <SettingItem
    :class="{ 'setting-disabled': disabled }"
    :icon="icon"
    :title="title"
    :description="description"
    :description-display="descriptionDisplay"
    :required="required"
  >
    <ToggleControl
      :model-value="modelValue"
      :disabled="disabled"
      :aria-label="title"
      @update:model-value="emit('update:modelValue', $event)"
    />
  </SettingItem>
</template>
