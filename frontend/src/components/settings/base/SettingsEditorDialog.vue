<script setup lang="ts">
import { useId } from 'vue';
import { useI18n } from 'vue-i18n';
import BaseModal from '@/components/common/BaseModal.vue';
import { LARGE_MODAL_Z_INDEX } from '@/composables/ui/useModalClose';

defineProps<{ title: string; busy?: boolean; beforeClose: () => Promise<boolean> }>();
defineEmits<{ close: [] }>();

const titleId = useId();
const { t } = useI18n();
</script>

<template>
  <Teleport to="body">
    <div data-settings-editor>
      <BaseModal
        :title="title"
        :labelled-by="titleId"
        :close-label="t('common.close')"
        :z-index="LARGE_MODAL_Z_INDEX + 10"
        :before-close="beforeClose"
        :loading="busy"
        size="2xl"
        @close="$emit('close')"
      >
        <template #header>
          <h3 :id="titleId" class="text-base font-semibold tracking-tight sm:text-lg">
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
  @apply min-w-0 px-4 py-3 sm:px-5 sm:py-4;
  container: settings-pane / inline-size;
  --setting-row-height: 2.75rem;
}

.settings-editor-body :deep(:is(input, textarea, button)) {
  scroll-margin-block: 0.75rem;
}
</style>
