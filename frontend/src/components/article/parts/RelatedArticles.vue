<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhCaretRight, PhRss, PhSpinnerGap, PhTranslate } from '@phosphor-icons/vue';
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
    class="mt-8 rounded-lg border border-border bg-bg-secondary px-2.5 pt-3 pb-1.5 @sm:px-3"
    :aria-labelledby="headingId"
  >
    <div class="mb-2.5 flex flex-wrap items-center justify-between gap-x-3 gap-y-2 px-2">
      <h2 :id="headingId" class="text-base font-semibold text-text-primary">
        {{ t('localSearch.related') }}
      </h2>
      <button
        v-if="
          titleTranslation?.visible &&
          titleTranslation.manual &&
          (untranslated.length || translating)
        "
        type="button"
        class="inline-flex min-h-8 items-center gap-1.5 rounded-md border border-border px-2.5 text-xs font-medium text-accent enabled:cursor-pointer enabled:hover:bg-bg-tertiary disabled:cursor-wait"
        :disabled="translating"
        @click="translateTitles(true)"
      >
        <PhSpinnerGap
          v-if="translating"
          :size="14"
          class="shrink-0 motion-safe:animate-spin"
          aria-hidden="true"
        />
        <PhTranslate v-else :size="14" class="shrink-0" aria-hidden="true" />
        {{ t('localSearch.translateTitles') }}
      </button>
    </div>
    <div
      v-if="loading"
      class="flex min-h-8 items-center gap-2 px-2 pb-2 text-sm text-text-secondary"
      role="status"
    >
      <PhSpinnerGap :size="16" class="shrink-0 motion-safe:animate-spin" aria-hidden="true" />
      {{ t('localSearch.loadingRelated') }}
    </div>
    <button
      v-else-if="failed"
      type="button"
      class="mb-2 ms-2 min-h-8 cursor-pointer rounded-md border border-border px-2.5 text-sm text-accent hover:bg-bg-tertiary"
      @click="retry?.()"
    >
      {{ t('localSearch.retryRelated') }}
    </button>
    <ul v-else class="related-list divide-y divide-border/75 border-t border-border/75">
      <li v-for="{ article, feed, translatedTitle } in rows" :key="article.id">
        <button
          type="button"
          class="related-item group relative grid min-h-12 w-full cursor-pointer items-center gap-x-4 gap-y-1.5 rounded-md py-2.5 ps-2 pe-8 text-start text-sm motion-safe:transition-colors hover:bg-bg-tertiary/60 focus-visible:bg-bg-tertiary/60"
          @click="emit('open', article)"
        >
          <span class="min-w-0 wrap-anywhere">
            <span
              v-if="!titleTranslation?.translationOnly || !translatedTitle"
              class="block font-medium leading-snug text-text-primary"
            >
              {{ article.title }}
            </span>
            <span
              v-if="translatedTitle"
              class="block leading-snug"
              :class="
                titleTranslation?.translationOnly
                  ? 'font-medium text-text-primary'
                  : 'mt-1 text-text-secondary'
              "
            >
              {{ translatedTitle }}
            </span>
          </span>
          <span
            v-if="feed || article.feed_title"
            class="flex min-w-0 items-center gap-1.5 text-xs text-text-secondary"
          >
            <FeedIcon v-if="feed" :feed="feed" lazy class="size-3.5 shrink-0" />
            <PhRss v-else :size="14" class="shrink-0 text-text-tertiary" aria-hidden="true" />
            <span class="min-w-0 wrap-anywhere">{{ article.feed_title || feed?.title }}</span>
          </span>
          <PhCaretRight
            :size="14"
            class="absolute end-2 top-1/2 -translate-y-1/2 text-text-secondary group-hover:text-accent group-focus-visible:text-accent"
            aria-hidden="true"
          />
        </button>
      </li>
    </ul>
  </section>
</template>

<style scoped>
@container (min-width: 36rem) {
  .related-item {
    grid-template-columns: minmax(0, 1fr) minmax(0, 8rem);
  }
}
</style>
