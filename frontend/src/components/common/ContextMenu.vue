<script setup lang="ts">
import {
  ref,
  onMounted,
  onUnmounted,
  computed,
  nextTick,
  watch,
  type Ref,
  type Component,
} from 'vue';
import {
  PhArrowBendLeftDown,
  PhArrowBendRightUp,
  PhArrowSquareOut,
  PhArrowsClockwise,
  PhArticle,
  PhBinoculars,
  PhCheckCircle,
  PhCircle,
  PhClockCountdown,
  PhCopy,
  PhDownloadSimple,
  PhEnvelope,
  PhEnvelopeOpen,
  PhEye,
  PhEyeSlash,
  PhFolderMinus,
  PhFolderSimple,
  PhGlobe,
  PhImage,
  PhList,
  PhLinkSimple,
  PhMagnifyingGlass,
  PhMagnifyingGlassPlus,
  PhPencil,
  PhPushPin,
  PhRssSimple,
  PhStar,
  PhTag,
  PhTextT,
  PhTrash,
} from '@phosphor-icons/vue';
import type { ContextMenuItem } from '@/types/context-menu';
import { useModalClose } from '@/composables/ui/useModalClose';

interface Props {
  items: ContextMenuItem[];
  x: number;
  y: number;
  label?: string;
  cancelLabel?: string;
  subject?: string;
  anchor?: HTMLElement | null;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  close: [];
  action: [action: string];
}>();

const menuRef: Ref<HTMLDivElement | null> = ref(null);
const adjustedPosition = ref({ top: 0, left: 0 });
let listenerTimer: ReturnType<typeof setTimeout>;
let opener: HTMLElement | null = null;

function restoreFocus() {
  opener?.focus({ preventScroll: true });
}

function dismiss() {
  restoreFocus();
  emit('close');
}
useModalClose(dismiss);

function handleKeyDown(event: KeyboardEvent) {
  if (event.isComposing || event.defaultPrevented) return;
  if (event.key === 'Escape') {
    event.preventDefault();
    event.stopPropagation();
    if (event.repeat) return;
    restoreFocus();
    emit('close');
    return;
  }

  const menu = menuRef.value;
  if (!menu?.contains(document.activeElement)) return;
  if (event.key === 'Tab') {
    restoreFocus();
    emit('close');
    return;
  }
  if (!['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(event.key)) return;
  event.preventDefault();
  event.stopPropagation();
  const actions = Array.from(menu.querySelectorAll<HTMLButtonElement>('button:not(:disabled)'))
    .filter((button) => getComputedStyle(button).display !== 'none');
  if (!actions.length) return;
  const current = actions.indexOf(document.activeElement as HTMLButtonElement);
  const direction = event.key === 'ArrowUp' ? -1 : 1;
  const last = actions.length - 1;
  let next = direction === -1 ? last : 0;
  if (event.key === 'End') next = last;
  if (current >= 0 && (event.key === 'ArrowDown' || event.key === 'ArrowUp')) {
    next = (current + direction + actions.length) % actions.length;
  }
  actions[next].focus();
}

// Keep runtime lookup limited to the icons used by built-in menus.
const iconComponents: Record<string, Component> = {
  PhArrowBendLeftDown,
  PhArrowBendRightUp,
  PhArrowSquareOut,
  PhArrowsClockwise,
  PhArticle,
  PhBinoculars,
  PhCheckCircle,
  PhCircle,
  PhClockCountdown,
  PhCopy,
  PhDownloadSimple,
  PhEnvelope,
  PhEnvelopeOpen,
  PhEye,
  PhEyeSlash,
  PhFolderMinus,
  PhFolderSimple,
  PhGlobe,
  PhImage,
  PhList,
  PhLinkSimple,
  PhMagnifyingGlass,
  PhMagnifyingGlassPlus,
  PhPencil,
  PhPushPin,
  PhRssSimple,
  PhStar,
  PhTag,
  PhTextT,
  PhTrash,
};

// Map old icon names to new component names
const iconMap: Record<string, string> = {
  'ph-link': 'PhLinkSimple',
  'ph-link-simple': 'PhLinkSimple',
  'ph-text-t': 'PhTextT',
  'ph-check-circle': 'PhCheckCircle',
  'ph-circle': 'PhCircle',
  'ph-globe': 'PhGlobe',
  'ph-pencil': 'PhPencil',
  'ph-trash': 'PhTrash',
  'ph-envelope': 'PhEnvelope',
  'ph-envelope-open': 'PhEnvelopeOpen',
  'ph-star': 'PhStar',
  'ph-article': 'PhArticle',
  'ph-eye': 'PhEye',
  'ph-eye-slash': 'PhEyeSlash',
  'ph-arrow-square-out': 'PhArrowSquareOut',
  'ph-clock-countdown': 'PhClockCountdown',
  'ph-arrow-bend-right-up': 'PhArrowBendRightUp',
  'ph-arrow-bend-left-down': 'PhArrowBendLeftDown',
  'ph-rss-simple': 'PhRssSimple',
  PhMagnifyingGlass: 'PhMagnifyingGlass',
  PhArrowsClockwise: 'PhArrowsClockwise',
  PhMagnifyingGlassPlus: 'PhMagnifyingGlassPlus',
  PhDownloadSimple: 'PhDownloadSimple',
};

// Get icon component from icon string
function getIconComponent(iconName?: string): Component | null {
  if (!iconName) return null;
  const componentName = iconMap[iconName] || iconName;
  return Object.prototype.hasOwnProperty.call(iconComponents, componentName)
    ? iconComponents[componentName]
    : null;
}

function handleClickOutside(event: MouseEvent) {
  if (
    menuRef.value &&
    event.target instanceof Node &&
    !menuRef.value.contains(event.target) &&
    !props.anchor?.contains(event.target)
  ) {
    if (event.target instanceof Element && event.target.closest('.context-backdrop')) restoreFocus();
    emit('close');
  }
}

// Adjust position to keep menu within viewport
function adjustMenuPosition() {
  nextTick(() => {
    if (!menuRef.value) {
      adjustedPosition.value = { top: props.y, left: props.x };
      return;
    }

    const menuRect = menuRef.value.getBoundingClientRect();
    const viewportWidth = window.innerWidth;
    const viewportHeight = window.innerHeight;

    const left = props.x + menuRect.width > viewportWidth - 10 ? props.x - menuRect.width : props.x;
    const top =
      props.y + menuRect.height > viewportHeight - 10 ? props.y - menuRect.height : props.y;
    const newLeft = Math.max(10, Math.min(left, viewportWidth - menuRect.width - 10));
    const newTop = Math.max(10, Math.min(top, viewportHeight - menuRect.height - 10));

    adjustedPosition.value = { top: newTop, left: newLeft };
  });
}

onMounted(() => {
  opener =
    props.anchor ?? (document.activeElement instanceof HTMLElement ? document.activeElement : null);
  adjustMenuPosition();
  window.addEventListener('resize', adjustMenuPosition);
  menuRef.value?.focus({ preventScroll: true });

  // Use setTimeout to avoid catching the event that opened the menu
  listenerTimer = setTimeout(() => {
    // Capture outside presses before card/detail overlays stop propagation.
    document.addEventListener('click', handleClickOutside, true);
    document.addEventListener('contextmenu', handleClickOutside, true);
  }, 0);
});

// Watch for position changes and re-adjust
watch(
  () => [props.x, props.y],
  () => {
    adjustMenuPosition();
  }
);

onUnmounted(() => {
  clearTimeout(listenerTimer);
  window.removeEventListener('resize', adjustMenuPosition);
  document.removeEventListener('click', handleClickOutside, true);
  document.removeEventListener('contextmenu', handleClickOutside, true);
});

function handleAction(item: ContextMenuItem) {
  if (item.disabled) return;
  restoreFocus();
  if (item.action) {
    emit('action', item.action);
  }
  emit('close');
}

const menuStyle = computed(() => ({
  top: `${adjustedPosition.value.top}px`,
  left: `${adjustedPosition.value.left}px`,
}));
</script>

<template>
  <div
    class="context-backdrop overlay-scrim fixed inset-0 z-[999]"
    aria-hidden="true"
    @contextmenu.prevent
  ></div>
  <div
    ref="menuRef"
    class="overlay-popover context-menu fixed z-[1000] overflow-y-auto overscroll-contain p-1.5 animate-fade-in"
    :style="menuStyle"
    role="menu"
    :aria-label="subject ? [label, subject].filter(Boolean).join(' · ') : label"
    tabindex="-1"
    @keydown="handleKeyDown"
    @keydown.enter.stop
    @keydown.space.stop
  >
    <div
      v-if="subject"
      aria-hidden="true"
      class="context-subject truncate px-2.5 py-1.5 text-xs font-semibold text-text-secondary"
      :title="subject"
    >
      {{ subject }}
    </div>
    <template v-for="(item, index) in items" :key="index">
      <hr v-if="item.separator" role="separator" class="overlay-divider mx-1 my-1 border-t" />
      <button
        v-else
        type="button"
        role="menuitem"
        tabindex="-1"
        class="overlay-menu-item"
        :class="{ 'is-danger': item.danger }"
        :disabled="item.disabled"
        @click="handleAction(item)"
      >
        <component
          :is="getIconComponent(item.icon)"
          v-if="item.icon && getIconComponent(item.icon)"
          :size="16"
          :weight="item.iconWeight || 'regular'"
          :class="['shrink-0', item.iconColor || (item.danger ? '' : 'text-text-secondary')]"
          aria-hidden="true"
        />
        <span class="min-w-0 break-words">{{ item.label }}</span>
      </button>
    </template>
    <button
      v-if="cancelLabel"
      class="context-cancel"
      type="button"
      role="menuitem"
      tabindex="-1"
      @click="dismiss"
    >
      {{ cancelLabel }}
    </button>
  </div>
</template>

<style scoped>
.context-menu {
  inline-size: min(16.5rem, calc(100vw - 20px));
  max-height: calc(100dvh - 20px);
}

.context-backdrop,
.context-cancel {
  display: none;
}

@media (width < 768px), (pointer: coarse), (hover: none) {
  .context-backdrop {
    display: block;
  }

  .context-menu {
    top: auto !important;
    left: 50% !important;
    translate: -50% 0;
    bottom: 0;
    inline-size: min(100%, 32rem);
    max-height: 82dvh;
    padding: 0.5rem 0.75rem env(safe-area-inset-bottom);
    border-radius: var(--overlay-dialog-radius) var(--overlay-dialog-radius) 0 0;
    box-shadow: var(--overlay-dialog-shadow);
  }

  .context-menu .context-subject {
    font-size: 0.9375rem;
    background: none;
    margin: 0;
  }

  .overlay-menu-item {
    min-height: 48px;
    font-size: 1rem;
    gap: 0.875rem;
  }

  .overlay-menu-item > svg {
    width: 1.25rem;
    height: 1.25rem;
  }

  .context-cancel {
    display: block;
    position: sticky;
    bottom: 0;
    width: 100%;
    min-height: 52px;
    border-top: 1px solid var(--ui-line);
    background: var(--overlay-paper);
    font-weight: 600;
    color: var(--ui-accent-text);
  }
}

.context-subject {
  padding-block: 0.625rem;
  margin-bottom: 0.375rem;
  background: linear-gradient(100deg, var(--ui-selected), var(--overlay-inset));
  color: var(--ui-heading);
  line-height: 1.4;
}

.overlay-menu-item:not(.is-danger):is(:hover, :focus-visible) > .text-text-secondary {
  color: var(--ui-accent-text);
}

.animate-fade-in {
  animation: fadeIn 0.1s ease-out;
}
@keyframes fadeIn {
  from {
    opacity: 0;
    transform: scale(0.985);
  }
  to {
    opacity: 1;
    transform: scale(1);
  }
}
</style>
