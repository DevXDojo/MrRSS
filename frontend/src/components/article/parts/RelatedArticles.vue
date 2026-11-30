<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhArrowUpRight, PhRss, PhSpinnerGap, PhTranslate } from '@phosphor-icons/vue';
import FeedIcon from '@/components/common/FeedIcon.vue';
import { useAppStore } from '@/stores/app';
import type { Article } from '@/types/models';
import { notifyTranslationError, requestTranslation } from '@/utils/translationRequest';

const props = defineProps<{
  articleId: number;
  titleTranslation?: {
    visible: boolean;
    translationOnly: boolean;
    manual: boolean;
    targetLanguage: string;
    provider: string;
  };
}>();
const emit = defineEmits<{ open: [article: Article] }>();
const { t } = useI18n();
const store = useAppStore();
const headingId = useId();
const anchor = ref<HTMLElement | null>(null);
const articles = ref<Article[]>([]);
const loading = ref(false);
const failed = ref(false);
let retry: (() => void) | undefined;
let loadedArticleId: number | undefined;

const titles = ref(new Map<number, string>());
const translating = ref(false);
const untranslated = computed(() =>
  articles.value.filter((article) => article.title.trim() && !titles.value.has(article.id))
);
const rows = computed(() =>
  articles.value.map((article) => ({
    article,
    feed: store.feedMap.get(article.feed_id),
    translatedTitle:
      props.titleTranslation?.visible && titles.value.get(article.id) !== article.title
        ? titles.value.get(article.id)
        : undefined,
  }))
);

let translationRequest = 0;
const translationKey = computed(() =>
  JSON.stringify([
    props.articleId,
    props.titleTranslation?.targetLanguage,
    props.titleTranslation?.provider,
  ])
);

async function translateTitles(interactive: boolean) {
  const settings = props.titleTranslation;
  const key = translationKey.value;
  const batch = articles.value;
  const articleId = props.articleId;
  if (
    !settings?.visible ||
    loadedArticleId !== articleId ||
    translating.value ||
    !untranslated.value.length
  )
    return;

  const request = ++translationRequest;
  translating.value = true;
  const isCurrent = () =>
    request === translationRequest &&
    translationKey.value === key &&
    articles.value === batch &&
    props.titleTranslation?.visible === true;
  const results = await Promise.all(
    untranslated.value.map(async ({ id, title }) => {
      try {
        const response = await requestTranslation(
          '/api/articles/translate-text',
          { text: title, target_language: settings.targetLanguage },
          isCurrent,
          interactive ? 'interactive' : 'background'
        );
        if (!isCurrent() || response.status === 204) return true;
        if (!response.ok) return false;
        const { translated_text: translatedTitle }: { translated_text?: string } =
          await response.json();
        if (!isCurrent()) return true;
        if (typeof translatedTitle !== 'string' || !translatedTitle.trim()) return false;
        titles.value.set(id, translatedTitle);
        return true;
      } catch {
        return false;
      }
    })
  );
  if (!isCurrent()) return;
  translating.value = false;
  if (interactive && results.includes(false)) {
    notifyTranslationError(t('common.errors.translatingTitle'));
  }
}

watch(
  [
    articles,
    translationKey,
    () => props.titleTranslation?.visible,
    () => props.titleTranslation?.manual,
  ],
  ([items, key], [previousItems, previousKey], onCleanup) => {
    if (items !== previousItems || key !== previousKey) titles.value.clear();
    onCleanup(() => {
      translationRequest++;
      translating.value = false;
    });
    if (!props.titleTranslation?.manual) void translateTitles(false);
  },
  { flush: 'post' }
);

watch(
  [() => props.articleId, anchor],
  ([id, target], _, onCleanup) => {
    loadedArticleId = undefined;
    articles.value = [];
    loading.value = false;
    failed.value = false;
    if (!target) return;

    const request = new AbortController();
    const load = async () => {
      loading.value = true;
      failed.value = false;
      try {
        const response = await fetch(
          '/api/articles/related?' + new URLSearchParams({ id: String(id) }),
          {
            signal: request.signal,
          }
        );
        if (!response.ok) throw new Error('Could not load related articles');
        const results: Article[] = await response.json();
        if (!Array.isArray(results)) throw new Error('Invalid related articles');
        if (!request.signal.aborted) {
          loadedArticleId = id;
          articles.value = results;
        }
      } catch {
        if (!request.signal.aborted) failed.value = true;
      } finally {
        if (!request.signal.aborted) loading.value = false;
      }
    };
    retry = () => void load();
    const observer =
      typeof IntersectionObserver === 'function'
        ? new IntersectionObserver(
            (entries) => {
              if (request.signal.aborted || !entries.some((entry) => entry.isIntersecting)) return;
              observer?.disconnect();
              void load();
            },
            { rootMargin: '200px' }
          )
        : undefined;
    if (observer) observer.observe(target);
    else void load();

    onCleanup(() => {
      request.abort();
      observer?.disconnect();
      retry = undefined;
    });
  },
  { flush: 'post' }
);
</script>

<template>
  <div ref="anchor" class="h-px" aria-hidden="true"></div>
  <section
    v-if="loading || failed || articles.length"
    class="mt-6 border-t border-border pt-4"
    :aria-labelledby="headingId"
  >
    <div class="mb-2 flex flex-wrap items-center justify-between gap-2">
      <h2 :id="headingId" class="text-sm font-semibold text-text-primary">
        {{ t('localSearch.related') }}
      </h2>
      <button
        v-if="
          titleTranslation?.visible &&
          titleTranslation.manual &&
          (untranslated.length || translating)
        "
        type="button"
        class="inline-flex items-center gap-1 text-xs text-accent hover:underline disabled:opacity-50"
        :disabled="translating"
        @click="translateTitles(true)"
      >
        <PhSpinnerGap v-if="translating" :size="14" class="animate-spin" />
        <PhTranslate v-else :size="14" />
        {{ t('localSearch.translateTitles') }}
      </button>
    </div>
    <div
      v-if="loading"
      class="inline-flex items-center gap-2 text-sm text-text-secondary"
      role="status"
    >
      <PhSpinnerGap :size="16" class="animate-spin" />
      {{ t('localSearch.loadingRelated') }}
    </div>
    <button
      v-else-if="failed"
      type="button"
      class="text-sm text-accent hover:underline"
      @click="retry?.()"
    >
      {{ t('localSearch.retryRelated') }}
    </button>
    <ul v-else class="space-y-1">
      <li v-for="{ article, feed, translatedTitle } in rows" :key="article.id">
        <button
          type="button"
          class="flex w-full items-center justify-between gap-3 rounded-md px-2 py-2 text-left text-sm hover:bg-bg-secondary"
          @click="emit('open', article)"
        >
          <span class="min-w-0 break-words">
            <span
              v-if="!titleTranslation?.translationOnly || !translatedTitle"
              class="block text-text-primary"
            >
              {{ article.title }}
            </span>
            <span
              v-if="translatedTitle"
              class="block"
              :class="
                titleTranslation?.translationOnly ? 'text-text-primary' : 'text-text-secondary'
              "
            >
              {{ translatedTitle }}
            </span>
            <span
              v-if="feed || article.feed_title"
              class="flex items-center gap-1 text-xs text-text-secondary"
            >
              <FeedIcon v-if="feed" :feed="feed" lazy class="size-3" />
              <PhRss v-else :size="12" class="shrink-0 text-text-tertiary" aria-hidden="true" />
              <span>{{ article.feed_title || feed?.title }}</span>
            </span>
          </span>
          <PhArrowUpRight :size="14" class="shrink-0 text-text-secondary" />
        </button>
      </li>
    </ul>
  </section>
</template>
