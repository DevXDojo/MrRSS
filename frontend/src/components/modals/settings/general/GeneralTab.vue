<script setup lang="ts">
import { computed } from 'vue';
import type { SettingsData } from '@/types/settings';
import { useSettingsAutoSave } from '@/composables/core/useSettingsAutoSave';
import ApplicationSettings from './ApplicationSettings.vue';
import UpdateSettings from './UpdateSettings.vue';
import DataManagementSettings from './DataManagementSettings.vue';

interface Props {
  settings: SettingsData;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  'update:settings': [settings: SettingsData];
}>();

// Create a computed ref that returns the settings object
// This ensures reactivity while allowing modifications
const settingsRef = computed(() => props.settings);

// Use composable for auto-save with reactivity
useSettingsAutoSave(settingsRef);

// Handler for settings updates from child components
function handleUpdateSettings(updatedSettings: SettingsData) {
  // Emit the updated settings to parent
  emit('update:settings', updatedSettings);
}
</script>

<template>
  <div class="space-y-3">
    <ApplicationSettings :settings="settings" @update:settings="handleUpdateSettings" />

    <UpdateSettings :settings="settings" @update:settings="handleUpdateSettings" />

    <DataManagementSettings :settings="settings" @update:settings="handleUpdateSettings" />
  </div>
</template>
