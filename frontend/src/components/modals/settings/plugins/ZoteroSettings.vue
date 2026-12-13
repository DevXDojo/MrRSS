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
  <!-- Enable Zotero Integration -->
  <SettingItem
    data-setting-id="setting.plugins.zotero.integration"
    :title="t('setting.plugins.zotero.integration')"
    :description="t('setting.plugins.zotero.setupHint')"
  >
    <template #icon>
      <img src="/assets/plugin_icons/zotero.png" alt="" class="setting-row-logo" />
    </template>
    <ToggleControl
      :model-value="props.settings.zotero_enabled"
      :aria-label="t('setting.plugins.zotero.integration')"
      @update:model-value="updateSetting('zotero_enabled', $event)"
    />
  </SettingItem>

  <NestedSettingsContainer v-if="props.settings.zotero_enabled">
    <!-- User ID -->
    <SubSettingItem
      data-setting-id="setting.plugins.zotero.userId"
      :title="t('setting.plugins.zotero.userId')"
      required
    >
      <InputControl
        :model-value="props.settings.zotero_user_id"
        class="tabular-nums tracking-wide"
        :placeholder="t('setting.plugins.zotero.userIdPlaceholder')"
        width="lg"
        @update:model-value="updateSetting('zotero_user_id', $event)"
      />
    </SubSettingItem>

    <!-- API Key -->
    <SubSettingItem
      data-setting-id="setting.plugins.zotero.apiKey"
      :title="t('setting.plugins.zotero.apiKey')"
      required
    >
      <InputControl
        :model-value="props.settings.zotero_api_key"
        :placeholder="t('setting.plugins.zotero.apiKeyPlaceholder')"
        type="password"
        width="lg"
        @update:model-value="updateSetting('zotero_api_key', $event)"
      />
    </SubSettingItem>
  </NestedSettingsContainer>
</template>
