<script setup lang="ts">
import { useI18n } from 'vue-i18n';
import { PhArticleNyTimes, PhBooks, PhImages } from '@phosphor-icons/vue';
import {
  SettingGroup,
  SettingWithToggle,
  SubSettingItem,
  NestedSettingsContainer,
  ToggleControl,
} from '@/components/settings';
import '@/components/settings/styles.css';
import type { SettingsData } from '@/types/settings';

const { t } = useI18n();

interface Props {
  settings: SettingsData;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  'update:settings': [settings: SettingsData];
}>();

function updateSetting(key: keyof SettingsData, value: boolean) {
  emit('update:settings', {
    ...props.settings,
    [key]: value,
  });
}
</script>

<template>
  <SettingGroup data-setting-id="setting.tab.contentSettings" :icon="PhArticleNyTimes" :title="t('setting.tab.contentSettings')">
    <SettingWithToggle
      data-setting-id="setting.feed.enableFullTextFetch"
      :icon="PhArticleNyTimes"
      :title="t('setting.feed.enableFullTextFetch')"
      :description="t('setting.feed.enableFullTextFetchDesc')"
      :model-value="settings.full_text_fetch_enabled"
      @update:model-value="updateSetting('full_text_fetch_enabled', $event)"
    />

    <NestedSettingsContainer v-if="settings.full_text_fetch_enabled">
      <SubSettingItem
        data-setting-id="setting.reading.autoShowAllContent"
        :title="t('setting.reading.autoShowAllContent')"
      >
        <ToggleControl
          :model-value="settings.auto_show_all_content"
          @update:model-value="updateSetting('auto_show_all_content', $event)"
        />
      </SubSettingItem>
    </NestedSettingsContainer>

    <SettingWithToggle
      data-setting-id="setting.reading.relatedArticlesEnabled"
      :icon="PhBooks"
      :title="t('setting.reading.relatedArticlesEnabled')"
      :description="t('setting.reading.relatedArticlesEnabledDesc')"
      :model-value="settings.related_articles_enabled"
      @update:model-value="updateSetting('related_articles_enabled', $event)"
    />

    <SettingWithToggle
      data-setting-id="setting.reading.imageGalleryEnabled"
      :icon="PhImages"
      :title="t('setting.reading.imageGalleryEnabled')"
      :description="t('setting.reading.imageGalleryEnabledDesc')"
      :model-value="settings.image_gallery_enabled"
      @update:model-value="updateSetting('image_gallery_enabled', $event)"
    />
  </SettingGroup>
</template>

<style scoped></style>
