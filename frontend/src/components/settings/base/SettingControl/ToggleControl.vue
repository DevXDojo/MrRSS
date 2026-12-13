<script setup lang="ts">
interface Props {
  modelValue: boolean;
  disabled?: boolean;
}

defineProps<Props>();

const emit = defineEmits<{
  'update:modelValue': [value: boolean];
}>();

function handleChange(event: Event) {
  const target = event.target as HTMLInputElement;
  emit('update:modelValue', target.checked);
}
</script>

<template>
  <input
    type="checkbox"
    class="toggle focus-visible:outline-2 focus-visible:outline-accent motion-reduce:transition-none motion-reduce:after:transition-none"
    :checked="modelValue"
    :disabled="disabled"
    @change="handleChange"
  />
</template>
