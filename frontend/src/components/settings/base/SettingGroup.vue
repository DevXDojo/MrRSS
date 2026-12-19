<script setup lang="ts">
import { ref, useId, watch } from 'vue';
import { PhCaretRight, PhCaretDown } from '@phosphor-icons/vue';
import { mobileControls } from '@/composables/ui/useReaderLayout';
import SettingInfo from './SettingInfo.vue';
import { useSettingsSection } from '@/composables/ui/useSettingsSections';

interface Props {
  title: string;
  description?: string;
  summary?: string;
  plain?: boolean;
  primary?: boolean;
  collapsible?: boolean;
  defaultCollapsed?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  description: '',
  plain: false,
  primary: false,
  collapsible: false,
  defaultCollapsed: false,
});

const isCollapsed = ref(props.defaultCollapsed);
const groupId = useId();
const { visible, isDetail } = useSettingsSection(groupId, props);
const emit = defineEmits<{ hide: [] }>();
watch(visible, (shown) => {
  if (!shown) emit('hide');
});
</script>

<template>
  <section v-show="visible" :data-section="groupId" :data-detail="isDetail || undefined" class="setting-group" :aria-label="title">
    <header v-if="!isDetail || collapsible || description || $slots.description || $slots.actions" class="setting-group-header">
      <h3 v-if="!isDetail || collapsible" :id="groupId" class="setting-group-label">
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
        <template v-else>{{ title }}</template>
      </h3>
      <p v-if="mobileControls && (description || $slots.description)" class="w-full px-1 text-sm leading-relaxed text-text-secondary">
        <slot name="description">{{ description }}</slot>
      </p>
      <SettingInfo v-else-if="description || $slots.description" :label="title">
        <slot name="description">{{ description }}</slot>
      </SettingInfo>
      <div v-if="$slots.actions" class="setting-group-actions">
        <slot name="actions" />
      </div>
    </header>
    <div
      v-show="!isCollapsed"
      :id="`${groupId}-content`"
      :class="plain ? 'min-w-0' : 'setting-group-children'"
    >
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
  @apply mb-1 flex min-h-6 flex-wrap items-center gap-x-2 gap-y-1 pb-1 text-text-primary;
}

.setting-group-label {
  @apply m-0 flex min-w-0 items-center gap-2 text-sm font-semibold wrap-anywhere;
  color: var(--ui-heading);
}

.setting-group-actions {
  @apply ml-auto flex max-w-full flex-wrap items-center justify-end gap-1.5;
}

.setting-group-children {
  @apply min-w-0 border border-border bg-bg-primary;
  border-radius: var(--ui-radius-surface);
  box-shadow: 0 1px 2px rgb(16 32 54 / 5%);
}

.setting-group-children > :deep(.setting-item + .setting-item),
.setting-group-children > :deep(.nested-settings-container + .setting-item) {
  border-top: 1px solid var(--ui-line);
}

.setting-group-children > :deep(:first-child) {
  border-start-start-radius: inherit;
  border-start-end-radius: inherit;
}

.setting-group-children > :deep(:last-child) {
  border-end-start-radius: inherit;
  border-end-end-radius: inherit;
}
</style>
