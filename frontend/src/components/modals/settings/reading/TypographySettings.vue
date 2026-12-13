<script setup lang="ts">
import { computed } from 'vue';
import { resolveFontFamily } from '@/utils/fontDetector';
import { useI18n } from 'vue-i18n';
import { PhTextT, PhTextIndent, PhTextAa } from '@phosphor-icons/vue';
import { SettingGroup, SettingItem, NumberControl } from '@/components/settings';
import FontFamilySelect from '@/components/settings/FontFamilySelect.vue';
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

// Computed values for display (handle string/number conversion)
const displayContentSize = computed(() => {
  return parseInt(String(props.settings.content_font_size), 10) || 16;
});
const displayLineHeight = computed(() => {
  return parseFloat(String(props.settings.content_line_height)) || 1.6;
});

function updateSetting(key: keyof SettingsData, value: any) {
  emit('update:settings', {
    ...props.settings,
    [key]: value,
  });
}
</script>

<template>
  <SettingGroup data-setting-id="setting.tab.typography" :title="t('setting.tab.typography')">
    <template #actions>
      <span
        aria-hidden="true"
        class="font-sample"
        :style="{
          fontFamily: resolveFontFamily(settings.content_font_family),
          fontSize: Math.min(24, Math.max(10, displayContentSize)) + 'px',
        }"
        >Aa 123</span
      >
    </template>
    <!-- Content Font Family -->
    <SettingItem data-setting-id="setting.typography.contentFontFamily" :icon="PhTextT" :title="t('setting.typography.contentFontFamily')">
      <FontFamilySelect
        :model-value="settings.content_font_family"
        @update:model-value="updateSetting('content_font_family', $event)"
      />
    </SettingItem>

    <!-- Content Font Size -->
    <SettingItem data-setting-id="setting.typography.contentFontSize" :icon="PhTextAa" :title="t('setting.typography.contentFontSize')">
      <NumberControl
        :model-value="displayContentSize"
        :min="10"
        :max="24"
        suffix="px"
        @update:model-value="(v) => updateSetting('content_font_size', isNaN(v) ? 16 : v)"
      />
    </SettingItem>

    <!-- Content Line Height -->
    <SettingItem data-setting-id="setting.typography.contentLineHeight" :icon="PhTextIndent" :title="t('setting.typography.contentLineHeight')">
      <NumberControl
        :model-value="displayLineHeight"
        :min="1"
        :max="3"
        :step="0.1"
        @update:model-value="
          (v) => updateSetting('content_line_height', isNaN(v) ? '1.6' : v.toString())
        "
      />
    </SettingItem>
  </SettingGroup>
</template>

<style scoped>
.font-sample {
  color: var(--ui-muted);
  font-variant-numeric: tabular-nums;
  line-height: 1;
}
</style>
