<script setup lang="ts" generic="T extends string">
import { nextTick, useTemplateRef, type Component } from 'vue';

const props = defineProps<{
  idPrefix: string;
  label: string;
  items: readonly { id: T; label: string; icon?: Component }[];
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
      class="overlay-tab text-balance"
      :aria-controls="`${idPrefix}-panel-${item.id}`"
      :aria-selected="item.id === active"
      :tabindex="item.id === active ? 0 : -1"
      :disabled="disabled"
      @click="active = item.id"
      @keydown="onKeydown($event, index)"
    >
      <component
        :is="item.icon"
        v-if="item.icon"
        :size="17"
        :weight="item.id === active ? 'fill' : 'duotone'"
        class="shrink-0"
        aria-hidden="true"
      />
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

.overlay-tab {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 0.375rem;
  min-width: 0;
  min-height: var(--ui-control-height);
  margin-bottom: -1px;
  padding: 0.375rem 0.125rem;
  border-bottom: 2px solid transparent;
  color: var(--ui-muted);
  font-size: 0.875rem;
  overflow-wrap: anywhere;
}

.overlay-tab[aria-selected='true'] {
  color: var(--ui-accent-text);
  border-image: linear-gradient(90deg, var(--accent-color), var(--accent-companion)) 1;
  font-weight: 600;
}

.overlay-tab:enabled:hover {
  color: var(--accent-color);
}

.overlay-tab:disabled {
  opacity: 0.55;
}

@media (pointer: coarse) {
  .overlay-tab {
    min-height: 2.75rem;
  }
}
</style>
