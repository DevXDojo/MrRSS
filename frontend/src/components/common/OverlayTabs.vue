<script setup lang="ts" generic="T extends string">
import { nextTick, useTemplateRef } from 'vue';

const props = defineProps<{
  idPrefix: string;
  label: string;
  items: readonly { id: T; label: string }[];
  disabled?: boolean;
}>();

const active = defineModel<T>({ required: true });
const tabs = useTemplateRef<HTMLElement>('tabs');

async function onKeydown(event: KeyboardEvent, index: number) {
  const length = props.items.length;
  let target: number;
  switch (event.key) {
    case 'ArrowRight':
      target = (index + 1) % length;
      break;
    case 'ArrowLeft':
      target = (index + length - 1) % length;
      break;
    case 'Home':
      target = 0;
      break;
    case 'End':
      target = length - 1;
      break;
    default:
      return;
  }
  event.preventDefault();
  active.value = props.items[target].id;
  await nextTick();
  tabs.value?.querySelectorAll('button')[target]?.focus();
}
</script>

<template>
  <div ref="tabs" class="overlay-tabs" role="tablist" :aria-label="label">
    <button
      v-for="(item, index) in items"
      :id="`${idPrefix}-tab-${item.id}`"
      :key="item.id"
      type="button"
      role="tab"
      :aria-controls="`${idPrefix}-panel-${item.id}`"
      :aria-selected="item.id === active"
      :tabindex="item.id === active ? 0 : -1"
      :disabled="disabled"
      @click="active = item.id"
      @keydown="onKeydown($event, index)"
    >
      {{ item.label }}
    </button>
  </div>
</template>

<style scoped>
.overlay-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 0 1rem;
  border-bottom: 1px solid var(--overlay-line);
}

button {
  min-height: var(--ui-control-height);
  margin-bottom: -1px;
  padding-block: 0.35rem;
  border-bottom: 2px solid transparent;
  color: var(--text-secondary);
  font-size: 0.875rem;
  text-align: start;
  cursor: pointer;
}

button[aria-selected='true'] {
  border-color: var(--accent-color);
  color: var(--text-primary);
  font-weight: 600;
}

button:not(:disabled):hover {
  color: var(--accent-color);
}
</style>
