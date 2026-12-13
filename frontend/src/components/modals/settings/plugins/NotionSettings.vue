<script setup lang="ts">
import { useI18n } from 'vue-i18n';
import type { SettingsData } from '@/types/settings';
import {
  NestedSettingsContainer,
  SubSettingItem,
  InputControl,
  SettingItem,
  ToggleControl,
} from '@/components/settings';

const { t } = useI18n();

interface Props {
  settings: SettingsData;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  'update:settings': [settings: SettingsData];
}>();

function updateSetting(key: keyof SettingsData, value: any) {
  emit('update:settings', {
    ...props.settings,
    [key]: value,
  });
}
</script>

<template>
  <!-- Enable Notion Integration -->
  <SettingItem
    data-setting-id="setting.plugins.notion.integration"
    :title="t('setting.plugins.notion.integration')"
    :description="t('setting.plugins.notion.setupHint')"
  >
    <template #icon>
      <img src="/assets/plugin_icons/notion.svg" alt="" class="setting-row-logo" />
    </template>
    <ToggleControl
      :model-value="props.settings.notion_enabled"
      :aria-label="t('setting.plugins.notion.integration')"
      @update:model-value="updateSetting('notion_enabled', $event)"
    />
  </SettingItem>

  <NestedSettingsContainer v-if="props.settings.notion_enabled">
    <!-- API Key -->
    <SubSettingItem
      data-setting-id="setting.plugins.notion.apiKey"
      :title="t('setting.plugins.notion.apiKey')"
      required
    >
      <InputControl
        :model-value="props.settings.notion_api_key"
        :placeholder="t('setting.plugins.notion.apiKeyPlaceholder')"
        type="password"
        width="lg"
        @update:model-value="updateSetting('notion_api_key', $event)"
      />
    </SubSettingItem>

    <!-- Page ID -->
    <SubSettingItem
      data-setting-id="setting.plugins.notion.pageId"
      :title="t('setting.plugins.notion.pageId')"
      :description="t('setting.plugins.notion.pageIdDesc')"
      required
    >
      <InputControl
        :model-value="props.settings.notion_page_id"
        class="font-mono"
        :placeholder="t('setting.plugins.notion.pageIdPlaceholder')"
        width="lg"
        @update:model-value="updateSetting('notion_page_id', $event)"
      />
    </SubSettingItem>
  </NestedSettingsContainer>
</template>
