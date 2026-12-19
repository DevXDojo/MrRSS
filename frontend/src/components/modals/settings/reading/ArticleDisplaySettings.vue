<script setup lang="ts">
import { mobileControls } from '@/composables/ui/useReaderLayout';
import { useI18n } from 'vue-i18n';
import { computed } from 'vue';
import { formatExactDateTime } from '@/utils/date';
import {
  PhBrowser,
  PhCalendarBlank,
  PhClock,
  PhEyeSlash,
  PhImage,
  PhListNumbers,
  PhSquaresFour,
  PhTimer,
} from '@phosphor-icons/vue';
import { NestedSettingsContainer, SettingGroup, SettingWithToggle, SettingWithSelect, SubSettingItem, ToggleControl } from '@/components/settings';
import '@/components/settings/styles.css';
import type { SettingsData } from '@/types/settings';
import {
  articleTableColumns,
  parseArticleTableColumns,
  type ArticleTableColumn,
} from '@/utils/articleTable';

const { t, locale } = useI18n();

interface Props {
  settings: SettingsData;
}

const props = defineProps<Props>();
const datePreview = computed(() =>
  formatExactDateTime('2026-12-31T15:04:00', locale.value, props.settings)
);
const visibleTableColumns = computed(() =>
  parseArticleTableColumns(props.settings.article_table_columns)
);
function toggleTableColumn(column: ArticleTableColumn, enabled: boolean): void {
  const columns = new Set(visibleTableColumns.value);
  if (enabled) columns.add(column);
  else columns.delete(column);
  updateSetting(
    'article_table_columns',
    JSON.stringify(articleTableColumns.filter((item) => item === 'title' || columns.has(item)))
  );
}

const emit = defineEmits<{
  'update:settings': [settings: SettingsData];
}>();

function updateSetting(key: keyof SettingsData, value: string | number | boolean) {
  emit('update:settings', {
    ...props.settings,
    [key]: value,
  });
}
</script>

<template>
  <SettingGroup
    data-setting-id="setting.tab.articleDisplay"
    :title="t('setting.tab.articleDisplay')"
  >
    <SettingWithSelect
      data-setting-id="setting.reading.dateFormat"
      :icon="PhCalendarBlank"
      :title="t('setting.reading.dateFormat')"
      :model-value="settings.date_format"
      :options="[
        { value: 'locale', label: t('setting.reading.localeFormat') },
        { value: 'yyyy-mm-dd', label: '2026-12-31' },
        { value: 'mm/dd/yyyy', label: '12/31/2026' },
        { value: 'dd/mm/yyyy', label: '31/12/2026' },
        { value: 'dd.mm.yyyy', label: '31.12.2026' },
      ]"
      width="md"
      @update:model-value="updateSetting('date_format', $event)"
    />
    <SettingWithSelect
      data-setting-id="setting.reading.timeFormat"
      :icon="PhClock"
      :title="t('setting.reading.timeFormat')"
      :model-value="settings.time_format"
      :options="[
        { value: 'locale', label: t('setting.reading.localeFormat') },
        { value: '12h', label: t('setting.reading.timeFormat12') },
        { value: '24h', label: t('setting.reading.timeFormat24') },
      ]"
      width="md"
      @update:model-value="updateSetting('time_format', $event)"
    >
      <template #meta
        ><span class="tabular-nums text-[var(--ui-accent-text)]">{{
          t('setting.reading.dateTimePreview', { value: datePreview })
        }}</span></template
      >
    </SettingWithSelect>
    <SettingWithToggle
      data-setting-id="setting.reading.relativeTime"
      :icon="PhTimer"
      :title="t('setting.reading.relativeTime')"
      :description="t(mobileControls ? 'setting.reading.relativeTimeMobile' : 'setting.reading.relativeTimeDesc')"
      :model-value="settings.relative_time"
      @update:model-value="updateSetting('relative_time', $event)"
    />
    <SettingWithSelect
      data-setting-id="setting.reading.defaultViewMode"
      :icon="PhBrowser"
      :title="t('setting.reading.defaultViewMode')"
      :model-value="settings.default_view_mode"
      :options="[
        { value: 'original', label: t('article.action.viewModeOriginal') },
        { value: 'rendered', label: t('article.action.viewModeRendered') },
        { value: 'external', label: t('article.action.viewModeExternal') },
      ]"
      width="md"
      @update:model-value="updateSetting('default_view_mode', $event)"
    />

    <SettingWithToggle
      data-setting-id="setting.reading.showArticlePreviewImages"
      :icon="PhImage"
      :title="t('setting.reading.showArticlePreviewImages')"
      :model-value="settings.show_article_preview_images"
      @update:model-value="updateSetting('show_article_preview_images', $event)"
    />

    <SettingWithToggle
      v-if="!mobileControls"
      data-setting-id="setting.reading.showFloatingToc"
      :icon="PhListNumbers"
      :title="t('setting.reading.showFloatingToc')"
      :model-value="settings.show_floating_toc"
      @update:model-value="updateSetting('show_floating_toc', $event)"
    />

    <SettingWithToggle
      data-setting-id="setting.reading.showUnreadCounts"
      :icon="PhEyeSlash"
      :title="t('setting.reading.showUnreadCounts')"
      :model-value="settings.show_unread_counts"
      @update:model-value="updateSetting('show_unread_counts', $event)"
    />

    <SettingWithSelect
      data-setting-id="setting.typography.layoutMode"
      :icon="PhSquaresFour"
      :title="t('setting.typography.layoutMode')"
      :model-value="mobileControls && settings.layout_mode === 'table' ? 'normal' : settings.layout_mode"
      :options="[
        { value: 'normal', label: t('setting.typography.layoutModeNormal') },
        { value: 'compact', label: t('setting.typography.layoutModeCompact') },
        { value: 'card', label: t('setting.typography.layoutModeCard') },
        ...(mobileControls ? [] : [{ value: 'table', label: t('setting.typography.layoutModeTable') }]),
      ]"
      width="md"
      @update:model-value="updateSetting('layout_mode', $event)"
    />
    <NestedSettingsContainer v-if="!mobileControls && settings.layout_mode === 'table'">
      <SubSettingItem
        :data-setting-id="'tableColumn.' + column"
        v-for="column in articleTableColumns.filter((item) => item !== 'title')"
        :key="column"
        :title="t('article.table.showColumn', { name: t(`article.table.${column}`) })"
      >
        <ToggleControl
          :aria-label="t('article.table.showColumn', { name: t(`article.table.${column}`) })"
          :model-value="visibleTableColumns.includes(column)"
          @update:model-value="toggleTableColumn(column, $event)"
        />
      </SubSettingItem>
    </NestedSettingsContainer>
  </SettingGroup>
</template>

<style scoped></style>
