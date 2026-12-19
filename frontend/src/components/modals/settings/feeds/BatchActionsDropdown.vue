<script setup lang="ts">
import { computed, ref, useTemplateRef } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhDotsThree } from '@phosphor-icons/vue';
import ContextMenu from '@/components/common/ContextMenu.vue';

defineProps<{ disabled?: boolean }>();
const emit = defineEmits<{
  move: [];
  'add-tags': [];
  'set-image-mode': [];
  'unset-image-mode': [];
}>();

const { t } = useI18n();
const trigger = useTemplateRef<HTMLButtonElement>('trigger');
const position = ref<{ x: number; y: number } | null>(null);
const items = computed(() => [
  { label: t('common.action.moveSelected'), action: 'move', icon: 'PhFolderSimple' },
  { label: t('common.action.addTags'), action: 'add-tags', icon: 'PhTag' },
  { separator: true },
  { label: t('common.action.setImageMode'), action: 'set-image-mode', icon: 'PhImage' },
  { label: t('common.action.unsetImageMode'), action: 'unset-image-mode', icon: 'PhList' },
]);

function toggleMenu() {
  if (position.value) {
    position.value = null;
    return;
  }
  const rect = trigger.value?.getBoundingClientRect();
  if (rect) position.value = { x: rect.left, y: rect.bottom + 4 };
}

function handleAction(action: string) {
  if (action === 'move') emit('move');
  if (action === 'add-tags') emit('add-tags');
  if (action === 'set-image-mode') emit('set-image-mode');
  if (action === 'unset-image-mode') emit('unset-image-mode');
}
</script>

<template>
  <button
    ref="trigger"
    type="button"
    class="overlay-icon-button overlay-secondary batch-more-btn"
    :aria-label="t('setting.feed.batchActions')"
    aria-haspopup="menu"
    :aria-expanded="Boolean(position)"
    :disabled="disabled"
    @click="toggleMenu"
  >
    <PhDotsThree weight="bold" :size="16" aria-hidden="true" />
  </button>
  <Teleport to="body">
    <ContextMenu
      v-if="position"
      :items="items"
      :x="position.x"
      :y="position.y"
      :label="t('setting.feed.batchActions')"
      :anchor="trigger"
      :cancel-label="t('common.cancel')"
      @action="handleAction"
      @close="position = null"
    />
  </Teleport>
</template>

<style scoped>
.batch-more-btn {
  min-height: var(--ui-control-height);
  inline-size: var(--ui-control-height);
}
.batch-more-btn[aria-expanded='true'] {
  color: var(--ui-accent-text);
}
</style>
