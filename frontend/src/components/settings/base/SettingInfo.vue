<script setup lang="ts">
import { mobileControls } from '@/composables/ui/useReaderLayout';
import { PhInfo } from '@phosphor-icons/vue';
import { nextTick, onUnmounted, ref, useId, useTemplateRef } from 'vue';
import { useI18n } from 'vue-i18n';
import { notificationZIndex } from '@/composables/ui/useModalClose';

defineProps<{ label: string }>();

const { t } = useI18n();
const tooltipId = useId();
const trigger = useTemplateRef<HTMLButtonElement>('trigger');
const tooltip = useTemplateRef<HTMLDivElement>('tooltip');
const visible = ref(false);
const position = ref<{ left: string; top: string }>();
let hideTimer: ReturnType<typeof setTimeout> | undefined;

function cancelHide() {
  clearTimeout(hideTimer);
}

function hide() {
  cancelHide();
  visible.value = false;
  position.value = undefined;
  window.removeEventListener('keydown', onKeydown, true);
  window.removeEventListener('pointerdown', onOutsidePointer, true);
  window.removeEventListener('scroll', hide, true);
  window.removeEventListener('resize', hide);
}

function scheduleHide(event: PointerEvent) {
  if (event.pointerType === 'touch') return;
  cancelHide();
  hideTimer = setTimeout(hide, 120);
}

function onKeydown(event: KeyboardEvent) {
  if (event.key !== 'Escape') return;
  event.preventDefault();
  event.stopPropagation();
  hide();
}

function onOutsidePointer(event: PointerEvent) {
  if (
    event.target instanceof Node &&
    !trigger.value?.contains(event.target) &&
    !tooltip.value?.contains(event.target)
  )
    hide();
}

async function show() {
  cancelHide();
  if (visible.value) return;
  visible.value = true;
  window.addEventListener('keydown', onKeydown, true);
  window.addEventListener('pointerdown', onOutsidePointer, true);
  window.addEventListener('scroll', hide, true);
  window.addEventListener('resize', hide);

  await nextTick();
  if (!visible.value || !trigger.value || !tooltip.value) return;
  const anchor = trigger.value.getBoundingClientRect();
  const box = tooltip.value.getBoundingClientRect();
  const gap = 6;
  const inset = 8;
  const left = Math.max(inset, Math.min(anchor.left, window.innerWidth - box.width - inset));
  const below = anchor.bottom + gap;
  const top =
    below + box.height <= window.innerHeight - inset
      ? below
      : Math.max(inset, anchor.top - box.height - gap);
  position.value = { left: `${left}px`, top: `${top}px` };
}

function onPointerEnter(event: PointerEvent) {
  if (event.pointerType !== 'touch') void show();
}

function onFocus(event: FocusEvent) {
  if ((event.currentTarget as HTMLElement).matches(':focus-visible')) void show();
}

function onClick(event: MouseEvent) {
  if ('pointerType' in event && event.pointerType === 'touch' && visible.value) hide();
  else void show();
}

onUnmounted(hide);
</script>

<template>
  <span v-if="mobileControls && $slots.label && !$slots.icon" class="min-w-0">
    <slot name="label" />
    <span class="block mt-1 text-xs leading-relaxed font-normal wrap-anywhere text-text-secondary"><slot /></span>
  </span>
  <span v-else class="setting-info">
    <slot name="label" />
    <button
      ref="trigger"
      type="button"
      class="setting-info-trigger"
      :aria-label="t('setting.helpFor', { title: label })"
      :aria-describedby="tooltipId"
      @pointerenter="onPointerEnter"
      @pointerleave="scheduleHide"
      @focus="onFocus"
      @blur="hide"
      @click="onClick"
    >
      <slot name="icon">
        <PhInfo :size="14" aria-hidden="true" class="setting-info-icon" />
      </slot>
    </button>
    <Teleport to="body">
      <div
        :hidden="!visible"
        :id="tooltipId"
        ref="tooltip"
        role="tooltip"
        class="overlay-popover setting-info-text"
        :style="{
          ...position,
          visibility: position ? undefined : 'hidden',
          zIndex: notificationZIndex,
        }"
        @pointerenter="cancelHide"
        @pointerleave="scheduleHide"
      >
        <slot />
      </div>
    </Teleport>
  </span>
</template>

<style scoped>
@reference "../../../style.css";
.setting-info {
  @apply inline-flex min-w-0 max-w-full items-center gap-1;
}

.setting-info-trigger {
  @apply inline-grid size-5 shrink-0 cursor-pointer place-items-center rounded-full text-text-secondary hover:bg-[var(--ui-selected)] hover:text-[var(--ui-accent-text)] focus-visible:bg-[var(--ui-selected)] focus-visible:text-[var(--ui-accent-text)];
}

.setting-info-text {
  @apply fixed w-max wrap-anywhere px-3 py-2 text-xs font-normal leading-relaxed;
  border-radius: var(--ui-radius-control);
  max-width: min(21rem, calc(100vw - 1rem));
}
@media (width < 768px), (pointer: coarse) {
  .setting-info-trigger { width: 36px; height: 36px; margin-block: -0.25rem; }
  .setting-info-icon { width: 17px; height: 17px; }
  .setting-info-text { font-size: 0.875rem; }
}
</style>
