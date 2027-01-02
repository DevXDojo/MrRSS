import { shallowMount } from '@vue/test-utils';
import { afterEach, expect, it, vi } from 'vitest';
import i18n from '@/i18n';
import AboutTab from './AboutTab.vue';

const originalLocale = i18n.global.locale.value;

afterEach(() => {
  i18n.global.locale.value = originalLocale;
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

it.each(['en-US', 'zh-CN'] as const)('shows the current year in the %s copyright', (locale) => {
  vi.setSystemTime(new Date(2031, 0, 1));
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(Response.json({ version: '1.0.0' })));
  i18n.global.locale.value = locale;
  const wrapper = shallowMount(AboutTab, { global: { plugins: [i18n] } });
  try {
    expect(wrapper.get('.about-footer').text()).toContain('© 2031 MrRSS');
  } finally {
    wrapper.unmount();
  }
});
