import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { shallowMount, type VueWrapper } from '@vue/test-utils';
import { createPinia } from 'pinia';
import { createI18n } from 'vue-i18n';
import ArticleContent from './ArticleContent.vue';
import ArticleTitle from './parts/ArticleTitle.vue';
import ArticleBody from './parts/ArticleBody.vue';
import ArticleSummary from './parts/ArticleSummary.vue';
import RelatedArticles from './parts/RelatedArticles.vue';
import { setSettingsFromRawData } from '@/composables/core/useSettings';
import en from '@/i18n/locales/en';
import type { Article } from '@/types/models';
import { resetTranslationCooldown, translationQueue } from '@/utils/translationRequest';

vi.mock('@/composables/article/useArticleRendering', () => ({
  useArticleRendering: () => ({
    enhanceRendering: vi.fn(),
    renderMathFormulas: vi.fn(),
    highlightCodeBlocks: vi.fn(),
  }),
}));

describe('reader translation recovery', () => {
  let wrapper: VueWrapper | undefined;
  beforeEach(() => {
    vi.useFakeTimers();
    resetTranslationCooldown();
    window.showToast = vi.fn();
  });
  afterEach(async () => {
    wrapper?.unmount();
    wrapper = undefined;
    resetTranslationCooldown();
    await vi.advanceTimersByTimeAsync(0);
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });

  function reader(content: string, summary = '', withRelated = false, withTitle = false) {
    const mounted = shallowMount(ArticleContent, {
      props: {
        article: {
          id: 1,
          feed_id: 1,
          title: 'Title',
          summary,
          feed_title: 'Feed',
          published_at: '2026-10-07',
        } as Article,
        articleContent: content,
        isLoadingContent: false,
      },
      global: {
        plugins: [createPinia(), createI18n({ legacy: false, locale: 'en', messages: { en } })],
        stubs: { ArticleTitle: !withTitle, ArticleBody: false, ArticleSpeech: false, TranslationQueueStatus: false, RelatedArticles: !withRelated },
      },
    });
    wrapper = mounted;
    return mounted;
  }

  function mockTranslations(
    limited = false,
    rssSummary = '',
    provider = 'rss',
    preferences: Record<string, string> = {}
  ) {
    let first = true;
    const mock = vi.fn(async (url: string, options?: RequestInit) => {
      if (url === '/api/settings')
        return new Response(
          JSON.stringify({
            translation_enabled: 'true',
            target_language: 'zh',
            translation_trigger_mode: 'auto',
            summary_enabled: rssSummary ? 'true' : 'false',
            summary_provider: provider,
            summary_trigger_mode: provider === 'ai' ? 'auto' : 'manual',
            auto_show_all_content: 'false',
            remember_article_position: 'false',
            show_floating_toc: 'false',
            ai_chat_enabled: 'false',
            ...preferences,
          })
        );
      if (url === '/api/articles/summarize')
        return new Response(
          JSON.stringify({ summary: rssSummary, sentence_count: 2, is_too_short: false })
        );
      if (url === '/api/articles/translate-text') {
        const { text, segments } = JSON.parse(String(options?.body));
        if (Array.isArray(segments))
          return new Response(
            JSON.stringify({
              segments: segments.map((segment: string) => ({ translated_text: `译文 ${segment}` })),
            })
          );
        if (limited && first && text === (rssSummary || 'First paragraph')) {
          first = false;
          return new Response(null, { status: 429, headers: { 'Retry-After': '3' } });
        }
        return new Response(
          JSON.stringify(
            text === '中文原文'
              ? {
                  translated_text: text,
                  skipped: true,
                  reason: 'already_target_language',
                }
              : { translated_text: `译文 ${text}` }
          )
        );
      }
      return new Response('{}');
    });
    vi.stubGlobal('fetch', mock);
    return mock;
  }

  it('skips the related search when disabled and cancels pending work on toggle', async () => {
    vi.stubGlobal('IntersectionObserver', undefined);
    const preferences = { related_articles_enabled: 'false', translation_enabled: 'false' };
    setSettingsFromRawData(preferences);
    const mock = mockTranslations(false, '', 'rss', preferences);
    const view = reader('<p>Short article</p>', '', true);
    const requests = () => mock.mock.calls.filter(([url]) => url.startsWith('/api/articles/related'));
    await vi.advanceTimersByTimeAsync(0);
    expect(view.findComponent(RelatedArticles).exists()).toBe(false);
    expect(requests()).toHaveLength(0);

    mock.mockImplementationOnce((_url, options) => new Promise<Response>((_, reject) => {
      options?.signal?.addEventListener('abort', () => reject(new Error('aborted')));
    }));
    setSettingsFromRawData({ related_articles_enabled: 'true' });
    await vi.advanceTimersByTimeAsync(0);
    expect(requests()).toHaveLength(1);
    setSettingsFromRawData(preferences);
    await vi.advanceTimersByTimeAsync(0);
    expect(requests()[0][1]?.signal?.aborted).toBe(true);
    expect(view.findComponent(RelatedArticles).exists()).toBe(false);
  });

  it('opts both reader headlines into text selection without including the toolbar', async () => {
    mockTranslations(false);
    const view = reader('<p>First paragraph</p>', '', false, true);
    await vi.advanceTimersByTimeAsync(0);
    const header = view.get('[data-article-content] header');
    expect(header.get('h1').classes()).toContain('select-text');
    expect(header.get('p.select-text').text()).toContain('译文');
    expect(header.find('button.select-text').exists()).toBe(false);
  });

  it('reads only the rendered body and cancels playback when the full text replaces it', async () => {
    mockTranslations(false, 'A summary', 'rss', { translation_enabled: 'false' });
    const engine = Object.assign(new EventTarget(), {
      getVoices: () => [{ lang: 'en-US', voiceURI: 'en', name: 'Local', localService: true }],
      speak: vi.fn(),
      cancel: vi.fn(),
    });
    vi.stubGlobal('speechSynthesis', engine);
    vi.stubGlobal('SpeechSynthesisUtterance', class {
      constructor(public text: string) {}
    });
    const view = reader('<p>Body <i>only</i>.</p>', 'A summary');
    await vi.advanceTimersByTimeAsync(0);
    view.getComponent(ArticleTitle).vm.$emit('read-aloud');
    expect(engine.speak).toHaveBeenCalledWith(expect.objectContaining({ text: 'Body only.' }));
    expect(view.get('.prose-content i [aria-current="true"]').text()).toBe('only');
    await view.setProps({ articleContent: '<p>Full text</p>' });
    expect(engine.cancel).toHaveBeenCalledOnce();
    expect(view.find('[data-speech-sentence]').exists()).toBe(false);
  });

  it('translates the whole body on demand while preserving the original title', async () => {
    const mock = mockTranslations(false, '', 'rss', {
      translation_trigger_mode: 'manual',
      translation_skip_title: 'true',
    });
    const view = reader('<p>First paragraph</p><p>Second paragraph</p><p>中文原文</p>');
    await vi.advanceTimersByTimeAsync(0);
    expect(mock.mock.calls.filter(([url]) => url === '/api/articles/translate-text')).toEqual([]);
    expect(view.getComponent(ArticleTitle).props('translateTitleEnabled')).toBe(false);

    const translation = view.vm.translateEntireArticle();
    await vi.advanceTimersByTimeAsync(0);
    await translation;
    const requests = mock.mock.calls
      .filter(([url]) => url === '/api/articles/translate-text')
      .map(([, options]) => JSON.parse(String(options?.body)));
    expect(requests.map(({ text }) => text)).toEqual(['First paragraph', 'Second paragraph', '中文原文']);
    expect(requests.every(({ force }) => force === false)).toBe(true);
    expect(view.findAll('.translation-text')).toHaveLength(2);

    await view.setProps({ translationOnlyOverride: true });
    expect(view.find('.translation-only-mode').exists()).toBe(true);
    expect(view.getComponent(ArticleTitle).props('translatedTitle')).toBe('');
    await view.setProps({ showTranslations: false });
    expect(view.find('.translation-only-mode').exists()).toBe(false);
    expect(view.find('.hide-translations').exists()).toBe(true);
  });

  it('waits through a limit and completes the same paragraphs without labelling mixed content skipped', async () => {
    const mock = mockTranslations(true);
    const view = reader('<p>First paragraph</p><p>Second paragraph</p><p>中文原文</p>');
    await vi.advanceTimersByTimeAsync(0);
    expect(view.findComponent(ArticleBody).props('isTranslatingContent')).toBe(true);
    expect(view.text()).toContain(en.article.translation.waiting);
    expect(view.text()).toContain('3s');
    expect(view.findAll('.translation-text')).toHaveLength(0);
    await vi.advanceTimersByTimeAsync(2000);
    expect(view.text()).toContain('1s');
    expect(view.findAll('.translation-text')).toHaveLength(0);
    await vi.advanceTimersByTimeAsync(5000);
    expect(view.findAll('.translation-text').map((el) => el.text())).toEqual([
      '译文 First paragraph',
      '译文 Second paragraph',
    ]);
    expect(view.findComponent(ArticleBody).props('isTranslatingContent')).toBe(false);
    expect(view.findComponent(ArticleTitle).props('translationSkipped')).toBe(false);
    expect(view.text()).not.toContain(en.article.translation.waiting);
    const paragraphs = mock.mock.calls.filter(
      ([, options]) => options?.body && String(options.body).includes('First paragraph')
    );
    expect(paragraphs).toHaveLength(2);
    expect(window.showToast).not.toHaveBeenCalled();
  });

  it('translates AI paragraphs in article order with section and prior translation context', async () => {
    const mock = mockTranslations(false, '', 'rss', {
      translation_provider: 'ai',
      translation_trigger_mode: 'manual',
    });
    const view = reader(
      '<h2>Setup</h2><p>First paragraph</p><p>Second paragraph</p><h2>Deploy</h2><p>Third paragraph</p>'
    );
    await vi.advanceTimersByTimeAsync(0);
    const translation = view.vm.translateEntireArticle();
    await vi.advanceTimersByTimeAsync(0);
    await translation;

    const requests = mock.mock.calls
      .filter(([url]) => url === '/api/articles/translate-text')
      .map(([, options]) => JSON.parse(String(options?.body)));
    expect(requests[0].text).toBe('Title');
    const batches = requests.slice(1);
    expect(batches.map((request) => request.segments)).toEqual([
      ['Setup', 'First paragraph', 'Second paragraph'],
      ['Deploy', 'Third paragraph'],
    ]);
    expect(batches[1].article_context).toEqual({
      title: 'Title',
      heading: 'Deploy',
      previous: 'Second paragraph',
      previous_translation: '译文 Second paragraph',
    });
    expect(view.findAll('.translation-text')).toHaveLength(5);
  });

  it('cancels the old article while waiting and translates the new selection', async () => {
    const mock = mockTranslations(true);
    const view = reader('<p>First paragraph</p><p>Must not request this later</p>');
    await vi.advanceTimersByTimeAsync(0);
    await view.setProps({
      article: { id: 2, feed_id: 1, title: 'New title', published_at: '2026-10-07' } as Article,
      articleContent: '<p>New paragraph</p>',
    });
    await vi.advanceTimersByTimeAsync(6000);
    expect(view.findAll('.translation-text').map((el) => el.text())).toEqual([
      '译文 New paragraph',
    ]);
    expect(
      mock.mock.calls.some(([, options]) => String(options?.body).includes('Must not request'))
    ).toBe(false);
    expect(translationQueue.value.pending).toBe(0);
    expect(window.showToast).not.toHaveBeenCalled();
  });

  it('clears the already-target status when changing articles', async () => {
    mockTranslations();
    const view = reader('<p>中文原文</p>');
    await vi.advanceTimersByTimeAsync(0);
    expect(view.findComponent(ArticleTitle).props('translationSkipped')).toBe(true);
    await view.setProps({
      article: { id: 2, feed_id: 1, title: 'New title', published_at: '2026-10-07' } as Article,
      articleContent: '<p>English text</p>',
    });
    await vi.advanceTimersByTimeAsync(0);
    expect(view.findComponent(ArticleTitle).props('translationSkipped')).toBe(false);
    expect(view.find('.translation-text').text()).toBe('译文 English text');
  });

  it('keeps the RSS summary visible while waiting without blocking title translation', async () => {
    const summary = 'Original RSS summary';
    const mock = mockTranslations(true, summary);
    const view = reader('<p>English paragraph</p>', summary);
    await vi.advanceTimersByTimeAsync(0);
    const summaryView = view.findComponent(ArticleSummary);
    expect(summaryView.props('summaryResult').summary).toBe(summary);
    expect(summaryView.props('isTranslatingSummary')).toBe(true);
    expect(
      mock.mock.calls.some(
        ([, options]) => options?.body && JSON.parse(String(options.body)).text === 'Title'
      )
    ).toBe(true);
    await vi.advanceTimersByTimeAsync(6000);
    expect(summaryView.props('translatedSummary').text).toBe(`译文 ${summary}`);
    expect(summaryView.props('isTranslatingSummary')).toBe(false);
    expect(window.showToast).not.toHaveBeenCalled();
  });

  it.each(['local', 'ai'])('translates an already generated %s summary', async (provider) => {
    const summary = 'Automatically generated English summary';
    mockTranslations(false, summary, provider);
    const view = reader('<p>English paragraph</p>', summary);
    await vi.advanceTimersByTimeAsync(0);
    expect(view.findComponent(ArticleSummary).props('translatedSummary').text).toBe(
      `译文 ${summary}`
    );
    expect(view.findComponent(ArticleSummary).props('summaryResult').summary).toBe(summary);
  });

  it('keeps automatic failures quiet while preserving explicit translation errors', async () => {
    const mock = mockTranslations();
    const defaults = mock.getMockImplementation()!;
    mock.mockImplementation(async (url, options) =>
      url === '/api/articles/translate-text'
        ? new Response('{}', { status: 500 })
        : defaults(url, options)
    );
    const view = reader('<p>English paragraph</p>');
    await vi.advanceTimersByTimeAsync(0);
    expect(window.showToast).not.toHaveBeenCalled();
    expect(view.text()).toContain('English paragraph');
    view.findComponent(ArticleTitle).vm.$emit('force-translate');
    await vi.advanceTimersByTimeAsync(0);
    expect(window.showToast).toHaveBeenCalledTimes(1);
  });
});
