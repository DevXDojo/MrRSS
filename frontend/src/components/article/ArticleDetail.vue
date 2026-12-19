<script setup lang="ts">
import { mobileControls } from '@/composables/ui/useReaderLayout';
import { withShortcut } from '@/composables/ui/shortcutBindings';
import { PhCaretLeft, PhCaretRight } from '@phosphor-icons/vue';
import { useArticleDetail } from '@/composables/article/useArticleDetail';
import { useArticleTranslationView } from '@/composables/article/useArticleTranslation';
import ArticleToolbar from './ArticleToolbar.vue';
import ArticleContent from './ArticleContent.vue';
import ImageViewer from '../common/ImageViewer.vue';
import FindInPage from '../common/FindInPage.vue';

import { ref, watch, onMounted, onBeforeUnmount, nextTick } from 'vue';

const {
  article,
  showContent,
  articleContent,
  isLoadingContent,
  imageViewerSrc,
  imageViewerAlt,
  imageViewerImages,
  imageViewerInitialIndex,
  hasPreviousArticle,
  hasNextArticle,
  close,
  openRelatedArticle,
  toggleRead,
  toggleFavorite,
  toggleReadLater,
  openOriginal,
  toggleContentView,
  reloadArticleContent,
  closeImageViewer,
  attachImageEventListeners,
  exportToObsidian,
  exportToNotion,
  exportToZotero,
  handleRetryLoadContent,
  goToPreviousArticle,
  goToNextArticle,
  t,
} = useArticleDetail();

defineExpose({ article, close });

const { showTranslations, translationOnlyOverride, toggleTranslations, setTranslationOnly } =
  useArticleTranslationView(() => article.value?.id);
const showFindInPage = ref(false);
watch(article, (value) => { if (!value) showFindInPage.value = false; });
const contentView = ref<InstanceType<typeof ArticleContent> | null>(null);

async function enterReadingMode() {
  const id = article.value?.id;
  showContent.value = true;
  await nextTick();
  if (id === article.value?.id) await contentView.value?.enterReadingMode();
}

function openFindInPage() {
  showFindInPage.value = true;
}

function closeFindInPage() {
  showFindInPage.value = false;
}

function handleKeydown(e: KeyboardEvent) {
  if (e.defaultPrevented || e.isComposing || document.querySelector('[data-modal-open="true"]')) return;
  // Open find in page with Ctrl+F or Cmd+F
  if (!mobileControls.value && (e.ctrlKey || e.metaKey) && e.key === 'f') {
    // Only if we're showing an article in content mode (not webpage view)
    if (article.value && showContent.value) {
      e.preventDefault();
      openFindInPage();
    }
  }

  // Note: FindInPage component handles its own ESC key to close
  // We don't handle ESC here to avoid conflicts - FindInPage will stopPropagation
  // when it needs to handle the key (when search is focused or has content)

  // Note: Arrow key navigation is now handled by the global keyboard shortcuts system
  // See useKeyboardShortcuts.ts which properly checks for editable elements
}

onMounted(() => {
  window.addEventListener('keydown', handleKeydown);
});

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeydown);
});
</script>

<template>
  <main
    :inert="!article"
    :class="[
      'flex-1 min-w-0 bg-bg-primary flex flex-col h-full fixed inset-0 md:inset-auto w-full md:static md:w-auto z-30 transition-transform duration-300 motion-reduce:transition-none',
      article ? 'translate-x-0' : 'translate-x-full md:translate-x-0',
    ]"
  >
    <div
      v-if="!article"
      class="hidden md:flex flex-col items-center justify-center h-full text-text-secondary text-center px-4"
    >
      <svg class="reader-illustration" viewBox="0 0 144 96" fill="none" aria-hidden="true">
        <g stroke="currentColor" stroke-linecap="round" stroke-linejoin="round">
          <path
            d="M14 39q32-1 58 19 26-20 58-19l-7 40q-28-2-51 9-23-11-51-9Z"
            fill="currentColor"
            fill-opacity=".1"
            stroke-width="2"
          />
          <path
            d="M22 30q30 2 50 28 20-26 50-28l-6 41q-27 1-44 17-17-16-44-17Z"
            fill="var(--bg-primary)"
            stroke-width="2.5"
          />
          <path d="M72 58v29" stroke-width="2" />
          <path d="M36 49q10 2 22 11m28 0q12-9 22-11" stroke-width="2" opacity=".5" />
        </g>
        <g stroke="var(--ui-ink)" stroke-linecap="round" stroke-width="4">
          <path d="M59 8a29 29 0 0 1 29 29" opacity=".55" />
          <path d="M59 19a18 18 0 0 1 18 18" />
          <circle cx="61" cy="35" r="1.5" />
        </g>
      </svg>
      <p class="text-sm font-medium tracking-wide text-[var(--ui-muted)] sm:text-base">
        {{ t('article.content.selectArticle') }}
      </p>
    </div>

    <div v-else class="flex flex-col h-full bg-bg-primary">
      <ArticleToolbar
        :has-previous="hasPreviousArticle"
        :has-next="hasNextArticle"
        @find="openFindInPage"
        @previous="goToPreviousArticle"
        @next="goToNextArticle"
        :article="article"
        :show-content="showContent"
        :show-translations="showTranslations"
        :translation-only="contentView?.translationOnlyMode"
        :can-translate-entire-article="contentView?.canTranslateEntireArticle"
        :is-translating-article="contentView?.isTranslatingArticle"
        :is-loading-content="isLoadingContent"
        :is-reading-mode-loading="contentView?.isFetchingFullArticle ?? false"
        @reading-mode="enterReadingMode"
        @close="close"
        @toggle-content-view="toggleContentView"
        @toggle-read="toggleRead"
        @toggle-favorite="toggleFavorite"
        @toggle-read-later="toggleReadLater"
        @open-original="openOriginal"
        @toggle-translations="toggleTranslations"
        @set-translation-only="setTranslationOnly"
        @translate-entire-article="showTranslations = true; contentView?.translateEntireArticle()"
        @reload-content="reloadArticleContent"
        @export-to-obsidian="exportToObsidian"
        @export-to-notion="exportToNotion"
        @export-to-zotero="exportToZotero"
      />

      <!-- Find in Page (only shown in content mode) -->
      <FindInPage
        v-if="showFindInPage && showContent"
        container-selector=".prose-content"
        :article-id="article?.id"
        @close="closeFindInPage"
      />

      <!-- Original webpage view -->
      <div v-if="!showContent" class="flex-1 bg-bg-primary w-full">
        <iframe
          :key="article.id"
          :src="`/api/webpage/proxy?url=${encodeURIComponent(article.url)}`"
          class="w-full h-full border-none"
          sandbox="allow-popups allow-popups-to-escape-sandbox"
          referrerpolicy="no-referrer"
        ></iframe>
      </div>

      <!-- RSS content view -->
      <ArticleContent
        v-else
        ref="contentView"
        :article="article"
        :article-content="articleContent"
        :is-loading-content="isLoadingContent"
        :attach-image-event-listeners="attachImageEventListeners"
        :show-translations="showTranslations"
        :translation-only-override="translationOnlyOverride"
        :show-content="showContent"
        @retry-load-content="handleRetryLoadContent"
        @related="openRelatedArticle"
        @previous="goToPreviousArticle"
        @next="goToNextArticle"
      />

      <!-- Navigation buttons -->
      <div v-if="hasPreviousArticle || hasNextArticle" class="reader-navigation">
        <button
          v-if="hasPreviousArticle"
          :title="
            withShortcut(t('article.navigation.previousArticle') || 'Previous article', [
              'previousArticle',
              'previousArticleArrow',
            ])
          "
          class="reader-nav-button"
          @click="goToPreviousArticle"
        >
          <PhCaretLeft :size="16" />
          <span class="text-xs">{{ t('article.navigation.previousArticle') || 'Previous' }}</span>
        </button>

        <div v-else class="w-16"></div>

        <button
          v-if="hasNextArticle"
          :title="
            withShortcut(t('article.navigation.nextArticle') || 'Next article', [
              'nextArticle',
              'nextArticleArrow',
            ])
          "
          class="reader-nav-button"
          @click="goToNextArticle"
        >
          <span class="text-xs">{{ t('article.navigation.nextArticle') || 'Next' }}</span>
          <PhCaretRight :size="16" />
        </button>

        <div v-else class="w-16"></div>
      </div>
    </div>


    <!-- Image Viewer Modal -->
    <ImageViewer
      v-if="imageViewerSrc"
      :src="imageViewerSrc"
      :alt="imageViewerAlt"
      :images="imageViewerImages"
      :initial-index="imageViewerInitialIndex"
      @close="closeImageViewer"
    />
  </main>
</template>

<style scoped>
.reader-illustration {
  width: min(8.5rem, 55%);
  max-height: 42%;
  color: color-mix(in srgb, var(--ui-ink) 56%, var(--bg-primary));
  opacity: 0.82;
  margin-bottom: 0.875rem;
}
@media (width < 768px) {
  .reader-navigation { display: none; }
}
</style>
