<script setup lang="ts">
import { useI18n } from 'vue-i18n';
import { ref, onMounted, onUnmounted, computed, watch, type Ref, type Component } from 'vue';
import { System } from '@wailsio/runtime';
import {
  PhKeyboard,
  PhArrowDown,
  PhArrowUp,
  PhArrowRight,
  PhX,
  PhStar,
  PhClockCountdown,
  PhArrowSquareOut,
  PhArticle,
  PhArrowClockwise,
  PhCheckCircle,
  PhGear,
  PhPlus,
  PhMagnifyingGlass,
  PhCircle,
  PhSquaresFour,
  PhTray,
  PhArrowCounterClockwise,
  PhFunnel,
  PhSidebar,
  PhRss,
} from '@phosphor-icons/vue';
import ShortcutItem from './ShortcutItem.vue';
import type { SettingsData } from '@/types/settings';
import { shortcutSearchLabels } from '@/config/settingsSearch';
import { useSettingsAutoSave } from '@/composables/core/useSettingsAutoSave';
import { ButtonControl, SettingWithToggle, TipBox } from '@/components/settings';
import { defaultShortcuts, type KeyboardShortcuts } from '@/composables/ui/shortcutBindings';

const { t } = useI18n();

interface Props {
  settings: SettingsData;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  'update:settings': [settings: SettingsData];
}>();

// Create a computed ref that returns the settings object for auto-save
const settingsRef = computed(() => props.settings);

// Use composable for auto-save with reactivity
useSettingsAutoSave(settingsRef);

// Update settings and dispatch events
function updateSetting(key: keyof SettingsData, value: any) {
  emit('update:settings', {
    ...props.settings,
    [key]: value,
  });

  // Dispatch event to notify keyboard shortcuts system when toggling
  if (key === 'shortcuts_enabled' && typeof window !== 'undefined') {
    window.dispatchEvent(
      new CustomEvent('shortcuts-enabled-changed', {
        detail: { enabled: value },
      })
    );
  }
}

interface ShortcutItemData {
  key: keyof KeyboardShortcuts;
  label: string;
  icon: Component;
}

// Current shortcuts (loaded from settings or use defaults)
const shortcuts = ref<KeyboardShortcuts>({ ...defaultShortcuts });

// Track which shortcut is being edited
const editingShortcut: Ref<keyof KeyboardShortcuts | null> = ref(null);
const recordedKey = ref('');

// Shortcut groups for display
const shortcutGroups = computed<Array<{ label: string; items: ShortcutItemData[] }>>(() => [
  {
    label: t('shortcut.category.navigation'),
    items: [
      { key: 'nextArticle', label: t(shortcutSearchLabels.nextArticle), icon: PhArrowDown },
      { key: 'previousArticle', label: t(shortcutSearchLabels.previousArticle), icon: PhArrowUp },
      { key: 'openArticle', label: t(shortcutSearchLabels.openArticle), icon: PhArrowRight },
      { key: 'closeArticle', label: t(shortcutSearchLabels.closeArticle), icon: PhX },
      {
        key: 'goToAllArticles',
        label: t(shortcutSearchLabels.goToAllArticles),
        icon: PhSquaresFour,
      },
      { key: 'goToUnread', label: t(shortcutSearchLabels.goToUnread), icon: PhTray },
      { key: 'goToFavorites', label: t(shortcutSearchLabels.goToFavorites), icon: PhStar },
      {
        key: 'goToReadLater',
        label: t(shortcutSearchLabels.goToReadLater),
        icon: PhClockCountdown,
      },
    ],
  },
  {
    label: t('shortcut.category.articles'),
    items: [
      { key: 'toggleReadStatus', label: t(shortcutSearchLabels.toggleReadStatus), icon: PhCircle },
      {
        key: 'toggleFavoriteStatus',
        label: t(shortcutSearchLabels.toggleFavoriteStatus),
        icon: PhStar,
      },
      {
        key: 'toggleReadLaterStatus',
        label: t(shortcutSearchLabels.toggleReadLaterStatus),
        icon: PhClockCountdown,
      },
      {
        key: 'openInBrowser',
        label: t(shortcutSearchLabels.openInBrowser),
        icon: PhArrowSquareOut,
      },
      { key: 'toggleContentView', label: t(shortcutSearchLabels.toggleContentView), icon: PhArticle },
    ],
  },
  {
    label: t('shortcut.category.other'),
    items: [
      {
        key: 'refreshFeeds',
        label: t(shortcutSearchLabels.refreshFeeds),
        icon: PhArrowClockwise,
      },
      { key: 'markAllRead', label: t(shortcutSearchLabels.markAllRead), icon: PhCheckCircle },
      { key: 'openSettings', label: t(shortcutSearchLabels.openSettings), icon: PhGear },
      { key: 'addFeed', label: t(shortcutSearchLabels.addFeed), icon: PhPlus },
      { key: 'toggleFeedList', label: t(shortcutSearchLabels.toggleFeedList), icon: PhSidebar },
      ...(System.IsDesktop()
        ? [{ key: 'toggleTicker' as const, label: t(shortcutSearchLabels.toggleTicker), icon: PhRss }]
        : []),
      { key: 'focusSearch', label: t(shortcutSearchLabels.focusSearch), icon: PhMagnifyingGlass },
      { key: 'toggleFilter', label: t(shortcutSearchLabels.toggleFilter), icon: PhFunnel },
      { key: 'toggleUnreadFilter', label: t(shortcutSearchLabels.toggleUnreadFilter), icon: PhCircle },
      { key: 'toggleFavoritesFilter', label: t(shortcutSearchLabels.toggleFavoritesFilter), icon: PhStar },
      {
        key: 'toggleReadLaterFilter',
        label: t(shortcutSearchLabels.toggleReadLaterFilter),
        icon: PhClockCountdown,
      },
    ],
  },
]);

// Load shortcuts from settings
onMounted(() => {
  if (props.settings.shortcuts) {
    try {
      const parsed =
        typeof props.settings.shortcuts === 'string'
          ? JSON.parse(props.settings.shortcuts)
          : props.settings.shortcuts;
      shortcuts.value = { ...defaultShortcuts, ...parsed };
    } catch (e) {
      console.error('Error parsing shortcuts:', e);
      shortcuts.value = { ...defaultShortcuts };
    }
  }

  // Add global keyboard listener for recording
  window.addEventListener('keydown', handleKeyRecord, true);
});

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeyRecord, true);
});

// Start editing a shortcut
function startEditing(shortcutKey: keyof KeyboardShortcuts) {
  editingShortcut.value = shortcutKey;
  recordedKey.value = '';
}

// Stop editing
function stopEditing() {
  editingShortcut.value = null;
  recordedKey.value = '';
}

// Handle key recording
function handleKeyRecord(e: KeyboardEvent) {
  if (!editingShortcut.value) return;

  e.preventDefault();
  e.stopPropagation();

  // Handle Escape to clear the shortcut
  if (e.key === 'Escape' && !e.shiftKey && !e.ctrlKey && !e.altKey && !e.metaKey) {
    // Clear the shortcut
    shortcuts.value[editingShortcut.value] = '';
    saveShortcuts();
    window.showToast(t('setting.shortcut.shortcutsCleared'), 'info');
    stopEditing();
    return;
  }

  // Build key combination
  let key = '';
  if (e.ctrlKey) key += 'Ctrl+';
  if (e.altKey) key += 'Alt+';
  if (e.shiftKey) key += 'Shift+';
  if (e.metaKey) key += 'Meta+';

  // Get the actual key
  let actualKey = e.key;

  // Skip modifier keys alone
  if (['Control', 'Alt', 'Shift', 'Meta'].includes(actualKey)) {
    return;
  }

  // Normalize key names
  if (actualKey === ' ') actualKey = 'Space';
  else if (actualKey.length === 1) actualKey = actualKey.toLowerCase();

  key += actualKey;

  // Check for conflicts
  const conflictKey = Object.entries(shortcuts.value).find(
    ([k, v]) =>
      v === key && k !== editingShortcut.value && (k !== 'toggleTicker' || System.IsDesktop())
  );

  if (conflictKey) {
    window.showToast(t('setting.shortcut.shortcutsConflict'), 'warning');
    stopEditing();
    return;
  }

  // Update the shortcut
  shortcuts.value[editingShortcut.value] = key;
  saveShortcuts();
  window.showToast(t('setting.shortcut.shortcutsUpdated'), 'success');
  stopEditing();
}

// Save shortcuts to settings
async function saveShortcuts() {
  try {
    // Update props.settings.shortcuts
    const updatedSettings = { ...props.settings, shortcuts: JSON.stringify(shortcuts.value) };
    emit('update:settings', updatedSettings);

    // The parent component will handle auto-save via the watcher
    // But we also dispatch an event to notify the app
    window.dispatchEvent(
      new CustomEvent('shortcuts-changed', {
        detail: { shortcuts: shortcuts.value },
      })
    );
  } catch (e) {
    console.error('Error saving shortcuts:', e);
  }
}

// Reset all shortcuts to defaults
function resetToDefaults() {
  shortcuts.value = { ...defaultShortcuts };
  saveShortcuts();
  window.showToast(t('setting.shortcut.shortcutsUpdated'), 'success');
}

// Watch for settings changes from parent
watch(
  () => props.settings.shortcuts,
  (newVal) => {
    if (newVal) {
      try {
        const parsed = typeof newVal === 'string' ? JSON.parse(newVal) : newVal;
        shortcuts.value = { ...defaultShortcuts, ...parsed };
      } catch (e) {
        console.error('Error parsing shortcuts:', e);
      }
    }
  },
  { immediate: true }
);
</script>

<template>
  <div class="space-y-4 sm:space-y-6">
    <div class="flex items-center justify-between mb-3">
      <div class="flex items-center gap-2 sm:gap-3">
        <PhKeyboard :size="20" class="text-text-secondary sm:w-6 sm:h-6" />
        <div>
          <h3 class="font-semibold text-sm sm:text-base">{{ t('setting.shortcut.shortcuts') }}</h3>
          <p class="text-xs text-text-secondary hidden sm:block">
            {{ t('setting.shortcut.shortcutsDesc') }}
          </p>
        </div>
      </div>
      <ButtonControl
        data-setting-id="common.action.resetToDefault"
        :label="t('common.action.resetToDefault')"
        :icon="PhArrowCounterClockwise"
        type="secondary"
        @click="resetToDefaults"
      />
    </div>

    <!-- Enable/Disable Shortcuts Toggle -->
    <SettingWithToggle
      data-setting-id="setting.shortcut.shortcutsEnabled"
      :icon="PhKeyboard"
      :title="t('setting.shortcut.shortcutsEnabled')"
      :description="t('setting.shortcut.shortcutsEnabledDesc')"
      :model-value="settings.shortcuts_enabled === true"
      @update:model-value="updateSetting('shortcuts_enabled', $event)"
    />

    <!-- Tip moved to top with improved styling -->
    <TipBox type="tip" :title="t('common.action.escToClear')" />

    <div v-for="group in shortcutGroups" :key="group.label" class="setting-group">
      <label
        class="font-semibold mb-2 sm:mb-3 text-text-secondary uppercase text-xs tracking-wider flex items-center gap-2"
      >
        {{ group.label }}
      </label>

      <div class="space-y-2">
        <ShortcutItem
          v-for="item in group.items"
          :key="item.key"
          :data-setting-id="'shortcut.' + item.key"
          :item="item"
          :shortcut-value="shortcuts[item.key]"
          :is-editing="editingShortcut === item.key"
          @edit="startEditing(item.key)"
        />
      </div>
    </div>
  </div>
</template>

<style scoped></style>
