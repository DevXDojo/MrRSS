import { flushPromises, shallowMount } from '@vue/test-utils';
import { createI18n } from 'vue-i18n';
import { afterEach, expect, it, vi } from 'vitest';
import en from '@/i18n/locales/en';
import AIProfileModal from './AIProfileModal.vue';

afterEach(() => vi.unstubAllGlobals());

it('tests an edited draft, reusing only a masked saved key', async () => {
  const fetcher = vi.fn(async (_url: string, options?: RequestInit) => {
    if (!options?.body) throw new Error('Expected draft configuration');
    return new Response(
      JSON.stringify({
        config_valid: true,
        connection_success: true,
        model_available: true,
        response_time_ms: 8,
      })
    );
  });
  vi.stubGlobal('fetch', fetcher);
  const wrapper = shallowMount(AIProfileModal, {
    props: {
      isOpen: true,
      editProfileId: 12,
      initialData: {
        name: 'Saved',
        endpoint: 'https://example.org/v1/chat/completions',
        model: 'Old',
        api_key: '****1234',
        custom_headers: '',
        is_default: true,
      },
    },
    global: {
      plugins: [createI18n({ legacy: false, locale: 'en', messages: { en } })],
      stubs: {
        Teleport: true,
        BaseModal: { template: '<div><slot /><slot name="footer" /></div>' },
        SettingItem: { template: '<div><slot /></div>' },
        StatusBoxGroup: {
          props: ['actionButton'],
          template:
            '<button data-test="test-connection" @click="actionButton.onClick()">Test</button>',
        },
      },
    },
  });
  try {
    await wrapper.get(`input[placeholder="${en.setting.ai.aiModelPlaceholder}"]`).setValue('New');
    await wrapper.get('[data-test=test-connection]').trigger('click');
    await flushPromises();
    expect(fetcher.mock.calls[0][0]).toBe('/api/ai/profiles/test-config');
    expect(JSON.parse(String(fetcher.mock.calls[0][1]?.body))).toMatchObject({
      model: 'New',
      profile_id: 12,
    });
    expect(JSON.parse(String(fetcher.mock.calls[0][1]?.body))).not.toHaveProperty('api_key');

    await wrapper.get('input[type=password]').setValue('new-fixture-key');
    await wrapper.get('[data-test=test-connection]').trigger('click');
    await flushPromises();
    const draft = JSON.parse(String(fetcher.mock.calls[1][1]?.body));
    expect(draft).toMatchObject({ model: 'New', api_key: 'new-fixture-key' });
    expect(draft).not.toHaveProperty('profile_id');
  } finally {
    wrapper.unmount();
  }
});
