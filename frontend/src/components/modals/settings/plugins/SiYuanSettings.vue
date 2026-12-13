<script setup lang="ts">
import SiYuanIcon from '@/components/common/SiYuanIcon.vue';
import { useI18n } from 'vue-i18n';
import type { SettingsData } from '@/types/settings';
import {
  SettingWithToggle,
  NestedSettingsContainer,
  SubSettingItem,
  InputControl,
} from '@/components/settings';

const { t } = useI18n();
const props = defineProps<{ settings: SettingsData }>();
const emit = defineEmits<{ 'update:settings': [settings: SettingsData] }>();
function updateSetting(key: keyof SettingsData, value: string | boolean) {
  emit('update:settings', { ...props.settings, [key]: value });
}
</script>

<template>
  <div>
    <SettingWithToggle
      data-setting-id="setting.plugins.siyuan.integration"
      :icon="SiYuanIcon"
      :title="t('setting.plugins.siyuan.integration')"
      :description="t('setting.plugins.siyuan.instructions')"
      :model-value="settings.siyuan_enabled"
      @update:model-value="updateSetting('siyuan_enabled', $event)"
    />
    <NestedSettingsContainer v-if="settings.siyuan_enabled">
      <SubSettingItem
        data-setting-id="setting.plugins.siyuan.endpoint"
        :title="t('setting.plugins.siyuan.endpoint')"
        :description="t('setting.plugins.siyuan.endpointDesc')"
        layout="editor"
        required
      >
        <InputControl
          :model-value="settings.siyuan_endpoint"
          class="font-mono"
          type="url"
          width="w-full"
          placeholder="http://127.0.0.1:6806"
          @update:model-value="updateSetting('siyuan_endpoint', $event)"
        />
      </SubSettingItem>
      <SubSettingItem data-setting-id="setting.plugins.siyuan.token" :title="t('setting.plugins.siyuan.token')">
        <InputControl
          :model-value="settings.siyuan_api_token"
          type="password"
          width="lg"
          @update:model-value="updateSetting('siyuan_api_token', $event)"
        />
      </SubSettingItem>
      <SubSettingItem
        data-setting-id="setting.plugins.siyuan.notebook"
        :title="t('setting.plugins.siyuan.notebook')"
        :description="t('setting.plugins.siyuan.notebookDesc')"
        required
      >
        <InputControl
          :model-value="settings.siyuan_notebook_id"
          class="font-mono"
          width="lg"
          @update:model-value="updateSetting('siyuan_notebook_id', $event)"
        />
      </SubSettingItem>
      <SubSettingItem
        data-setting-id="setting.plugins.siyuan.folder"
        :title="t('setting.plugins.siyuan.folder')"
        :description="t('setting.plugins.siyuan.folderDesc')"
      >
        <InputControl
          :model-value="settings.siyuan_folder"
          class="font-mono"
          width="lg"
          placeholder="/MrRSS"
          @update:model-value="updateSetting('siyuan_folder', $event)"
        />
      </SubSettingItem>
    </NestedSettingsContainer>
  </div>
</template>
