<script setup lang="ts">
import { computed, ref, useId, useTemplateRef, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhLinkSimple } from '@phosphor-icons/vue';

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
      <span v-if="props.mode === 'add'" class="text-[var(--overlay-danger)]">*</span></label
    >
    <div class="group relative">
      <PhLinkSimple
        :size="17"
        class="pointer-events-none absolute top-1/2 start-3 -translate-y-1/2 opacity-90 group-focus-within:opacity-100"
        :class="
          localValue && props.isInvalid
            ? 'text-[var(--overlay-danger)] opacity-100'
            : 'text-text-secondary group-focus-within:text-[var(--ui-accent-text)]'
        "
        aria-hidden="true"
      />
      <input
        v-model="localValue"
        :id="inputId"
        ref="input"
        type="text"
        inputmode="url"
        autocomplete="url"
        :spellcheck="false"
        required
        :placeholder="inputPlaceholder"
        class="input-field w-full ps-10 pe-3"
        :aria-invalid="(Boolean(localValue) && props.isInvalid) || undefined"
        @input="handleInput"
      />
    </div>
  </div>
</template>
