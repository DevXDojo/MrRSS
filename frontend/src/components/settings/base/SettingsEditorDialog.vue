<script setup lang="ts">
import { onMounted, useId, useTemplateRef } from 'vue';
import { useI18n } from 'vue-i18n';
import BaseModal from '@/components/common/BaseModal.vue';
import { LARGE_MODAL_Z_INDEX } from '@/composables/ui/useModalClose';

defineProps<{ title: string; busy?: boolean; beforeClose: () => Promise<boolean> }>();
defineEmits<{ close: [] }>();

const titleId = useId();
const { t } = useI18n();
const heading = useTemplateRef<HTMLElement>('heading');
const root = useTemplateRef<HTMLElement>('root');

onMounted(() => {
  heading.value?.focus({ preventScroll: true });
});

function keepFocus(event: KeyboardEvent) {
  if (event.key !== 'Tab') return;
  const controls = Array.from(
    root.value?.querySelectorAll<HTMLElement>(
      'button, a[href], input, select, textarea, [tabindex]'
    ) ?? []
  ).filter(
    (control) =>
      control.tabIndex >= 0 && !control.matches(':disabled') && control.getClientRects().length > 0
  );
  const first = controls[0];
  const last = controls.at(-1);
  if (!first || !last) {
    event.preventDefault();
  } else if (
    event.shiftKey &&
    (document.activeElement === first || document.activeElement === heading.value)
  ) {
    event.preventDefault();
    last.focus();
  } else if (!event.shiftKey && document.activeElement === last) {
    event.preventDefault();
    first.focus();
  }
}
</script>

<template>
  <Teleport to="body">
    <div ref="root" data-settings-editor @keydown="keepFocus">
      <BaseModal
        :title="title"
        :labelled-by="titleId"
        :close-label="t('common.close')"
        :z-index="LARGE_MODAL_Z_INDEX + 10"
        :before-close="beforeClose"
        :loading="busy"
        container-class="rounded-2xl!"
        size="2xl"
        @close="$emit('close')"
      >
        <template #header>
          <h3 :id="titleId" ref="heading" class="text-base font-semibold sm:text-lg" tabindex="-1">
            {{ title }}
          </h3>
        </template>
        <div class="settings-editor-body"><slot /></div>
        <template #footer>
          <div class="flex flex-wrap items-center justify-end gap-2"><slot name="footer" /></div>
        </template>
      </BaseModal>
    </div>
  </Teleport>
</template>

<style scoped>
@reference "../../../style.css";

.settings-editor-body {
  @apply min-w-0 bg-bg-secondary p-3 sm:p-5;
  container: settings-pane / inline-size;
  --setting-row-height: 2.75rem;
}
</style>
