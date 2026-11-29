<script setup lang="ts">
import { computed } from 'vue';
import { PhSpinnerGap } from '@phosphor-icons/vue';

interface ButtonAction {
  label: string;
  type?: 'primary' | 'secondary' | 'danger' | 'ghost';
  disabled?: boolean;
  loading?: boolean;
  initialFocus?: boolean;
  onClick?: () => void;
}

interface Props {
  // Button alignment
  align?: 'left' | 'center' | 'right' | 'space-between';
  // Buttons configuration
  primaryButton?: ButtonAction;
  secondaryButton?: ButtonAction;
  dangerButton?: ButtonAction;
  // Additional classes
  class?: string;
  // Show as text (no background)
  textOnly?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  align: 'right',
  primaryButton: undefined,
  secondaryButton: undefined,
  dangerButton: undefined,
  class: '',
  textOnly: false,
});

const emit = defineEmits<{
  primaryClick: [];
  secondaryClick: [];
  dangerClick: [];
}>();

// Computed alignment classes
const alignClasses = computed(() => {
  const alignMap = {
    left: 'justify-start',
    center: 'justify-center',
    right: 'justify-end',
    'space-between': 'justify-between',
  };
  return alignMap[props.align];
});

// Button type classes
function getButtonClasses(type: NonNullable<ButtonAction['type']>) {
  return ['overlay-button', props.textOnly ? 'overlay-ghost' : `overlay-${type}`];
}

// Handle button clicks
function handlePrimaryClick() {
  if (!props.primaryButton?.disabled && !props.primaryButton?.loading) {
    if (props.primaryButton?.onClick) {
      props.primaryButton.onClick();
    }
    emit('primaryClick');
  }
}

function handleSecondaryClick() {
  if (!props.secondaryButton?.disabled && !props.secondaryButton?.loading) {
    if (props.secondaryButton?.onClick) {
      props.secondaryButton.onClick();
    }
    emit('secondaryClick');
  }
}

function handleDangerClick() {
  if (!props.dangerButton?.disabled && !props.dangerButton?.loading) {
    if (props.dangerButton?.onClick) {
      props.dangerButton.onClick();
    }
    emit('dangerClick');
  }
}
</script>

<template>
  <div :class="['flex flex-wrap items-center gap-2', alignClasses, props.class]">
    <!-- Left side buttons (for space-between alignment) -->
    <slot name="left"></slot>

    <button
      v-if="secondaryButton"
      type="button"
      :class="getButtonClasses(secondaryButton.type || 'secondary')"
      :disabled="secondaryButton.disabled || secondaryButton.loading"
      :data-dialog-focus="secondaryButton.initialFocus || undefined"
      @click="handleSecondaryClick"
    >
      <PhSpinnerGap v-if="secondaryButton.loading" :size="18" class="animate-spin" aria-hidden="true" />
      <span :class="secondaryButton.loading ? 'sr-only' : ''">{{ secondaryButton.label }}</span>
    </button>

    <!-- Danger button -->
    <button
      v-if="dangerButton"
      type="button"
      :class="getButtonClasses('danger')"
      :disabled="dangerButton.disabled || dangerButton.loading"
      @click="handleDangerClick"
    >
      <PhSpinnerGap v-if="dangerButton.loading" :size="18" class="animate-spin" aria-hidden="true" />
      <span :class="dangerButton.loading ? 'sr-only' : ''">{{ dangerButton.label }}</span>
    </button>

    <button
      v-if="primaryButton"
      type="button"
      :class="getButtonClasses(primaryButton.type || 'primary')"
      :disabled="primaryButton.disabled || primaryButton.loading"
      :data-dialog-focus="primaryButton.initialFocus || undefined"
      @click="handlePrimaryClick"
    >
      <PhSpinnerGap v-if="primaryButton.loading" :size="18" class="animate-spin" aria-hidden="true" />
      <span :class="primaryButton.loading ? 'sr-only' : ''">{{ primaryButton.label }}</span>
    </button>

    <!-- Right side buttons (custom content) -->
    <slot name="right"></slot>
  </div>
</template>
