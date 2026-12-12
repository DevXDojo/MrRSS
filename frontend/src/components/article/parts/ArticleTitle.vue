<script setup lang="ts">
import { computed } from 'vue';
import { PhSpinnerGap, PhTranslate, PhArrowsClockwise, PhRss, PhSpeakerHigh } from '@phosphor-icons/vue';
import FeedIcon from '@/components/common/FeedIcon.vue';
import type { Article } from '@/types/models';
import { useArticleDateFormat } from '@/composables/article/useArticleDateFormat';
import { useI18n } from 'vue-i18n';
import { useAppStore } from '@/stores/app';

interface Props {
  article: Article;
  canReadAloud?: boolean;
  translatedTitle: string;
  isTranslatingTitle: boolean;
  translationEnabled: boolean;
  translateTitleEnabled?: boolean;
  translationOnlyMode?: boolean;
  manualTranslation?: boolean;
  translationSkipped?: boolean;
  isTranslatingContent?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  manualTranslation: false,
  translateTitleEnabled: true,
  translationOnlyMode: false,
  translationSkipped: false,
  isTranslatingContent: false,
});

const emit = defineEmits<{
  'read-aloud': [];
  'force-translate': [];
  'translate-title': [];
}>();

const { t } = useI18n();
const store = useAppStore();
const feed = computed(() => store.feedMap.get(props.article.feed_id));
const feedTitle = computed(() => props.article.feed_title || feed.value?.title);

const { formatArticleDate: formatDateWithI18n, formatArticleDateTime } = useArticleDateFormat();

// Computed: check if we should show bilingual title
const showBilingualTitle = computed(() => {
  return (
    props.translationEnabled &&
    props.translatedTitle &&
    props.translatedTitle !== props.article?.title
  );
});

// Computed: translation status text
const translationStatusText = computed(() => {
  if (props.translationSkipped) {
    return t('setting.content.translationSkippedAlreadyTarget');
  }
  return props.manualTranslation
    ? t('article.translation.manualMode')
    : t('common.toast.autoTranslateEnabled');
});

function selectArticleFeed() {
  store.selectFeedInArticleList(props.article.feed_id, props.article.id);
}
</script>

<template>
  <header class="mb-4 sm:mb-5" @keydown.enter.stop @keydown.space.stop>
    <div
      class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1.5 border-b border-border pb-2.5 text-xs text-text-secondary"
    >
      <div class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
        <button
          type="button"
          class="inline-flex min-h-6 min-w-0 items-center gap-2 rounded-sm text-left text-sm font-semibold text-text-primary transition-colors hover:text-accent"
          :title="t('article.action.goToFeed')"
          :aria-label="feedTitle ? undefined : t('article.action.goToFeed')"
          @click="selectArticleFeed"
        >
          <FeedIcon v-if="feed" :feed="feed" class="size-4 shrink-0" />
          <PhRss v-else :size="16" class="shrink-0 text-text-tertiary" aria-hidden="true" />
          <span class="min-w-0 break-words">{{ feedTitle }}</span>
        </button>
        <span v-if="article.author && article.author !== feedTitle" class="min-w-0 break-words">
          <span class="me-1.5 text-text-tertiary" aria-hidden="true">·</span>
          {{ article.author }}
        </span>
      </div>
      <div class="flex flex-wrap items-center gap-3">
        <time
          class="tabular-nums"
          :datetime="article.published_at"
          :title="formatArticleDateTime(article.published_at)"
        >
          {{ formatDateWithI18n(article.published_at) }}
        </time>
        <button
          v-if="canReadAloud"
          type="button"
          class="inline-flex min-h-6 items-center gap-1 rounded-sm text-accent hover:underline"
          @click="emit('read-aloud')"
        >
          <PhSpeakerHigh :size="15" aria-hidden="true" />
          {{ t('article.speech.body') }}
        </button>
      </div>
    </div>

    <h1
      class="article-headline mt-3.5 font-bold tracking-tight text-balance break-words text-text-primary select-text @lg:mt-4"
    >
      {{ translationOnlyMode && showBilingualTitle ? translatedTitle : article.title }}
    </h1>
    <p
      v-if="showBilingualTitle && !translationOnlyMode"
      class="mt-2.5 border-s-2 border-border ps-2.5 text-base leading-snug break-words text-text-secondary select-text @lg:text-xl"
    >
      {{ translatedTitle }}
    </p>

    <div
      v-if="translationEnabled"
      class="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-text-secondary"
    >
      <span
        class="inline-flex items-center gap-1"
        :class="{ 'text-amber-600 dark:text-amber-400': translationSkipped }"
      >
        {{ translationStatusText }}
        <button
          v-if="translationSkipped"
          type="button"
          class="grid size-5 shrink-0 place-items-center rounded transition-colors hover:bg-bg-tertiary disabled:opacity-50"
          :disabled="isTranslatingContent"
          :title="t('common.text.forceTranslate')"
          :aria-label="t('common.text.forceTranslate')"
          @click="emit('force-translate')"
        >
          <PhSpinnerGap v-if="isTranslatingContent" :size="12" class="animate-spin" />
          <PhArrowsClockwise v-else :size="12" />
        </button>
      </span>
      <button
        v-if="translateTitleEnabled"
        type="button"
        class="inline-flex min-h-6 items-center gap-1 text-accent hover:underline disabled:opacity-50"
        :disabled="isTranslatingTitle"
        :aria-busy="isTranslatingTitle"
        @click="emit('translate-title')"
      >
        <PhSpinnerGap v-if="isTranslatingTitle" :size="14" class="animate-spin" />
        <PhTranslate v-else :size="14" />
        {{
          t(isTranslatingTitle ? 'article.translation.translatingTitle' : 'article.translation.translateTitle')
        }}
      </button>
    </div>
  </header>
</template>

<style scoped>
.article-headline {
  font-size: clamp(1.5rem, 1rem + 3cqi, 2.25rem);
  line-height: 1.16;
}
</style>
