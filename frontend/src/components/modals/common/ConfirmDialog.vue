<script setup lang="ts">
import { useI18n } from 'vue-i18n';
import { useId } from 'vue';
import BaseModal from '@/components/common/BaseModal.vue';
import ModalFooter from '@/components/common/ModalFooter.vue';

interface Props {
  title?: string;
  message: string;
  confirmText?: string;
  cancelText?: string;
  isDanger?: boolean;
}

withDefaults(defineProps<Props>(), {
  title: 'Confirm',
  confirmText: undefined,
  cancelText: undefined,
  isDanger: false,
});

const { t } = useI18n();
const messageId = useId();

const emit = defineEmits<{
  confirm: [];
  cancel: [];
  close: [];
}>();

// Use i18n translations if not provided
const getConfirmText = (customText?: string) => customText || t('common.confirm');
const getCancelText = (customText?: string) => customText || t('common.cancel');

function handleConfirm() {
  emit('confirm');
  emit('close');
}

function handleCancel() {
  emit('cancel');
  emit('close');
}

</script>

<template>
  <BaseModal
    :title="title"
    :described-by="messageId"
    :closable="false"
    :tone="isDanger ? 'danger' : 'default'"
    size="md"
    :z-index="150"
    @close="handleCancel"
  >
    <!-- Body -->
    <div class="px-4 py-3 sm:px-5 sm:py-4">
      <p :id="messageId" class="m-0 whitespace-pre-line break-words text-sm leading-relaxed text-text-primary">{{ message }}</p>
    </div>

    <!-- Footer -->
    <template #footer>
      <ModalFooter
        :secondary-button="{
          label: getCancelText(cancelText),
          initialFocus: isDanger,
          onClick: handleCancel,
        }"
        :primary-button="{
          label: getConfirmText(confirmText),
          type: isDanger ? 'danger' : 'primary',
          initialFocus: !isDanger,
          onClick: handleConfirm,
        }"
      />
    </template>
  </BaseModal>
</template>

<style scoped></style>
