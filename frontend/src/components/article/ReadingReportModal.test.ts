import { flushPromises, shallowMount } from '@vue/test-utils';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { createI18n } from 'vue-i18n';
import en from '@/i18n/locales/en';
import type { Article } from '@/types/models';
import ReadingReportModal from './ReadingReportModal.vue';

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

describe('Reading report source selection', () => {
  it('uses the list selection and can add a source past the first twenty articles', async () => {
    vi.useFakeTimers();
    const fetcher = vi.fn(async (url: string, ..._options: [RequestInit?]) => {
      return new Response(JSON.stringify(url === '/api/ai/profiles' ? [] : { sources: [] }));
    });
    vi.stubGlobal('fetch', fetcher);

    const wrapper = shallowMount(ReadingReportModal, {
      props: {
        articles: Array.from({ length: 75 }, (_, i) => ({
          id: i + 1,
          title: `Article number ${i + 1}`,
          feed_title: 'Readables',
        })) as Article[],
        initialSelection: [42],
      },
      global: {
        plugins: [createI18n({ legacy: false, locale: 'en', messages: { en } })],
        stubs: { BaseModal: { template: '<div><slot /><slot name="footer" /></div>' } },
      },
    });
    try {
      await vi.advanceTimersByTimeAsync(250);
      await flushPromises();
      const latestPreview = () => {
        const args = fetcher.mock.calls.findLast(([url]) => url.endsWith('/preview'));
        return JSON.parse(String(args?.[1]?.body));
      };
      expect(latestPreview().article_ids).toEqual([42]);
      await wrapper.get('input[type=search]').setValue('Article number 71');
      await wrapper.get('input[type=checkbox]').setValue(true);
      await wrapper.get('textarea').setValue('Deployment');
      await vi.advanceTimersByTimeAsync(250);
      await flushPromises();
      expect(latestPreview()).toEqual({ article_ids: [42, 71], focus: 'Deployment' });
    } finally {
      wrapper.unmount();
    }
  });
});
