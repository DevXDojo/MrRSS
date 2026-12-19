<script setup lang="ts">
import { ref, watch } from 'vue';
import { PhMinus, PhPlus } from '@phosphor-icons/vue';
import { useI18n } from 'vue-i18n';

interface Props {
  modelValue: number;
  min?: number;
  max?: number;
  step?: number;
  stepper?: boolean;
  suffix?: string;
  placeholder?: string;
  disabled?: boolean;
  error?: boolean;
  updateOnInput?: boolean;
}

const props = defineProps<Props>();
const { t } = useI18n();

const emit = defineEmits<{
  'update:modelValue': [value: number];
}>();

// Local state for the input
const inputValue = ref(props.modelValue);

function adjust(direction: number) {
  const next = Number((inputValue.value + direction * (props.step ?? 1)).toFixed(6));
  inputValue.value = Math.min(props.max ?? Infinity, Math.max(props.min ?? -Infinity, next));
  emit('update:modelValue', inputValue.value);
}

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
  <div class="input-field number-control" :class="{ 'border-red-500': error, 'opacity-50': disabled, stepper }">
    <button v-if="stepper" type="button" :aria-label="t('common.decrease')"
      :disabled="disabled || (min !== undefined && inputValue <= min)" @click="adjust(-1)">
      <PhMinus :size="17" />
    </button>
    <input
      class="number-input"
      type="number"
      :inputmode="step && step < 1 ? 'decimal' : 'numeric'"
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
    <button v-if="stepper" type="button" :aria-label="t('common.increase')"
      :disabled="disabled || (max !== undefined && inputValue >= max)" @click="adjust(1)">
      <PhPlus :size="17" />
    </button>
  </div>
</template>

<style scoped>
@reference "../../../../style.css";
.number-control {
  @apply flex shrink-0 items-center gap-1;
  width: var(--setting-number-width, 7.25rem);
}

.stepper button { display: none; }

@media (width < 768px), (pointer: coarse) {
  .stepper {
    padding: 0;
    gap: 0;
    width: 9.75rem;
    max-width: 100%;
  }
  .stepper button {
    display: grid;
    place-items: center;
    width: 44px;
    height: 44px;
    color: var(--ui-accent-text);
  }
  .stepper button:disabled { opacity: 0.35; }
  .stepper input:only-of-type { text-align: center; }
}

.number-input:disabled {
  @apply cursor-not-allowed;
}

.number-input {
  @apply min-w-0 flex-1 border-0 bg-transparent p-0 text-end outline-none tabular-nums;
  width: 0;
}

.number-unit {
  @apply shrink-0 ms-0.5 text-xs text-text-secondary;
}

.number-control:focus-within .number-unit {
  color: var(--ui-accent-text);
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
