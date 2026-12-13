import { afterEach, describe, expect, it, vi } from 'vitest';
import { mount } from '@vue/test-utils';
import { createI18n } from 'vue-i18n';
import { setSettingsFromRawData, useSettings } from './useSettings';

function mountSettings() {
  return mount(
    { setup: useSettings, template: '<div />' },
    { global: { plugins: [createI18n({ legacy: false })] } }
  );
}

afterEach(() => {
  vi.unstubAllGlobals();
  setSettingsFromRawData({});
});

describe('settings refresh', () => {
  it('preserves edits made while opening settings until autosave can run', async () => {
    setSettingsFromRawData({ theme_color: 'blue', update_interval: '30' });
    const wrapper = mountSettings();
    vi.stubGlobal('fetch', async () =>
      Response.json({ theme_color: 'blue', update_interval: '30' })
    );
    const loading = wrapper.vm.fetchSettings();
    wrapper.vm.settings = { ...wrapper.vm.settings, theme_color: 'purple', update_interval: 45 };
    expect(await loading).toMatchObject({ theme_color: 'purple', update_interval: 45 });
    expect(wrapper.vm.settings.theme_color).toBe('purple');
    wrapper.unmount();
  });

  it('keeps the newest refresh when multiple controls load settings at once', async () => {
    const wrapper = mountSettings();
    let resolveFirst!: (response: Response) => void;
    const first = new Promise<Response>((resolve) => {
      resolveFirst = resolve;
    });
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockReturnValueOnce(first)
        .mockResolvedValueOnce(Response.json({ theme_color: 'green' }))
    );
    const older = wrapper.vm.fetchSettings();
    const newer = wrapper.vm.fetchSettings();
    await newer;
    resolveFirst(Response.json({ theme_color: 'blue' }));
    await older;
    expect(wrapper.vm.settings.theme_color).toBe('green');
    wrapper.unmount();
  });
});
