<script setup lang="ts">
import { useI18n } from 'vue-i18n';

interface Props {
  onClick: () => void;
}

defineProps<Props>();

const { t } = useI18n();
</script>

<template>
  <button
    class="js-article-chat-button fixed bottom-12 right-3 size-10 sm:right-6 sm:size-12 cursor-pointer rounded-full border-2 border-bg-primary shadow-[var(--ui-shadow)] motion-safe:transition-transform motion-safe:hover:scale-105 z-40 overflow-hidden"
    :title="t('article.chat.aiChat')"
    @click="onClick"
  >
    <img src="/assets/logo-circle.png" alt="" class="w-full h-full object-cover" />
  </button>
</template>
