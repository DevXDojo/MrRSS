<script setup lang="ts">
import { computed, ref, useId, useTemplateRef } from 'vue';
import { PhX } from '@phosphor-icons/vue';
import { useI18n } from 'vue-i18n';
import { useModalClose } from '@/composables/ui/useModalClose';
import { useDialogFocus } from '@/composables/ui/useDialogFocus';

interface Props {
  // Title
  title?: string;
  // Size presets
  size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl' | '2xl' | '3xl' | '4xl' | 'full';
  // Custom width (overrides size)
  width?: string;
  // Custom max width
  maxWidth?: string;
  // Height control
  height?: 'auto' | 'full' | string;
  // Maximum height (default: 90vh)
  maxHeight?: string;
  // z-index (default: 50)
  zIndex?: number;
  // Show close button in header (default: true)
  closable?: boolean;
  // Close on click outside (default: false)
  closeOnClickOutside?: boolean;
  // Show footer (default: false)
  showFooter?: boolean;
  // Custom classes
  containerClass?: string;
  headerClass?: string;
  bodyClass?: string;
  footerClass?: string;
  // Animation
  animation?: boolean;
  // Loading state
  loading?: boolean;
  beforeClose?: () => boolean | Promise<boolean>;
  labelledBy?: string;
  describedBy?: string;
  closeLabel?: string;
  tone?: 'default' | 'danger';
}

const props = withDefaults(defineProps<Props>(), {
  title: '',
  size: 'md',
  width: undefined,
  maxWidth: undefined,
  height: 'auto',
  maxHeight: '90vh',
  zIndex: 50,
  closable: true,
  closeOnClickOutside: false,
  showFooter: false,
  containerClass: '',
  headerClass: '',
  bodyClass: '',
  footerClass: '',
  animation: true,
  loading: false,
  tone: 'default',
});

const { t } = useI18n();
const titleId = useId();

const emit = defineEmits<{
  close: [];
}>();

// Modal close handling
const backdrop = useTemplateRef<HTMLElement>('backdrop');
const { zIndex, isTop } = useModalClose(() => handleClose(), props.zIndex);
useDialogFocus(backdrop, isTop);

// Track if modal is open
const isOpen = ref(true);
let closePending = false;

// Computed size classes
const sizeClasses = computed(() => {
  if (props.width) return '';

  const sizeMap = {
    xs: 'max-w-xs',
    sm: 'max-w-sm',
    md: 'max-w-md',
    lg: 'max-w-lg',
    xl: 'max-w-xl',
    '2xl': 'max-w-2xl',
    '3xl': 'max-w-3xl',
    '4xl': 'max-w-4xl',
    full: 'max-w-full',
  };

  return sizeMap[props.size];
});

// Computed container styles
const containerStyles = computed(() => {
  const styles: Record<string, string> = {};

  // Handle custom width
  if (props.width) {
    styles.width = props.width;
  }

  // Handle custom maxWidth
  if (props.maxWidth) {
    styles.maxWidth = props.maxWidth;
  }

  // Handle height - for 'full' use 100% on mobile, auto with max-height on desktop
  if (props.height === 'full') {
    styles.height = '100vh';
    // Add max-height for desktop
    if (props.maxHeight) {
      styles.maxHeight = props.maxHeight;
    } else {
      styles.maxHeight = '90vh';
    }
  } else if (props.height && props.height !== 'auto') {
    styles.height = props.height;
  }

  // Handle custom maxHeight (only apply if explicitly provided)
  if (props.maxHeight) {
    styles.maxHeight = props.maxHeight;
  }

  return styles;
});

// Computed container classes
const containerSizeClasses = computed(() => {
  const classes = ['w-full', 'mx-2', 'sm:mx-4'];

  if (!props.width && !props.maxWidth) {
    classes.push(sizeClasses.value);
  }

  // Handle height class
  if (props.height === 'full') {
    classes.push('h-full');
  }

  return classes;
});

// Handle close
async function handleClose() {
  if (props.loading || closePending) return;
  if (props.beforeClose) {
    closePending = true;
    try {
      if (!(await props.beforeClose())) return;
    } finally {
      closePending = false;
    }
  }
  isOpen.value = false;
  emit('close');
}

// Handle click outside
function handleBackdropClick() {
  // Only close if explicitly enabled via closeOnClickOutside prop
  if (props.closeOnClickOutside && !props.loading) {
    handleClose();
  }
}

</script>

<template>
  <div
    ref="backdrop"
    :class="[
      'overlay-scrim fixed inset-0 flex items-center justify-center p-2 sm:p-4',
    ]"
    :style="{ zIndex }"
    :data-modal-backdrop="closeOnClickOutside ? 'true' : undefined"
    :data-modal-open="isOpen ? 'true' : undefined"
    @click.self="handleBackdropClick"
  >
    <div
      :class="[
        'overlay-surface overlay-dialog min-w-0 overflow-hidden flex flex-col',
        { 'modal-entrance': animation },
        containerSizeClasses,
        containerClass,
      ]"
      :style="containerStyles"
      role="dialog"
      tabindex="-1"
      aria-modal="true"
      :aria-labelledby="labelledBy || (title || $slots.header ? titleId : undefined)"
      :aria-describedby="describedBy"
      @click.stop
    >
      <!-- Header -->
      <div
        v-if="title || $slots.header || closable"
        :class="[
          'overlay-heading overlay-dialog-header flex justify-between items-center shrink-0',
          {
            'modal-danger-header': tone === 'danger',
            'modal-compact-header': size === 'xs' || size === 'sm' || size === 'md',
          },
          headerClass,
        ]"
      >
        <div v-if="title || $slots.header" :id="labelledBy ? undefined : titleId" class="min-w-0">
          <slot name="header">
            <h3
              class="m-0 wrap-anywhere text-balance text-base font-semibold tracking-tight text-text-primary sm:text-lg"
            >
              {{ title }}
            </h3>
          </slot>
        </div>
        <button
          v-if="closable && !loading"
          type="button"
          class="overlay-icon-button ms-auto"
          :aria-label="closeLabel || t('common.close')"
          @click="handleClose"
        >
          <PhX :size="18" aria-hidden="true" />
        </button>
      </div>

      <!-- Body -->
      <div
        :class="['min-h-0 flex-1 overflow-y-auto overscroll-contain', title || $slots.header ? '' : 'p-4 sm:p-6', bodyClass]"
      >
        <slot></slot>
      </div>

      <!-- Footer -->
      <div
        v-if="showFooter || $slots.footer"
        :class="[
          'overlay-dialog-footer shrink-0',
          footerClass,
        ]"
      >
        <slot name="footer"></slot>
      </div>
    </div>
  </div>
</template>

<style scoped>
.modal-danger-header h3 {
  color: var(--overlay-danger);
}

@media (prefers-reduced-motion: no-preference) {
  .modal-entrance {
    animation: modalFadeIn 150ms ease-out;
  }
}

@keyframes modalFadeIn {
  from {
    transform: translateY(5px);
    opacity: 0;
  }
  to {
    transform: translateY(0);
    opacity: 1;
  }
}
</style>
