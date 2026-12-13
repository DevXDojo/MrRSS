<script setup lang="ts">
import { ref, useId } from 'vue';
import type { Component } from 'vue';
import { PhCaretRight, PhCaretDown } from '@phosphor-icons/vue';
import SettingInfo from './SettingInfo.vue';

interface Props {
  icon?: Component;
  title: string;
  description?: string;
  collapsible?: boolean;
  defaultCollapsed?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  icon: undefined,
  description: '',
  collapsible: false,
  defaultCollapsed: false,
});

const isCollapsed = ref(props.defaultCollapsed);
const groupId = useId();
</script>

<template>
  <section class="setting-group" :aria-labelledby="groupId">
    <header class="setting-group-header">
      <h3 :id="groupId" class="setting-group-label">
        <button
          v-if="collapsible"
          type="button"
          class="inline-flex min-w-0 cursor-pointer items-center gap-2"
          :aria-expanded="!isCollapsed"
          :aria-controls="`${groupId}-content`"
          @click="isCollapsed = !isCollapsed"
        >
          <component :is="isCollapsed ? PhCaretRight : PhCaretDown" :size="14" aria-hidden="true" />
          {{ title }}
        </button>
        <template v-else>
          <component
            :is="icon"
            v-if="icon"
            :size="18"
            weight="duotone"
            class="shrink-0"
            aria-hidden="true"
          />
          {{ title }}
        </template>
      </h3>
      <SettingInfo v-if="description || $slots.description" :label="title">
        <slot name="description">{{ description }}</slot>
      </SettingInfo>
      <div v-if="$slots.actions" class="setting-group-actions">
        <slot name="actions" />
      </div>
    </header>
    <div v-show="!isCollapsed" :id="`${groupId}-content`" class="setting-group-children">
      <slot />
    </div>
  </section>
</template>

<style scoped>
@reference "../../../style.css";
.setting-group {
  @apply min-w-0;
}

.setting-group-header {
  @apply mb-2.5 flex min-h-6 flex-wrap items-center gap-x-2 gap-y-1 px-0.5 text-text-primary;
}

.setting-group-label {
  @apply m-0 flex min-w-0 items-center gap-2 text-[0.9375rem] font-semibold wrap-anywhere;
}

.setting-group-label :deep(svg) {
  @apply shrink-0 text-accent;
}

.setting-group-actions {
  @apply ml-auto flex max-w-full flex-wrap items-center justify-end gap-1.5;
}

.setting-group-children {
  @apply min-w-0 border bg-bg-primary;
  border-color: var(--overlay-line);
  box-shadow: var(--ui-shadow);
  border-radius: var(--ui-radius-surface);
}

.setting-group-children > :deep(.setting-item + .setting-item),
.setting-group-children > :deep(.nested-settings-container + .setting-item) {
  border-block-start: 1px solid var(--settings-divider, var(--border-color));
}

.setting-group-children > :deep(.nested-settings-container:last-child) {
  border-radius: 0 0 var(--ui-radius-surface) var(--ui-radius-surface);
}
</style>
