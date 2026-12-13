<script setup lang="ts">
defineOptions({ inheritAttrs: false });

interface Props {
  modelValue: string;
  type?: 'text' | 'password' | 'email' | 'url';
  placeholder?: string;
  disabled?: boolean;
  error?: boolean | string;
  required?: boolean;
  width?: string;
}

defineProps<Props>();

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();

function handleInput(event: Event) {
  const target = event.target as HTMLInputElement;
  emit('update:modelValue', target.value);
}

const widthClass = (width?: string) => {
  switch (width) {
    case 'sm':
      return 'w-20 sm:w-24';
    case 'md':
      return 'w-36 sm:w-48';
    case 'lg':
      return 'w-48 sm:w-64';
    default:
      return width || 'w-32 sm:w-48';
  }
};
</script>

<template>
  <input
    v-bind="$attrs"
    class="input-field"
    :class="[
      widthClass(width),
      {
        'opacity-50 cursor-not-allowed': disabled,
      },
    ]"
    :type="type"
    :value="modelValue"
    :placeholder="placeholder"
    :disabled="disabled"
    :required="required"
    :aria-invalid="Boolean(error) || undefined"
    @input="handleInput"
  />
  <div
    v-if="typeof error === 'string' && error"
    class="mt-1 wrap-anywhere text-xs text-[var(--overlay-danger)]"
  >
    {{ error }}
  </div>
</template>
