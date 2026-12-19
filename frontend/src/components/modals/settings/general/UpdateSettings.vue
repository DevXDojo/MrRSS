<script setup lang="ts">
import { mobileControls } from '@/composables/ui/useReaderLayout';
import { useI18n } from 'vue-i18n';
import { PhArrowsClockwise, PhBell } from '@phosphor-icons/vue';
import {
  SettingGroup,
  SettingWithToggle,
  SettingWithSelect,
  SubSettingItem,
  NumberControl,
  NestedSettingsContainer,
} from '@/components/settings';
import '@/components/settings/styles.css';
import type { SettingsData } from '@/types/settings';
import { formatDate } from '@/utils/date';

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
  <SettingGroup data-setting-id="setting.update.updates" :title="t('setting.update.updates')">
    <SettingWithToggle
      v-if="!mobileControls"
      data-setting-id="setting.update.updateCheckEnabled"
      :icon="PhBell"
      :title="t('setting.update.updateCheckEnabled')"
      :description="t('setting.update.updateCheckEnabledDesc')"
      :model-value="settings.update_check_enabled"
      @update:model-value="updateSetting('update_check_enabled', $event)"
    />

    <!-- Refresh Mode -->
    <SettingWithSelect
      data-setting-id="setting.feed.refreshMode"
      :icon="PhArrowsClockwise"
      :title="t('setting.feed.refreshMode')"
      :model-value="settings.refresh_mode"
      :options="[
        { value: 'fixed', label: t('setting.feed.fixedInterval') },
        { value: 'intelligent', label: t('setting.feed.intelligentInterval') },
        { value: 'never', label: t('setting.feed.neverRefresh') },
      ]"
      width="md"
      @update:model-value="updateSetting('refresh_mode', $event)"
    />

    <!-- Auto Update Interval (shown when fixed mode is selected) -->
    <NestedSettingsContainer v-if="settings.refresh_mode === 'fixed'">
      <SubSettingItem
        data-setting-id="setting.update.autoUpdateInterval"
        :title="t('setting.update.autoUpdateInterval')"
      >
        <template #meta>
          {{ t('sidebar.activity.lastGlobalRefresh') }}:
          <span class="theme-number inline-block max-w-full">{{
            formatDate(props.settings.last_global_refresh, props.settings.language, t)
          }}</span>
        </template>
        <NumberControl
          :model-value="settings.update_interval"
          :min="1"
          :suffix="t('common.time.minutes')"
          @update:model-value="updateSetting('update_interval', $event)"
        />
      </SubSettingItem>
    </NestedSettingsContainer>
  </SettingGroup>
</template>

<style scoped></style>
