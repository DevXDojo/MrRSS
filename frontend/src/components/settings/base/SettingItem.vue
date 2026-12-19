<script setup lang="ts">
import type { Component } from 'vue';
import SettingInfo from './SettingInfo.vue';

interface Props {
  icon?: Component;
  title: string;
  description?: string;
  descriptionDisplay?: 'info' | 'inline';
  required?: boolean;
  layout?: 'row' | 'column';
}

withDefaults(defineProps<Props>(), {
  icon: undefined,
  description: '',
  descriptionDisplay: 'info',
  required: false,
  layout: 'row',
});
</script>

<template>
  <div class="setting-item" :data-setting-label="title" :class="{ 'setting-item-column': layout === 'column' }">
    <div class="setting-item-copy flex flex-1 items-start gap-2" :class="{ 'w-full': layout === 'column' }">
      <slot name="icon">
        <component
          :is="icon"
          v-if="icon"
          :size="16"
          weight="duotone"
          class="setting-glyph mt-0.5 shrink-0 text-text-secondary"
          aria-hidden="true"
        />
      </slot>
      <div class="min-w-0 flex-1">
        <div class="setting-label-line">
          <SettingInfo v-if="description && descriptionDisplay === 'info' && !$slots.description" :label="title">
            <template #label>
              <span class="min-w-0 wrap-anywhere text-sm font-medium"
                >{{ title }}
                <span v-if="required" class="text-[var(--overlay-danger)]">*</span></span
              >
            </template>
            {{ description }}
          </SettingInfo>
          <div v-else class="min-w-0 wrap-anywhere text-sm font-medium">
            {{ title }} <span v-if="required" class="text-[var(--overlay-danger)]">*</span>
          </div>
          <span v-if="$slots.meta" class="setting-row-meta"><slot name="meta" /></span>
        </div>
        <slot name="description">
          <div
            v-if="description && descriptionDisplay === 'inline'"
            class="mt-0.5 wrap-anywhere text-xs leading-relaxed text-text-secondary"
          >
            {{ description }}
          </div>
        </slot>
      </div>
    </div>
    <div v-if="layout === 'row'" class="setting-item-action setting-inline-value">
      <slot name="action">
        <slot />
      </slot>
    </div>
    <div v-else class="setting-item-action setting-item-action-column">
      <slot name="action">
        <slot />
      </slot>
    </div>
  </div>
</template>

<style scoped>
@reference "../../../style.css";
.setting-item {
  @apply flex min-w-0 flex-wrap items-center justify-between gap-x-3 gap-y-1;
  min-height: var(--setting-row-height, 2.5rem);
  padding-block: var(--setting-row-padding, 0.375rem);
  padding-inline: var(--settings-row-inline, 0.75rem);
}

.setting-item:is(:hover, :focus-within) .setting-glyph {
  color: var(--ui-accent-text);
}

.setting-item-action {
  @apply ml-auto max-w-full min-w-0 shrink-0;
}

.setting-item-copy {
  min-width: min(8rem, 100%);
}

@media (max-width: 639px) {
  .setting-item-copy {
    min-width: min(7rem, 100%);
  }
}

.setting-item-column {
  @apply flex-col items-stretch;
  padding-block: 0.625rem;
  row-gap: 0.5rem;
}

.setting-item-action-column {
  @apply w-full;
}

.setting-item-action :deep(input:not([type='checkbox'])),
.setting-item-action :deep(select),
.setting-item-action :deep(textarea) { max-width: 100%; }
</style>
