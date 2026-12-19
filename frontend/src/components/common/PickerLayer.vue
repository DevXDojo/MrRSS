<script setup lang="ts">
import { useI18n } from 'vue-i18n';
import BaseModal from './BaseModal.vue';

defineProps<{
  sheet: boolean;
  target: string | HTMLElement;
  disabled?: boolean;
  title: string;
  multiple?: boolean;
}>();
defineEmits<{ close: [] }>();
const { t } = useI18n();
</script>

<template>
  <Teleport v-if="sheet" to="body">
    <BaseModal
      size="md"
      class="picker-sheet"
      :title="title"
      close-on-click-outside
      @close="$emit('close')"
    >
      <slot />
      <template v-if="multiple" #footer>
        <button type="button" class="overlay-button overlay-primary w-full" @click="$emit('close')">
          {{ t('common.done') }}
        </button>
      </template>
    </BaseModal>
  </Teleport>
  <Teleport v-else :to="target" :disabled="disabled"><slot /></Teleport>
</template>

<style scoped>
.picker-sheet :deep(.overlay-popover) {
  border: 0;
  border-radius: 0;
  box-shadow: none;
  max-height: none;
  overflow: visible;
}

.picker-sheet :deep(.select-option) {
  min-height: 48px;
  padding-inline: 0.875rem;
  font-size: 0.9375rem;
  overflow-wrap: anywhere;
}

.picker-sheet :deep(.select-option .truncate) {
  white-space: normal;
}

.picker-sheet :deep(.select-search input) {
  min-height: 48px;
}
</style>
