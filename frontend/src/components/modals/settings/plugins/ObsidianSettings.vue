<script setup lang="ts">
import { System } from '@wailsio/runtime';
import { mobileControls } from '@/composables/ui/useReaderLayout';
import { useI18n } from 'vue-i18n';
import type { SettingsData } from '@/types/settings';
import { NestedSettingsContainer, SubSettingItem, InputControl, SettingItem, ToggleControl } from '@/components/settings';

const { t } = useI18n();
const server = !System.IsDesktop() && !document.querySelector('meta[name="mrrss-mobile"]');

interface Props {
  settings: SettingsData;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  'update:settings': [settings: SettingsData];
}>();

function updateSetting<K extends keyof SettingsData>(key: K, value: SettingsData[K]) {
  emit('update:settings', {
    ...props.settings,
    [key]: value,
  });
}
</script>

<template>
  <!-- Enable Obsidian Integration -->
  <SettingItem
    data-setting-id="setting.plugins.obsidian.integration"
    :title="t('setting.plugins.obsidian.integration')"
  >
    <template #icon>
      <img src="/assets/plugin_icons/obsidian.svg" alt="" class="setting-row-logo" />
    </template>
    <ToggleControl
      :model-value="props.settings.obsidian_enabled"
      :aria-label="t('setting.plugins.obsidian.integration')"
      @update:model-value="updateSetting('obsidian_enabled', $event)"
    />
  </SettingItem>

  <NestedSettingsContainer v-if="props.settings.obsidian_enabled">
    <!-- Vault Name -->
    <SubSettingItem
      data-setting-id="setting.plugins.obsidian.vaultName"
      :title="t('setting.plugins.obsidian.vaultName')"
    >
      <InputControl
        :model-value="props.settings.obsidian_vault"
        :placeholder="t('setting.plugins.obsidian.vaultNamePlaceholder')"
        width="md"
        @update:model-value="updateSetting('obsidian_vault', $event)"
      />
    </SubSettingItem>

    <!-- Vault Path -->
    <SubSettingItem
      data-setting-id="setting.plugins.obsidian.vaultPath"
      :title="t(mobileControls ? 'setting.plugins.obsidian.hostVaultPath' : 'setting.plugins.obsidian.vaultPath')"
      :description="server ? t('setting.plugins.obsidian.serverVault') : ''"
      description-display="inline"
      layout="editor"
      required
    >
      <InputControl
        :model-value="props.settings.obsidian_vault_path"
        :disabled="server"
        class="font-mono lg:w-80"
        :placeholder="server ? 'MRRSS_OBSIDIAN_VAULT' : mobileControls ? '/path/to/vault' : 'C:\\Users\\username\\Documents\\Obsidian Vault'"
        width="w-full"
        @update:model-value="updateSetting('obsidian_vault_path', $event)"
      />
    </SubSettingItem>
  </NestedSettingsContainer>
</template>
