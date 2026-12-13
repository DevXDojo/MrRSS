<script setup lang="ts">
import { useI18n } from 'vue-i18n';
import type { Component } from 'vue';
import { splitShortcutKeys } from '@/composables/ui/shortcutBindings';

const { t } = useI18n();

const isMacOS =
  typeof navigator !== 'undefined' &&
  /Mac|iPhone|iPad|iPod/.test(navigator.platform || navigator.userAgent);

interface ShortcutItem {
  key: string;
  label: string;
  icon: Component;
}

interface Props {
  item: ShortcutItem;
  shortcutValue: string;
  isEditing: boolean;
}

defineProps<Props>();

const emit = defineEmits<{
  edit: [];
}>();

// Format key for display
function formatKey(key: string): string {
  if (!key) return t('setting.shortcut.notSet');

  // Convert key combinations to display format
  const parts = splitShortcutKeys(key);
  return parts
    .map((part: string) => {
      // Special key symbols
      if (part === 'Shift') return isMacOS ? '⇧' : 'Shift';
      if (part === 'Control' || part === 'Ctrl') return isMacOS ? '⌃' : 'Ctrl';
      if (part === 'Alt') return isMacOS ? '⌥' : 'Alt';
      if (part === 'Meta' || part === 'Cmd') return isMacOS ? '⌘' : 'Win';
      if (part === 'Enter') return '↵';
      if (part === 'Escape') return 'Esc';
      if (part === 'ArrowUp') return '↑';
      if (part === 'ArrowDown') return '↓';
      if (part === 'ArrowLeft') return '←';
      if (part === 'ArrowRight') return '→';
      if (part === 'Space') return '␣';
      return part.charAt(0).toUpperCase() + part.slice(1);
    })
    .join(' ');
}
</script>

<template>
  <div class="shortcut-row">
    <div class="flex items-center gap-2 flex-1 min-w-0">
      <component :is="item.icon" :size="15" class="shrink-0 text-text-secondary" aria-hidden="true" />
      <span class="text-sm font-medium">{{ item.label }}</span>
    </div>
    <button type="button" :class="['shortcut-key', isEditing ? 'recording' : '']" :title="isEditing ? t('common.action.escToClear') : item.label" @click="emit('edit')">
      <span v-if="isEditing" class="text-accent animate-pulse text-xs sm:text-sm">
        {{ t('shortcut.pressKey') }}
      </span>
      <span v-else>{{ formatKey(shortcutValue) }}</span>
    </button>
  </div>
</template>

<style scoped>
@reference "../../../../style.css";
.shortcut-row {
  @apply flex items-center justify-between gap-2 px-3 py-0.5;
  min-height: var(--setting-row-height, 2.25rem);
}

.shortcut-row:has(.recording),
.shortcut-row:has(.recording) svg {
  color: var(--ui-accent-text);
}

.shortcut-key {
  @apply max-w-[45%] min-w-20 shrink-0 cursor-pointer border border-border bg-bg-secondary px-2 py-0.5 text-center font-mono text-xs break-words text-text-primary transition-colors;
  min-height: var(--ui-control-height);
  border-radius: var(--ui-radius-control);
  background-image: linear-gradient(var(--ui-highlight), transparent);
  box-shadow:
    inset 0 -2px var(--ui-line),
    0 1px 0 var(--border-color);
}

.shortcut-key:hover {
  @apply border-accent;
  background-color: var(--ui-hover);
}

.shortcut-key.recording {
  @apply border-accent;
  background-color: var(--ui-selected);
  box-shadow: var(--ui-focus);
}

.animate-pulse {
  @media (prefers-reduced-motion: no-preference) {
    animation: pulse 1.5s cubic-bezier(0.4, 0, 0.6, 1) infinite;
  }
}

@keyframes pulse {
  0%,
  100% {
    opacity: 1;
  }
  50% {
    opacity: 0.5;
  }
}
</style>
