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
    class="toggle"
    :checked="modelValue"
    :disabled="disabled"
    @change="handleChange"
  />
</template>

<style scoped>
@reference "../../../../style.css";
.toggle {
  @apply relative h-5 w-9 shrink-0 cursor-pointer appearance-none rounded-full border border-border bg-bg-tertiary transition-colors;
}

.toggle:checked {
  border-color: var(--accent-fill);
  background: var(--accent-fill);
}

.toggle:disabled {
  @apply opacity-50 cursor-not-allowed;
}

.toggle::after {
  content: '';
  @apply absolute top-0.5 left-0.5 w-3.5 h-3.5 bg-white rounded-full shadow-sm transition-transform;
}

.toggle:checked::after {
  transform: translateX(1rem);
}

.toggle:focus-visible {
  outline: 2px solid var(--accent-color);
  outline-offset: 2px;
}

@media (prefers-reduced-motion: reduce) {
  .toggle, .toggle::after { transition: none; }
}
</style>
