<script setup lang="ts">
import { PhDotsThree } from '@phosphor-icons/vue';
import { useI18n } from 'vue-i18n';

defineProps<{ subject: string }>();
const emit = defineEmits<{ open: [event: MouseEvent] }>();
const { t } = useI18n();
</script>

<template>
  <button
    type="button"
    class="context-trigger"
    aria-haspopup="menu"
    :aria-label="[t('common.contextMenu.label'), subject].join(' · ')"
    @click.stop="emit('open', $event)"
    @dblclick.stop
    @keydown.enter.stop
    @keydown.space.stop
  >
    <PhDotsThree :size="22" weight="bold" aria-hidden="true" />
  </button>
</template>

<style scoped>
.context-trigger {
  display: none;
}

@media (width < 768px), (pointer: coarse), (hover: none) {
  .context-trigger {
    display: inline-grid;
    flex: none;
    align-self: center;
    place-items: center;
    width: 44px;
    height: 44px;
    margin-block: -4px;
    color: var(--text-secondary);
    border-radius: var(--ui-radius-control);
    cursor: pointer;
  }

  .context-trigger:active {
    background-color: var(--ui-selected);
    color: var(--ui-accent-text);
  }
}
</style>
