<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhCheckCircle, PhXCircle, PhWarning, PhInfo, PhX } from '@phosphor-icons/vue';

type ToastType = 'info' | 'success' | 'error' | 'warning';

interface Props {
  message: string;
  type?: ToastType;
  duration?: number;
}

const props = withDefaults(defineProps<Props>(), {
  type: 'info',
  duration: 3000,
});

const emit = defineEmits<{
  close: [];
}>();

const show = ref(true);
const { t } = useI18n();
let dismissTimer: ReturnType<typeof setTimeout> | undefined;

onMounted(() => {
  if (props.duration > 0) {
    dismissTimer = setTimeout(handleClose, props.duration);
  }
});

function handleClose() {
  clearTimeout(dismissTimer);
  show.value = false;
}

onBeforeUnmount(() => clearTimeout(dismissTimer));
</script>

<template>
  <Transition name="toast" appear @after-leave="emit('close')">
    <div v-if="show" class="overlay-popover toast" :data-type="type">
      <div class="toast-content" :role="type === 'error' ? 'alert' : 'status'">
        <PhCheckCircle
          v-if="type === 'success'"
          :size="18"
          weight="duotone"
          class="toast-icon"
          aria-hidden="true"
        />
        <PhXCircle
          v-else-if="type === 'error'"
          :size="18"
          weight="duotone"
          class="toast-icon"
          aria-hidden="true"
        />
        <PhWarning
          v-else-if="type === 'warning'"
          :size="18"
          weight="duotone"
          class="toast-icon"
          aria-hidden="true"
        />
        <PhInfo v-else :size="18" weight="duotone" class="toast-icon" aria-hidden="true" />
        <span class="min-w-0 flex-1 toast-message selectable-text">{{ message }}</span>
      </div>
      <button
        type="button"
        class="overlay-icon-button shrink-0"
        :aria-label="t('common.close')"
        @click="handleClose"
      >
        <PhX :size="15" aria-hidden="true" />
      </button>
    </div>
  </Transition>
</template>

<style scoped>
@reference "../../style.css";
.toast {
  @apply z-[60] flex items-start gap-2.5 px-2.5 py-1.5 text-sm;
  --toast-color: var(--ui-accent-text);
  max-width: min(28rem, calc(100vw - 2rem));
  background-image: radial-gradient(
    circle at 1.25rem 1.375rem,
    color-mix(in srgb, var(--toast-color) 10%, transparent),
    transparent 4rem
  );
}
.toast[data-type='success'] {
  --toast-color: var(--overlay-success);
}
.toast[data-type='error'] {
  --toast-color: var(--overlay-danger);
}
.toast[data-type='warning'] {
  --toast-color: var(--overlay-warning);
}
.toast-content {
  @apply flex flex-1 min-w-0 items-start gap-2 py-1.5;
}
.toast-icon {
  flex: none;
  color: var(--toast-color);
  margin-top: 1px;
}
.toast-message {
  user-select: text;
  -webkit-user-select: text;
  -moz-user-select: text;
  -ms-user-select: text;
  cursor: text;
  overflow-wrap: anywhere;
  word-break: break-word;
}
.toast-enter-active,
.toast-leave-active {
  transition:
    opacity 150ms ease,
    transform 150ms ease;
}
.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translateY(-5px);
}
@media (prefers-reduced-motion: reduce) {
  .toast-enter-active,
  .toast-leave-active {
    transition: none;
  }
}
</style>
