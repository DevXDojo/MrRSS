<script setup lang="ts">
interface Props {
  modelValue: string;
  placeholder?: string;
  disabled?: boolean;
  error?: boolean;
  rows?: number;
  resize?: boolean;
  fontMono?: boolean;
  compact?: boolean;
}

withDefaults(defineProps<Props>(), {
  placeholder: '',
  rows: 3,
  resize: false,
  fontMono: false,
});

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();

function handleInput(event: Event) {
  const target = event.target as HTMLTextAreaElement;
  emit('update:modelValue', target.value);
}
</script>

<template>
  <textarea
    class="input-field textarea"
    :class="[
      { 'border-red-500': error, 'opacity-50 cursor-not-allowed': disabled },
      { 'resize-none': !resize },
      { 'font-mono': fontMono },
      { 'textarea-compact': compact },
    ]"
    :value="modelValue"
    :placeholder="placeholder"
    :disabled="disabled"
    :rows="rows"
    @input="handleInput"
  />
</template>

<style scoped>
@reference "../../../../style.css";
.input-field {
  @apply p-1.5 sm:p-2.5 border border-border bg-bg-secondary text-text-primary focus:border-accent focus:outline-none transition-colors text-xs sm:text-sm;
  border-radius: var(--ui-radius-control);
}

.input-field:disabled {
  @apply cursor-not-allowed;
}

.textarea {
  @apply block w-full;
}

.textarea::placeholder {
  @apply text-text-secondary;
}

@media (min-width: 760px) and (pointer: fine) {
  .textarea-compact {
    @apply resize-y px-2 py-1.5;
    height: 3.75rem;
    min-height: 3.25rem;
  }
}
</style>
