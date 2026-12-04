<script setup lang="ts">
import { computed } from 'vue';
import { PhSpinnerGap, PhTranslate, PhArrowsClockwise, PhRss } from '@phosphor-icons/vue';
import FeedIcon from '@/components/common/FeedIcon.vue';
import type { Article } from '@/types/models';
import { useArticleDateFormat } from '@/composables/article/useArticleDateFormat';
import { openInBrowser } from '@/utils/browser';
import { useI18n } from 'vue-i18n';
import { useAppStore } from '@/stores/app';

interface Props {
  article: Article;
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
  'force-translate': [];
  'translate-title': [];
}>();

const { t } = useI18n();
const store = useAppStore();
const feed = computed(() => store.feedMap.get(props.article.feed_id));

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

function openTitleInBrowser() {
  if (!props.article?.url) return;
  if (typeof window !== 'undefined' && window.getSelection()?.toString().trim()) return;
  void openInBrowser(props.article.url);
}
</script>

<template>
  <!-- Title Section - Bilingual when translation enabled -->
  <div class="mb-3 sm:mb-4">
    <!-- Original Title -->
    <h1
      v-if="!translationOnlyMode || !showBilingualTitle"
      class="text-xl sm:text-3xl font-bold leading-tight text-text-primary select-text"
      :class="article.url ? 'cursor-pointer hover:text-accent transition-colors' : ''"
      :title="article.url ? t('article.action.openInBrowser') : undefined"
      @click="openTitleInBrowser"
    >
      {{ article.title }}
    </h1>
    <button
      v-if="translationEnabled && translateTitleEnabled"
      type="button"
      class="mt-2 flex items-center gap-1 text-xs text-accent hover:underline disabled:opacity-50"
      :disabled="isTranslatingTitle"
      :title="t('article.translation.translateTitle')"
      @click="emit('translate-title')"
    >
      <PhTranslate :size="14" />{{ t('article.translation.translateTitle') }}
    </button>
    <!-- Translated Title (shown below if different from original) -->
    <component
      :is="translationOnlyMode ? 'h1' : 'h2'"
      v-if="showBilingualTitle"
      class="leading-tight select-text"
      :class="[
        translationOnlyMode
          ? 'text-xl sm:text-3xl font-bold text-text-primary'
          : 'text-base sm:text-xl font-medium mt-2 text-text-secondary',
        article.url ? 'cursor-pointer hover:text-accent transition-colors' : '',
      ]"
      :title="article.url ? t('article.action.openInBrowser') : undefined"
      @click="openTitleInBrowser"
    >
      {{ translatedTitle }}
    </component>
    <!-- Translation loading indicator for title -->
    <div v-if="isTranslatingTitle" class="flex items-center gap-1 mt-1 text-text-secondary">
      <PhSpinnerGap :size="12" class="animate-spin" />
      <span class="text-xs">{{ t('article.translation.translatingTitle') }}</span>
    </div>
  </div>

  <div
    class="text-xs sm:text-sm text-text-secondary mb-4 sm:mb-6 flex flex-col sm:flex-row flex-wrap items-start sm:items-center gap-1.5 sm:gap-3"
  >
    <div class="flex items-center gap-2">
      <button
        type="button"
        class="inline-flex items-center gap-1.5 font-medium text-text-primary hover:text-accent transition-colors cursor-pointer"
        :title="t('article.action.goToFeed')"
        @click="selectArticleFeed"
      >
        <FeedIcon v-if="feed" :feed="feed" class="size-4" />
        <PhRss v-else :size="16" class="shrink-0 text-text-tertiary" aria-hidden="true" />
        <span>{{ article.feed_title || feed?.title }}</span>
      </button>
      <template v-if="article.author && article.author !== article.feed_title">
        <span class="text-text-secondary font-normal text-[11px] sm:text-xs opacity-75">{{
          article.author
        }}</span>
      </template>
    </div>
    <div class="flex items-center gap-2 sm:gap-3 w-full sm:w-auto">
      <span class="text-text-secondary" :title="formatArticleDateTime(article.published_at)">{{
        formatDateWithI18n(article.published_at)
      }}</span>
      <span
        v-if="translationEnabled"
        class="flex items-center gap-1.5 sm:gap-2"
        :class="translationSkipped ? 'text-amber-600 dark:text-amber-400' : 'text-accent'"
      >
        <PhTranslate :size="14" />
        <span class="text-xs">{{ translationStatusText }}</span>
        <button
          v-if="translationSkipped"
          class="flex items-center justify-center w-5 h-5 rounded hover:bg-bg-tertiary active:scale-95 transition-all disabled:opacity-50 disabled:cursor-not-allowed"
          :disabled="isTranslatingContent"
          :title="t('common.text.forceTranslate')"
          @click="emit('force-translate')"
        >
          <PhSpinnerGap v-if="isTranslatingContent" :size="12" class="animate-spin" />
          <PhArrowsClockwise v-else :size="12" />
        </button>
      </span>
    </div>
  </div>
</template>
