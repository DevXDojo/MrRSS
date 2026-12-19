<script setup lang="ts">
import { mobileControls } from '@/composables/ui/useReaderLayout';
import { computed, inject } from 'vue';
import { System } from '@wailsio/runtime';
import { useI18n } from 'vue-i18n';
import {
  PhMoon,
  PhCheck,
  PhSwatches,
  PhTranslate,
  PhPower,
  PhArchiveTray,
  PhTextT,
  PhTextAa,
  PhRss,
} from '@phosphor-icons/vue';
import {
  SettingGroup,
  SettingItem,
  SettingWithToggle,
  SettingWithSelect,
  NumberControl,
  NestedSettingsContainer,
  SubSettingItem,
  ToggleControl,
} from '@/components/settings';
import FontFamilySelect from '@/components/settings/FontFamilySelect.vue';
import TickerSettings from './TickerSettings.vue';
import { tickerPreferencesKey } from '@/components/ticker/useTickerPreferences';
import { normalizeThemeColor, themeColors } from '@/config/themeColors';
import type { SettingsData } from '@/types/settings';

const { t } = useI18n();
const desktop = System.IsDesktop();
const tickerPreferences = inject(tickerPreferencesKey, undefined);

interface Props {
  settings: SettingsData;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  'update:settings': [settings: SettingsData];
}>();

const displayUiSize = computed(() => {
  return parseInt(props.settings.ui_font_size as any) || 16;
});
const selectedThemeColor = computed(() => normalizeThemeColor(props.settings.theme_color));

function updateSetting(key: keyof SettingsData, value: any) {
  emit('update:settings', {
    ...props.settings,
    [key]: value,
  });
}

function updateUiFontSize(value: number) {
  const nextValue = Number.isFinite(value) ? Math.min(20, Math.max(12, value)) : 16;
  updateSetting('ui_font_size', nextValue);
}
</script>

<template>
  <SettingGroup
    data-setting-id="setting.general.application"
    :title="t('setting.general.application')"
  >
    <SettingWithSelect
      data-setting-id="setting.general.theme"
      :icon="PhMoon"
      :title="t('setting.general.theme')"
      :model-value="settings.theme"
      :options="[
        { value: 'light', label: t('setting.general.light') },
        { value: 'dark', label: t('setting.general.dark') },
        { value: 'auto', label: t('setting.general.auto') },
      ]"
      width="md"
      @update:model-value="updateSetting('theme', $event)"
    />

    <SettingItem
      data-setting-id="setting.general.themeColor"
      :icon="PhSwatches"
      :title="t('setting.general.themeColor')"
    >
      <fieldset
        class="theme-choices w-full flex min-w-0 flex-wrap justify-end gap-1.5"
        :aria-label="t('setting.general.themeColor')"
      >
        <label v-for="color in themeColors" :key="color" class="relative cursor-pointer">
          <input
            type="radio"
            name="theme-color"
            :value="color"
            :checked="color === selectedThemeColor"
            class="peer sr-only"
            @change="updateSetting('theme_color', color)"
          />
          <span
            class="flex min-h-8 items-center gap-2 px-1.5 text-xs transition-colors hover:text-accent peer-checked:text-[var(--ui-accent-text)] peer-checked:font-semibold peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-accent"
          >
            <span
              :data-theme-color="color"
              class="theme-sample grid size-4 shrink-0 place-items-center rounded-full bg-[var(--accent-color)] text-bg-primary"
              :class="color === selectedThemeColor ? 'outline-2 outline-offset-2 outline-[var(--accent-color)]' : 'ring-1 ring-inset ring-black/10'"
              aria-hidden="true"
            >
              <PhCheck v-if="color === selectedThemeColor" :size="11" weight="bold" />
            </span>
            {{ t(`setting.general.themeColors.${color}`) }}
          </span>
        </label>
      </fieldset>
    </SettingItem>

    <SettingWithSelect
      data-setting-id="setting.general.language"
      :icon="PhTranslate"
      :title="t('setting.general.language')"
      :model-value="settings.language"
      :options="[
        { value: 'en-US', label: t('common.language.english') },
        { value: 'zh-CN', label: t('common.language.chinese') },
      ]"
      width="md"
      @update:model-value="updateSetting('language', $event)"
    />

    <SettingItem data-setting-id="setting.general.uiFontFamily" :icon="PhTextT" :title="t('setting.general.uiFontFamily')">
      <FontFamilySelect
        :model-value="settings.ui_font_family"
        @update:model-value="updateSetting('ui_font_family', $event)"
      />
    </SettingItem>

    <SettingItem data-setting-id="setting.general.uiFontSize" :icon="PhTextAa" :title="t('setting.general.uiFontSize')">
      <NumberControl
        stepper
        :model-value="displayUiSize"
        :min="12"
        :max="20"
        suffix="px"
        @update:model-value="updateUiFontSize"
      />
    </SettingItem>

  </SettingGroup>

  <SettingGroup v-if="!mobileControls" :title="t('setting.general.desktop')">
    <SettingWithToggle
      data-setting-id="setting.general.startupOnBoot"
      :icon="PhPower"
      :title="t('setting.general.startupOnBoot')"
      :model-value="settings.startup_on_boot"
      @update:model-value="updateSetting('startup_on_boot', $event)"
    />

    <NestedSettingsContainer v-if="settings.startup_on_boot">
      <SubSettingItem
        data-setting-id="setting.general.startupMinimized"
        :title="t('setting.general.startupMinimized')"
      >
        <ToggleControl
          :model-value="settings.startup_minimized"
          @update:model-value="updateSetting('startup_minimized', $event)"
        />
      </SubSettingItem>
    </NestedSettingsContainer>

    <SettingWithToggle
      data-setting-id="setting.general.closeToTray"
      :icon="PhArchiveTray"
      :title="t('setting.general.closeToTray')"
      :model-value="settings.close_to_tray"
      @update:model-value="updateSetting('close_to_tray', $event)"
    />

    <div v-if="desktop" id="desktop-ticker-settings" tabindex="-1" class="scroll-mt-3">
      <SettingItem
        data-setting-id="setting.ticker.title"
        :icon="PhRss"
        :title="t('setting.ticker.title')"
      >
        <ToggleControl
          :model-value="settings.ticker_enabled"
          :aria-label="t('setting.ticker.enabled')"
          @update:model-value="updateSetting('ticker_enabled', $event)"
        />
      </SettingItem>
      <NestedSettingsContainer v-if="settings.ticker_enabled">
        <TickerSettings :settings="settings" @update:settings="emit('update:settings', $event)" />
      </NestedSettingsContainer>
      <button
        v-if="tickerPreferences?.status.value === 'error'"
        class="text-xs text-[var(--overlay-danger)] mt-2 underline underline-offset-2"
        role="alert"
        @click="tickerPreferences?.saveNow()"
      >
        {{ t('setting.ticker.saveFailed') }} · {{ t('setting.ticker.retry') }}
      </button>
    </div>
  </SettingGroup>
</template>

<style scoped>
@media (width < 768px) {
  .theme-choices {
    display: grid;
    grid-template-columns: repeat(5, minmax(0, 1fr));
    gap: 0.125rem;
  }
  .theme-choices label > span {
    flex-direction: column;
    padding-inline: 0;
    font-size: clamp(11px, 3.2vw, 12px);
    text-align: center;
    padding: 0.625rem 0.125rem;
    overflow-wrap: anywhere;
  }
  .theme-choices .theme-sample { width: 1.5rem; height: 1.5rem; }
}
.theme-sample {
  background-image: linear-gradient(
    135deg,
    transparent 61%,
    color-mix(in srgb, var(--accent-companion) 75%, var(--accent-color)) 62%
  );
}
</style>
