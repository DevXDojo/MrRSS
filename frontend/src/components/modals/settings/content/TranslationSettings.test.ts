import { shallowMount } from '@vue/test-utils';
import { describe, expect, it } from 'vitest';
import { createI18n } from 'vue-i18n';
import en from '@/i18n/locales/en';
import type { SettingsData } from '@/types/settings';
import { SubSettingItem } from '@/components/settings';
import TranslationSettings from './TranslationSettings.vue';

describe('translation provider settings', () => {
  it('attaches Edge help to the provider row only while Edge is selected', async () => {
    const settings = { translation_enabled: true, translation_provider: 'microsoft_edge' } as SettingsData;
    const wrapper = shallowMount(TranslationSettings, {
      props: { settings },
      global: {
        plugins: [createI18n({ legacy: false, locale: 'en', messages: { en } })],
        renderStubDefaultSlot: true,
      },
    });
    const provider = wrapper.findAllComponents(SubSettingItem).find(
      (row) => row.attributes('data-setting-id') === 'setting.content.translationProvider'
    );
    expect(provider?.props('description')).toBe(en.setting.content.microsoftEdgeTranslateDesc);
    await wrapper.setProps({ settings: { ...settings, translation_provider: 'google' } });
    expect(provider?.props('description')).toBe('');
  });
});
