<script setup lang="ts">
import { ref } from 'vue';
import { PhDotsThree } from '@phosphor-icons/vue';
import { useI18n } from 'vue-i18n';
import BaseModal from '@/components/common/BaseModal.vue';

defineProps<{ overflow: boolean }>();
const { t } = useI18n();
const open = ref(false);

function onAction(event: MouseEvent) {
  if (event.target instanceof Element && event.target.closest('button:not(:disabled)')) {
    open.value = false;
  }
}
</script>

<template>
  <slot v-if="!overflow" />
  <template v-else>
    <button
      type="button"
      class="toolbar-button"
      :aria-label="t('article.toolbar.more')"
      aria-haspopup="dialog"
      :aria-expanded="open"
      @click="open = true"
    >
      <PhDotsThree :size="22" weight="bold" />
    </button>
    <Teleport to="body">
      <BaseModal
        v-if="open"
        size="sm"
        :title="t('article.toolbar.more')"
        class="reader-actions"
        max-height="82dvh"
        close-on-click-outside
        @close="open = false"
      >
        <div class="reader-options" @click="onAction">
          <slot />
        </div>
      </BaseModal>
    </Teleport>
  </template>
</template>

<style scoped>
.reader-options {
  padding: 0.25rem 0.75rem calc(0.75rem + env(safe-area-inset-bottom));
}

.reader-options :slotted(button) {
  width: 100%;
  height: auto;
  min-height: 48px;
  margin: 0;
  padding: 0.5rem;
  justify-content: flex-start;
  text-align: start;
  gap: 0.875rem;
}

.reader-options :slotted(button)::after {
  content: attr(title);
}

@media (width < 768px), (pointer: coarse) {
  .reader-actions {
    align-items: end;
    padding: 0;
  }

  .reader-actions :deep(.overlay-dialog) {
    margin: 0;
    max-width: 32rem;
    border-bottom-left-radius: 0;
    border-bottom-right-radius: 0;
  }
}
</style>
