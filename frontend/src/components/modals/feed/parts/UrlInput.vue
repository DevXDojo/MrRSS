<script setup lang="ts">
import { computed, ref, useId, useTemplateRef, watch } from 'vue';
import { useI18n } from 'vue-i18n';

interface Props {
  modelValue: string;
  mode: 'add' | 'edit';
  isInvalid?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  isInvalid: false,
});

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();

const { t } = useI18n();

// Local input value for handling
const localValue = ref(props.modelValue);
const input = useTemplateRef<HTMLInputElement>('input');
const inputId = useId();
defineExpose({ focus: () => input.value?.focus() });

// Sync with props.modelValue
watch(
  () => props.modelValue,
  (newValue) => {
    localValue.value = newValue;
  }
);

// Dynamic placeholder
const inputPlaceholder = computed(() => {
  return t('setting.rsshub.urlPlaceholder');
});

// Handle input event - just update local value
function handleInput(event: Event) {
  const target = event.target as HTMLInputElement;
  localValue.value = target.value;
  emit('update:modelValue', target.value);
}
</script>

<template>
  <div>
    <label :for="inputId" class="mb-1 block text-sm font-medium"
      >{{ t('modal.feed.rssUrl') }}
      <span v-if="props.mode === 'add'" class="text-red-500">*</span></label
    >
    <input
      v-model="localValue"
      :id="inputId"
      ref="input"
      type="text"
      inputmode="url"
      :data-dialog-focus="mode === 'add' || undefined"
      required
      :placeholder="inputPlaceholder"
      class="input-field"
      :aria-invalid="(Boolean(localValue) && props.isInvalid) || undefined"
      @input="handleInput"
    />
  </div>
</template>

<style scoped>
@reference "../../../../style.css";
.input-field {
  @apply w-full p-2 sm:p-2.5 border border-border rounded-md bg-bg-tertiary text-text-primary text-xs sm:text-sm focus:border-accent focus:outline-none transition-colors;
}
.input-field[aria-invalid='true'] {
  border-color: var(--overlay-danger);
}
</style>
