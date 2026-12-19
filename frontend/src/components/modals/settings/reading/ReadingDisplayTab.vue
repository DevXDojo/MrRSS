<script setup lang="ts">
import { mobileControls } from '@/composables/ui/useReaderLayout';
import { computed } from 'vue';
import type { SettingsData } from '@/types/settings';
import { useSettingsAutoSave } from '@/composables/core/useSettingsAutoSave';
import ArticleDisplaySettings from './ArticleDisplaySettings.vue';
import TypographySettings from './TypographySettings.vue';
import ContentSettings from './ContentSettings.vue';
import InteractionSettings from './InteractionSettings.vue';
import CustomizationSettings from './CustomizationSettings.vue';

interface Props {
  settings: SettingsData;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  'update:settings': [settings: SettingsData];
}>();

// Create a computed ref that returns the settings object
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
    <ArticleDisplaySettings :settings="settings" @update:settings="handleUpdateSettings" />

    <TypographySettings :settings="settings" @update:settings="handleUpdateSettings" />

    <ContentSettings :settings="settings" @update:settings="handleUpdateSettings" />

    <InteractionSettings :settings="settings" @update:settings="handleUpdateSettings" />

    <CustomizationSettings v-if="!mobileControls" :settings="settings" @update:settings="handleUpdateSettings" />
  </div>
</template>
