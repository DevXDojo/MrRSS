<script setup lang="ts">
import { useI18n } from 'vue-i18n';
import { mobileControls } from '@/composables/ui/useReaderLayout';
import BaseModal from '@/components/common/BaseModal.vue';

defineEmits<{ close: [] }>();
const { t } = useI18n();
</script>

<template>
  <Teleport v-if="mobileControls" to="body">
    <BaseModal
      size="lg"
      mobile="page"
      body-class="px-4"
      :title="t('modal.feed.advanced')"
      @close="$emit('close')"
    >
      <slot />
      <template #footer>
        <button type="button" class="overlay-button overlay-primary w-full" @click="$emit('close')">
          {{ t('common.done') }}
        </button>
      </template>
    </BaseModal>
  </Teleport>
  <slot v-else />
</template>
