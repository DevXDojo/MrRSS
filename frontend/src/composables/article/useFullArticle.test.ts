import { describe, it, expect, vi, afterEach } from 'vitest';
import { defineComponent, ref, nextTick } from 'vue';
import { mount, flushPromises } from '@vue/test-utils';
import type { Article } from '@/types/models';
import { useFullArticle } from './useFullArticle';
vi.mock('@/utils/mediaProxy', () => ({
  isMediaCacheEnabled: async () => false,
  proxyImagesInHtml: (s: string) => s,
}));
afterEach(() => vi.unstubAllGlobals());
function fixture(auto = true, rssContent = '') {
  const article = ref({ id: 1, url: 'https://example.org/1' } as Article);
  const enabled = ref(true);
  const loading = ref(false);
  const onError = vi.fn();
  const onContent = vi.fn();
  const onAutomaticFallback = vi.fn();
  let result!: ReturnType<typeof useFullArticle>;
  const wrapper = mount(
    defineComponent({
      setup() {
        result = useFullArticle({
          article: () => article.value,
          rssContent: () => rssContent,
          enabled: () => enabled.value,
          automatic: () => auto,
          loading: () => loading.value,
          onError,
          onContent,
          onAutomaticFallback,
          onSuccess: vi.fn(),
        });
        return () => null;
      },
    })
  );
  return {
    article,
    enabled,
    loading,
    onError,
    onContent,
    onAutomaticFallback,
    wrapper,
    get result() {
      return result;
    },
  };
}
function response(content: string) {
  return { ok: true, json: async () => ({ content }) };
}
describe('full article loading', () => {
  it('keeps a complete feed report when automatic extraction returns a loading shell', async () => {
    const shell = '<header>Agent Radar</header><p>Loading…</p>';
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(response(shell)));
    const f = fixture(true, '<h1>Daily report</h1><table><tr><td>Full product details</td></tr></table>');
    await flushPromises();
    expect(f.result.fullArticleContent.value).toBe('');
    expect(f.onContent).not.toHaveBeenCalled();
    expect(f.onAutomaticFallback).toHaveBeenCalledOnce();
    await f.result.fetchFullArticle();
    expect(f.onContent).toHaveBeenCalledWith(shell);
    f.wrapper.unmount();
  });

  it('automatically expands a short feed excerpt when extraction adds content', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(response('<p>The complete daily report</p>')));
    const f = fixture(true, '<p>Daily report</p>');
    await flushPromises();
    expect(f.result.fullArticleContent.value).toBe('<p>The complete daily report</p>');
    expect(f.onAutomaticFallback).not.toHaveBeenCalled();
    f.wrapper.unmount();
  });

  it('reports manual extraction failures without replacing the current reader content', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: false, status: 500 }));
    const f = fixture(false);
    await f.result.fetchFullArticle();
    expect(f.onError).toHaveBeenCalledTimes(1);
    expect(f.onContent).not.toHaveBeenCalled();
    expect(f.result.isFetchingFullArticle.value).toBe(false);
    f.wrapper.unmount();
  });

  it('coalesces manual clicks with an in-flight automatic extraction', async () => {
    let finish!: (value: unknown) => void;
    const fetch = vi.fn(
      () =>
        new Promise((resolve) => {
          finish = resolve;
        })
    );
    vi.stubGlobal('fetch', fetch);
    const f = fixture();
    await nextTick();
    await f.result.fetchFullArticle();
    expect(fetch).toHaveBeenCalledTimes(1);
    finish(response('<p>Clean text</p>'));
    await flushPromises();
    expect(f.onContent).toHaveBeenCalledWith('<p>Clean text</p>');
    f.wrapper.unmount();
  });
  it('loads empty RSS articles once and keeps full text when RSS loading changes', async () => {
    const fetch = vi.fn().mockResolvedValue(response('<p>Full article</p>'));
    vi.stubGlobal('fetch', fetch);
    const f = fixture();
    await flushPromises();
    expect(f.result.fullArticleContent.value).toContain('Full article');
    f.loading.value = true;
    await nextTick();
    f.loading.value = false;
    await flushPromises();
    expect(fetch).toHaveBeenCalledTimes(1);
    f.wrapper.unmount();
  });
  it('rejects old full-text responses after switching A to B to A', async () => {
    const pending: Array<(value: unknown) => void> = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(() => new Promise((resolve) => pending.push(resolve)))
    );
    const f = fixture();
    await nextTick();
    f.article.value = { id: 2 } as Article;
    await nextTick();
    f.article.value = { id: 1 } as Article;
    await nextTick();
    pending[2](response('Fresh A'));
    await flushPromises();
    pending[0](response('Old A'));
    pending[1](response('Old B'));
    await flushPromises();
    expect(f.result.fullArticleContent.value).toBe('Fresh A');
    expect(f.onContent).toHaveBeenCalledTimes(1);
    f.wrapper.unmount();
  });
  it('allows manual retry after automatic failure without a retry loop', async () => {
    const fetch = vi
      .fn()
      .mockResolvedValueOnce({ ok: false })
      .mockResolvedValue(response('Recovered'));
    vi.stubGlobal('fetch', fetch);
    const f = fixture();
    await flushPromises();
    expect(f.onError).not.toHaveBeenCalled();
    await f.result.fetchFullArticle();
    expect(f.result.fullArticleContent.value).toBe('Recovered');
    expect(fetch).toHaveBeenCalledTimes(2);
    f.wrapper.unmount();
  });
  it('honors disabled auto expansion and aborts on unmount', async () => {
    const fetch = vi.fn().mockResolvedValue(response('Manual'));
    vi.stubGlobal('fetch', fetch);
    const f = fixture(false);
    await flushPromises();
    expect(fetch).not.toHaveBeenCalled();
    f.enabled.value = false;
    await f.result.fetchFullArticle();
    expect(fetch).not.toHaveBeenCalled();
    f.enabled.value = true;
    await f.result.fetchFullArticle();
    expect(fetch).toHaveBeenCalledTimes(1);
    const signal = fetch.mock.calls[0][1].signal;
    f.wrapper.unmount();
    expect(signal.aborted).toBe(true);
  });
});
