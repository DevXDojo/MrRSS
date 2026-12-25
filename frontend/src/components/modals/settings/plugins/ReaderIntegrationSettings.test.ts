import { mount } from '@vue/test-utils';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { settingsDefaults } from '@/config/defaults';
import { InputControl } from '@/components/settings';
import type { SettingsData } from '@/types/settings';
import ReaderIntegrationSettings from './ReaderIntegrationSettings.vue';
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }));
vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ theme: 'light', startFreshRSSStatusPolling: vi.fn() }),
}));
const originalConfirm = window.showConfirm;
afterEach(() => {
  window.showConfirm = originalConfirm;
  vi.unstubAllGlobals();
});
describe('independent reader settings', () => {
  it('requires consent and selects just one target for new subscriptions', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => Response.json({ last_sync_time: null })));
    window.showConfirm = vi.fn().mockResolvedValueOnce(false).mockResolvedValueOnce(true);
    const settings = {
      ...settingsDefaults,
      miniflux_enabled: true,
      freshrss_enabled: true,
      reader_subscription_target: 'freshrss',
    } as SettingsData;
    const wrapper = mount(ReaderIntegrationSettings, { props: { settings, provider: 'miniflux' } });
    const input = wrapper.get<HTMLInputElement>('input[aria-label="setting.freshrss.sendNew"]');
    await input.setValue(true);
    expect(input.element.checked).toBe(false);
    expect(wrapper.emitted('update:settings')).toBeUndefined();
    await input.setValue(true);
    expect(wrapper.emitted('update:settings')?.[0][0]).toMatchObject({
      reader_subscription_target: 'miniflux',
      freshrss_enabled: true,
    });
    wrapper.unmount();
  });

  it('edits Miniflux credentials without overwriting the configured FreshRSS account', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => Response.json({ last_sync_time: null }))
    );
    const settings = {
      ...settingsDefaults,
      freshrss_enabled: true,
      miniflux_enabled: true,
      freshrss_server_url: 'https://fresh.example',
      miniflux_server_url: 'https://mini.example',
    } as SettingsData;
    const wrapper = mount(ReaderIntegrationSettings, { props: { settings, provider: 'miniflux' } });
    const url = wrapper.findAllComponents(InputControl)[0];
    expect(url.props('modelValue')).toBe('https://mini.example');
    url.vm.$emit('update:modelValue', 'https://new-mini.example');
    const updated = wrapper.emitted('update:settings')?.[0][0] as SettingsData;
    expect(updated.miniflux_server_url).toBe('https://new-mini.example');
    expect(updated.freshrss_server_url).toBe('https://fresh.example');
    expect(updated.freshrss_enabled).toBe(true);
    wrapper.unmount();
  });
});
