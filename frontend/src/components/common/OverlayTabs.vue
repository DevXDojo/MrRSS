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
  <div ref="tabs" class="overlay-tabs ui-segments" role="tablist" :aria-label="label">
    <button
      v-for="(item, index) in items"
      :id="`${idPrefix}-tab-${item.id}`"
      :key="item.id"
      type="button"
      role="tab"
      class="ui-segment"
      :aria-controls="`${idPrefix}-panel-${item.id}`"
      :aria-selected="item.id === active"
      :tabindex="item.id === active ? 0 : -1"
      :disabled="disabled"
      @click="active = item.id"
      @keydown="onKeydown($event, index)"
    >
      <component :is="item.icon" v-if="item.icon" :size="17" aria-hidden="true" />
      {{ item.label }}
    </button>
  </div>
</template>
