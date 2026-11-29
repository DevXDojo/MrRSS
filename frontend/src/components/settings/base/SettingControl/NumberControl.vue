<script setup lang="ts">
import { ref, watch } from 'vue';

interface Props {
  modelValue: number;
  min?: number;
  max?: number;
  step?: number;
  suffix?: string;
  placeholder?: string;
  disabled?: boolean;
  error?: boolean;
  updateOnInput?: boolean;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  'update:modelValue': [value: number];
}>();

// Local state for the input
const inputValue = ref(props.modelValue);

// Watch for prop changes
watch(
  () => props.modelValue,
  (newValue) => {
    inputValue.value = newValue;
  },
  { immediate: true }
);

function handleInput(event: Event) {
  const target = event.target as HTMLInputElement;
  inputValue.value = parseFloat(target.value) || 0;
  if (props.updateOnInput) emit('update:modelValue', inputValue.value);
}

function handleChange(event: Event) {
  if (!props.updateOnInput) {
    inputValue.value = parseFloat((event.target as HTMLInputElement).value) || 0;
    emit('update:modelValue', inputValue.value);
  }
}
</script>

<template>
  <div class="input-field number-control" :class="{ 'border-red-500': error, 'opacity-50': disabled }">
    <input
      class="number-input"
      type="number"
      :value="inputValue"
      :min="min"
      :max="max"
      :step="step"
      :placeholder="placeholder"
      :disabled="disabled"
      @input="handleInput"
      @change="handleChange"
    />
    <span v-if="suffix" class="number-unit">
      {{ suffix }}
    </span>
  </div>
</template>

<style scoped>
@reference "../../../../style.css";
.number-control {
  @apply flex shrink-0 items-center gap-1 border border-border bg-bg-secondary px-2 text-sm text-text-primary transition-colors focus-within:border-accent;
  width: var(--setting-number-width, 7.25rem);
  min-height: var(--ui-control-height);
  border-radius: var(--ui-radius-control);
}

.number-input:disabled {
  @apply cursor-not-allowed;
}

.number-input {
  @apply min-w-0 flex-1 border-0 bg-transparent p-0 text-start outline-none tabular-nums;
  width: 0;
}

.number-unit {
  @apply shrink-0 text-xs text-text-secondary;
}

/* Remove number input spinners */
.number-input::-webkit-outer-spin-button,
.number-input::-webkit-inner-spin-button {
  -webkit-appearance: none;
  margin: 0;
}

.number-input[type='number'] {
  -moz-appearance: textfield;
}
</style>
