<script setup lang="ts">
import SettingInfo from './SettingInfo.vue';

interface Props {
  title: string;
  description?: string;
  descriptionDisplay?: 'info' | 'inline';
  required?: boolean;
  customClass?: string;
  layout?: 'row' | 'editor';
}

withDefaults(defineProps<Props>(), {
  description: '',
  descriptionDisplay: 'info',
  required: false,
  customClass: '',
  layout: 'row',
});
</script>

<template>
  <div
    class="sub-setting-item"
    :class="[customClass, { 'sub-setting-item-editor': layout === 'editor' }]"
  >
    <div
      class="flex w-full min-w-0 justify-between gap-x-3 gap-y-1"
      :class="layout === 'editor' ? 'sub-setting-item-editor-layout' : 'flex-wrap items-center'"
    >
      <div class="sub-setting-item-copy flex-1">
        <div class="flex-1 min-w-0">
          <div class="setting-label-line">
            <SettingInfo v-if="description && descriptionDisplay === 'info'" :label="title">
              <template #label>
                <span class="text-sm"
                  >{{ title }}
                  <span v-if="required" class="text-[var(--overlay-danger)]">*</span></span
                >
              </template>
              {{ description }}
            </SettingInfo>
            <div v-else class="min-w-0 wrap-anywhere text-sm">
              {{ title }} <span v-if="required" class="text-[var(--overlay-danger)]">*</span>
            </div>
            <span v-if="$slots.meta" class="setting-row-meta"><slot name="meta" /></span>
          </div>
          <div
            v-if="description && descriptionDisplay === 'inline'"
            class="text-xs text-text-secondary"
          >
            {{ description }}
          </div>
          <slot name="extraInfo" />
        </div>
      </div>
      <div
        class="sub-setting-item-action min-w-0 max-w-full"
        :class="
          layout === 'editor'
            ? 'setting-item-action-editor w-full'
            : 'setting-inline-value ml-auto shrink-0'
        "
      >
        <slot />
      </div>
    </div>
  </div>
</template>

<style scoped>
@reference "../../../style.css";
.sub-setting-item {
  @apply flex min-w-0 items-center;
  min-height: var(--setting-sub-row-height, 2.25rem);
  padding-block: var(--setting-row-padding, 0.25rem);
  padding-inline-end: var(--settings-row-inline, 0.75rem);
  padding-inline-start: var(--setting-child-inset, 3rem);
}

.sub-setting-item :deep(input:not([type='checkbox'])),
.sub-setting-item :deep(textarea) { max-width: 100%; }

@media (max-width: 639px) {
  .sub-setting-item:not(.sub-setting-item-editor) .sub-setting-item-copy {
    min-width: min(5rem, 100%);
  }

  .sub-setting-item:not(.sub-setting-item-editor) :deep(input:not([type='checkbox'])),
  .sub-setting-item:not(.sub-setting-item-editor) :deep(.select-container) {
    max-width: min(11rem, 43vw);
  }
}

.sub-setting-item:focus-within .sub-setting-item-copy {
  color: var(--ui-accent-text);
}

.sub-setting-item-editor {
  @apply items-stretch;
}

.sub-setting-item-editor-layout {
  @apply flex-col;
}

.sub-setting-item-copy {
  min-width: min(7rem, 100%);
}

@container settings-pane (min-width: 30rem) {
  .sub-setting-item-editor-layout {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, var(--setting-editor-width));
    align-items: center;
  }

  .sub-setting-item-editor .sub-setting-item-copy {
    min-width: 0;
    align-self: start;
    padding-block-start: 0.375rem;
  }

  .sub-setting-item-editor .sub-setting-item-action > :deep(:is(.input-field, .select-container)) {
    width: 100%;
  }
}
</style>
