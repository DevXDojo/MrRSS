import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils';
import { createPinia } from 'pinia';
import { createI18n } from 'vue-i18n';
import RelatedArticles from './RelatedArticles.vue';
import en from '@/i18n/locales/en';
import { useAppStore } from '@/stores/app';
import { resetTranslationCooldown } from '@/utils/translationRequest';

const titleTranslation = {
  visible: true,
  translationOnly: false,
  manual: false,
  targetLanguage: 'zh',
  provider: 'google',
};
const first = { id: 10, title: 'The first related title', feed_id: 7, feed_title: 'Tech news' };
const second = { id: 20, title: 'The second related title', feed_id: 7, feed_title: 'Tech news' };

describe('related article titles', () => {
  let wrapper: VueWrapper | undefined;

  beforeEach(() => {
    vi.stubGlobal('IntersectionObserver', undefined);
    resetTranslationCooldown();
  });

  afterEach(() => {
    wrapper?.unmount();
    vi.unstubAllGlobals();
    resetTranslationCooldown();
  });

  function mountRelated(translation = titleTranslation) {
    const pinia = createPinia();
    const view = mount(RelatedArticles, {
      props: { articleId: 1, titleTranslation: translation },
      global: {
        plugins: [pinia, createI18n({ legacy: false, locale: 'en', messages: { en } })],
      },
    });
    useAppStore(pinia).feeds = [
      {
        id: 7,
        title: 'Tech news',
        url: 'https://example.test/rss',
        image_url: 'https://example.test/logo.png',
        category: '',
        last_fetched_at: '',
      },
    ];
    return view;
  }

  function mockRequests(
    translationResponse: (text: string, lang: string) => Response | Promise<Response> = (
      text,
      lang
    ) => Response.json({ translated_text: `${lang} ${text}` })
  ) {
    const translate = vi.fn(translationResponse);
    vi.stubGlobal('fetch', async (url: string, options?: RequestInit) => {
      if (url === '/api/articles/related?id=1') return Response.json([first]);
      if (url === '/api/articles/related?id=2') return Response.json([second]);
      if (url === '/api/articles/translate-text') {
        const { text, target_language } = JSON.parse(String(options?.body));
        return translate(text, target_language);
      }
      return new Response(null, { status: 404 });
    });
    return translate;
  }

  it('uses the existing target language and renders the feed logo next to its name', async () => {
    const translate = mockRequests(() => Response.json({ translated_text: '相关文章译文' }));
    const view = mountRelated();
    wrapper = view;
    await flushPromises();
    expect(translate.mock.calls).toEqual([[first.title, 'zh']]);
    expect(view.text()).toContain(first.title);
    expect(view.text()).toContain('相关文章译文');
    expect(view.get('li img').attributes('src')).toBe('https://example.test/logo.png');
    expect(view.get('li button').text()).toContain('Tech news');

    await view.setProps({ titleTranslation: { ...titleTranslation, translationOnly: true } });
    expect(view.text()).not.toContain(first.title);
    expect(view.text()).toContain('相关文章译文');

    await view.setProps({ titleTranslation: { ...titleTranslation, visible: false } });
    expect(view.text()).toContain(first.title);
    expect(view.text()).not.toContain('相关文章译文');
    expect(translate).toHaveBeenCalledTimes(1);
  });

  it('waits for an explicit action in manual mode and leaves the original visible when already translated', async () => {
    const translate = mockRequests((text) =>
      Response.json({ translated_text: text, skipped: true })
    );
    const view = mountRelated({ ...titleTranslation, manual: true, translationOnly: true });
    wrapper = view;
    await flushPromises();
    expect(translate).not.toHaveBeenCalled();
    await view.get('section > div button').trigger('click');
    await flushPromises();
    expect(translate).toHaveBeenCalledWith(first.title, 'zh');
    expect(view.get('li button').text()).toContain(first.title);
    expect(view.find('section > div button').exists()).toBe(false);
  });

  it('discards a pending translation when the selected article and language change', async () => {
    let finishFirst: (response: Response) => void = () => {};
    const pending = new Promise<Response>((resolve) => {
      finishFirst = resolve;
    });
    const translate = mockRequests((text, lang) =>
      text === first.title ? pending : Response.json({ translated_text: `${lang} translation` })
    );
    const view = mountRelated();
    wrapper = view;
    await flushPromises();
    await view.setProps({
      articleId: 2,
      titleTranslation: { ...titleTranslation, targetLanguage: 'en' },
    });
    await flushPromises();
    finishFirst(Response.json({ translated_text: '过期的翻译' }));
    await flushPromises();
    expect(translate.mock.calls).toEqual([
      [first.title, 'zh'],
      [second.title, 'en'],
    ]);
    expect(view.text()).toContain(second.title);
    expect(view.text()).toContain('en translation');
    expect(view.text()).not.toContain('过期的翻译');
  });
});
