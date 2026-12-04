import { ref, watch, onBeforeUnmount } from 'vue';
import type { Article } from '@/types/models';
import { isMediaCacheEnabled, proxyImagesInHtml } from '@/utils/mediaProxy';

interface Options {
  article: () => Article;
  rssContent: () => string;
  enabled: () => boolean;
  automatic: () => boolean;
  loading: () => boolean;
  onContent: (content: string) => void | Promise<void>;
  onAutomaticFallback: () => void;
  onError: () => void;
  onSuccess: () => void;
}

function articleContentSize(html: string) {
  const template = document.createElement('template');
  template.innerHTML = html;
  return {
    text: (template.content.textContent ?? '').replace(/\s+/g, '').length,
    media: template.content.querySelectorAll('img, video, audio, iframe, table').length,
  };
}

function improvesOnFeedContent(feed: string, extracted: string): boolean {
  const candidate = articleContentSize(extracted);
  if (!feed) return candidate.text > 0 || candidate.media > 0;
  const original = articleContentSize(feed);
  return candidate.text >= original.text && candidate.media >= original.media &&
    (candidate.text > original.text || candidate.media > original.media);
}

export function useFullArticle(options: Options) {
  const content = ref('');
  const loading = ref(false);
  let generation = 0;
  let controller: AbortController | null = null;
  let attempted: number | null = null;

  function reset() {
    generation += 1;
    controller?.abort();
    controller = null;
    content.value = '';
    loading.value = false;
    attempted = null;
  }

  async function fetchFullArticle(automatic = false) {
    const article = options.article();
    if (!article?.id || !options.enabled() || loading.value) return;
    const requestId = ++generation;
    controller?.abort();
    controller = new AbortController();
    attempted = article.id;
    loading.value = true;
    const current = () => requestId === generation && options.article()?.id === article.id;
    try {
      const response = await fetch(`/api/articles/fetch-full?id=${article.id}`, {
        method: 'POST',
        signal: controller.signal,
      });
      if (!response.ok) throw new Error(`Full article: ${response.status}`);
      const data = await response.json();
      if (!current()) return;
      if (typeof data.content !== 'string' || !data.content.trim())
        throw new Error('Empty article');
      if (automatic && !improvesOnFeedContent(options.rssContent(), data.content)) {
        options.onAutomaticFallback();
        return;
      }
      const cacheEnabled = await isMediaCacheEnabled();
      if (!current()) return;
      content.value = cacheEnabled
        ? proxyImagesInHtml(data.content, data.feed_url || article.url)
        : data.content;
      if (!automatic) options.onSuccess();
      await options.onContent(content.value);
    } catch (error) {
      if (!current()) return;
      if (automatic) options.onAutomaticFallback();
      else options.onError();
    } finally {
      if (current()) loading.value = false;
    }
  }

  watch(() => options.article()?.id, reset, { flush: 'sync' });
  watch(
    () => [options.article()?.id, options.enabled(), options.automatic(), options.loading()],
    () => {
      if (
        options.enabled() &&
        options.automatic() &&
        !options.loading() &&
        attempted !== options.article()?.id &&
        !content.value
      )
        void fetchFullArticle(true);
    },
    { immediate: true, flush: 'post' }
  );
  function onReload(event: Event) {
    if ((event as CustomEvent<number>).detail === options.article()?.id) reset();
  }
  window.addEventListener('article-content-reloaded', onReload);
  onBeforeUnmount(() => {
    reset();
    window.removeEventListener('article-content-reloaded', onReload);
  });
  return { fullArticleContent: content, isFetchingFullArticle: loading, fetchFullArticle };
}
