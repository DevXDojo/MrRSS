<script setup lang="ts">
import { mobileControls } from '@/composables/ui/useReaderLayout';
import { useModalClose } from '@/composables/ui/useModalClose';
import { withShortcut } from '@/composables/ui/shortcutBindings';
import { ref, computed, watch, onMounted, onBeforeUnmount, nextTick } from 'vue';
import { useI18n } from 'vue-i18n';
import { useAppStore } from '@/stores/app';
import { PhCaretLeft, PhCaretRight } from '@phosphor-icons/vue';
import ArticleToolbar from './ArticleToolbar.vue';
import ArticleContent from './ArticleContent.vue';
import ImageViewer from '../common/ImageViewer.vue';
import FindInPage from '../common/FindInPage.vue';
import type { Article } from '@/types/models';
import { openInBrowser } from '@/utils/browser';
import { useSettings } from '@/composables/core/useSettings';
import { useArticleTranslationView } from '@/composables/article/useArticleTranslation';
import { queryArticleContentImages } from '@/utils/articleContentDom';

interface Props {
  article: Article;
  articleContent: string;
  isLoadingContent: boolean;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  close: [];
  related: [article: Article];
  previous: [];
  next: [];
  toggleRead: [];
  toggleFavorite: [];
  toggleReadLater: [];
  retryLoadContent: [];
  reloadContent: [];
}>();

const { t } = useI18n();
const store = useAppStore();
const { settings, fetchSettings } = useSettings();

// View state
const showContent = ref(true);
const { showTranslations, translationOnlyOverride, toggleTranslations, setTranslationOnly } =
  useArticleTranslationView(() => props.article.id);
const showFindInPage = ref(false);
const contentView = ref<InstanceType<typeof ArticleContent> | null>(null);

async function enterReadingMode() {
  const id = props.article.id;
  showContent.value = true;
  await nextTick();
  if (id === props.article.id) await contentView.value?.enterReadingMode();
}

// Image viewer state
const imageViewerSrc = ref<string | null>(null);
const imageViewerAlt = ref('');
const imageViewerImages = ref<string[]>([]);
const imageViewerInitialIndex = ref(0);

// Export to Obsidian
async function exportToObsidian() {
  if (!props.article) return;

  try {
    window.showToast(t('setting.plugins.obsidian.exporting'), 'info');

    const response = await fetch('/api/articles/export/obsidian', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        article_id: props.article.id,
      }),
    });

    if (!response.ok) {
      const error = await response.text();
      throw new Error(error);
    }

    const data = await response.json();

    // Show success message with file path
    const message = data.message || t('setting.plugins.obsidian.exported');
    const filePath = data.file_path ? ` (${data.file_path})` : '';
    window.showToast(message + filePath, 'success');
  } catch (error) {
    console.error('Failed to export to Obsidian:', error);
    const message =
      error instanceof Error ? error.message : t('setting.plugins.obsidian.exportFailed');
    window.showToast(message, 'error');
  }
}

// Export to Notion
async function exportToNotion() {
  if (!props.article) return;

  try {
    window.showToast(t('setting.plugins.notion.exporting'), 'info');

    const response = await fetch('/api/articles/export/notion', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        article_id: props.article.id,
      }),
    });

    if (!response.ok) {
      const error = await response.text();
      throw new Error(error);
    }

    const data = await response.json();

    // Show success message
    const message = data.message || t('setting.plugins.notion.exported');
    window.showToast(message, 'success');

    // Open the Notion page in external browser
    if (data.page_url) {
      openInBrowser(data.page_url);
    }
  } catch (error) {
    console.error('Failed to export to Notion:', error);
    const message =
      error instanceof Error ? error.message : t('setting.plugins.notion.exportFailed');
    window.showToast(message, 'error');
  }
}

// Export to Zotero
async function exportToZotero() {
  if (!props.article) return;

  try {
    window.showToast(t('setting.plugins.zotero.exporting'), 'info');

    const response = await fetch('/api/articles/export/zotero', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        article_id: props.article.id,
      }),
    });

    if (!response.ok) {
      const error = await response.text();
      throw new Error(error);
    }

    const data = await response.json();

    // Show success message
    const message = data.message || t('setting.plugins.zotero.exported');
    window.showToast(message, 'success');
  } catch (error) {
    console.error('Failed to export to Zotero:', error);
    const message =
      error instanceof Error ? error.message : t('setting.plugins.zotero.exportFailed');
    window.showToast(message, 'error');
  }
}

// Navigation
const navigationArticles = computed(() => store.navigableArticles);
const currentArticleIndex = computed(() => {
  if (!props.article) return -1;
  return navigationArticles.value.findIndex((a) => a.id === props.article.id);
});

const hasPreviousArticle = computed(() => currentArticleIndex.value > 0);
const hasNextArticle = computed(
  () =>
    currentArticleIndex.value >= 0 &&
    currentArticleIndex.value < navigationArticles.value.length - 1
);

// Load default view mode on mount
function onArticleFeedSelected() {
  emit('close');
}

onMounted(async () => {
  window.addEventListener('article-feed-selected', onArticleFeedSelected);
  try {
    await fetchSettings();
    // Apply default view mode
    showContent.value = settings.value.default_view_mode === 'rendered';
  } catch (e) {
    console.error('Error loading settings:', e);
  }

  // Add keyboard listener
  window.addEventListener('keydown', handleKeydown);
});

onBeforeUnmount(() => {
  window.removeEventListener('article-feed-selected', onArticleFeedSelected);
  window.removeEventListener('keydown', handleKeydown);
});

// Watch for article changes
watch(
  () => props.article?.id,
  () => {
    // Reset image viewer when article changes
    imageViewerSrc.value = null;
    imageViewerAlt.value = '';
    imageViewerImages.value = [];
    imageViewerInitialIndex.value = 0;

    // Apply default view mode for new article
    const feed = store.feeds.find((f) => f.id === props.article?.feed_id);
    if (feed?.article_view_mode === 'webpage') {
      showContent.value = false;
    } else if (feed?.article_view_mode === 'rendered') {
      showContent.value = true;
    } else {
      showContent.value = settings.value.default_view_mode === 'rendered';
    }
  }
);

useModalClose(() => {
  if (showFindInPage.value) showFindInPage.value = false;
  else emit('close');
});

function handleKeydown(e: KeyboardEvent) {
  if (e.defaultPrevented || e.isComposing || document.querySelector('[data-modal-open="true"]')) return;
  // Ctrl+F to find
  if (!mobileControls.value && (e.ctrlKey || e.metaKey) && e.key === 'f' && showContent.value) {
    e.preventDefault();
    showFindInPage.value = true;
    return;
  }

  if (mobileControls.value || e.target instanceof HTMLInputElement) return;
  // Arrow navigation
  if (e.key === 'ArrowLeft' && hasPreviousArticle.value) {
    emit('previous');
  } else if (e.key === 'ArrowRight' && hasNextArticle.value) {
    emit('next');
  }
}

function toggleContentView() {
  showContent.value = !showContent.value;
}

function openOriginal() {
  if (props.article?.url) {
    openInBrowser(props.article.url);
  }
}

function closeImageViewer() {
  imageViewerSrc.value = null;
  imageViewerAlt.value = '';
  imageViewerImages.value = [];
  imageViewerInitialIndex.value = 0;
}

// Attach image event listeners for the image viewer
function attachImageEventListeners() {
  setTimeout(() => {
    const contentEl = document.querySelector('.modal-prose-content');
    if (!contentEl) return;

    const images = queryArticleContentImages(contentEl);
    const allImages: string[] = [];

    images.forEach((img) => {
      const src = img.getAttribute('src');
      if (src) {
        allImages.push(src);
      }
    });

    images.forEach((img, index) => {
      img.style.cursor = 'pointer';
      img.addEventListener('click', () => {
        const src = img.getAttribute('src');
        if (src) {
          imageViewerSrc.value = src;
          imageViewerAlt.value = img.getAttribute('alt') || '';
          imageViewerImages.value = allImages;
          imageViewerInitialIndex.value = index;
        }
      });
    });
  }, 100);
}

function handleRetryLoadContent() {
  emit('retryLoadContent');
}

function handleReloadContent() {
  emit('reloadContent');
}

function handleOverlayClick(e: MouseEvent) {
  // Only close if clicking directly on the overlay, not its children
  if (e.target === e.currentTarget) {
    emit('close');
  }
}
</script>

<template>
  <Teleport to="body">
    <div class="overlay-scrim article-modal-overlay" @click="handleOverlayClick">
      <div class="overlay-surface overlay-dialog article-modal" role="dialog" aria-modal="true" :aria-label="article.title" @click.stop>
        <!-- Reuse ArticleToolbar with modal mode -->
        <ArticleToolbar
          @find="showFindInPage = true"
          :has-previous="hasPreviousArticle"
          :has-next="hasNextArticle"
          @previous="emit('previous')"
          @next="emit('next')"
          :article="article"
          :show-content="showContent"
          :show-translations="showTranslations"
          :translation-only="contentView?.translationOnlyMode"
          :can-translate-entire-article="contentView?.canTranslateEntireArticle"
          :is-translating-article="contentView?.isTranslatingArticle"
          :is-modal="true"
          :is-loading-content="isLoadingContent"
          :is-reading-mode-loading="contentView?.isFetchingFullArticle ?? false"
          @reading-mode="enterReadingMode"
          @close="emit('close')"
          @toggle-content-view="toggleContentView"
          @toggle-read="emit('toggleRead')"
          @toggle-favorite="emit('toggleFavorite')"
          @toggle-read-later="emit('toggleReadLater')"
          @open-original="openOriginal"
          @toggle-translations="toggleTranslations"
          @set-translation-only="setTranslationOnly"
          @translate-entire-article="showTranslations = true; contentView?.translateEntireArticle()"
          @reload-content="handleReloadContent"
          @export-to-obsidian="exportToObsidian"
          @export-to-notion="exportToNotion"
          @export-to-zotero="exportToZotero"
        />

        <!-- Find in Page -->
        <FindInPage
          v-if="showFindInPage && showContent"
          container-selector=".modal-prose-content"
          :article-id="article?.id"
          @close="showFindInPage = false"
        />

        <!-- Modal content -->
        <div class="modal-content">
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
            class="modal-prose-content"
            @retry-load-content="handleRetryLoadContent"
            @related="emit('related', $event)"
            @previous="hasPreviousArticle && emit('previous')"
            @next="hasNextArticle && emit('next')"
          />
        </div>

        <!-- Navigation buttons -->
        <div v-if="hasPreviousArticle || hasNextArticle" class="reader-navigation">
          <button
            v-if="hasPreviousArticle"
            class="reader-nav-button"
            :title="
              withShortcut(t('article.navigation.previousArticle'), [
                'previousArticle',
                'previousArticleArrow',
              ])
            "
            @click="emit('previous')"
          >
            <PhCaretLeft :size="16" />
            <span>{{ t('article.navigation.previousArticle') }}</span>
          </button>
          <div v-else class="w-24"></div>

          <button
            v-if="hasNextArticle"
            class="reader-nav-button"
            :title="
              withShortcut(t('article.navigation.nextArticle'), ['nextArticle', 'nextArticleArrow'])
            "
            @click="emit('next')"
          >
            <span>{{ t('article.navigation.nextArticle') }}</span>
            <PhCaretRight :size="16" />
          </button>
          <div v-else class="w-24"></div>
        </div>
      </div>


      <!-- Image Viewer -->
      <ImageViewer
        v-if="imageViewerSrc"
        :src="imageViewerSrc"
        :alt="imageViewerAlt"
        :images="imageViewerImages"
        :initial-index="imageViewerInitialIndex"
        @close="closeImageViewer"
      />
    </div>
  </Teleport>
</template>

<style scoped>
@reference "../../style.css";
.article-modal-overlay {
  @apply fixed inset-0 z-50 flex items-center justify-center p-2 sm:p-4;
}

.article-modal {
  @apply w-full max-w-4xl h-[90dvh] flex flex-col overflow-hidden;
}

@media (width < 768px) {
  .article-modal-overlay {
    padding: 0;
  }

  .article-modal {
    height: 100dvh;
    border: none;
    border-radius: 0;
  }
}

.modal-content {
  @apply flex-1 overflow-hidden flex flex-col;
}

/* Override ArticleContent styling inside modal */
:deep(.modal-prose-content) {
  @apply flex-1 overflow-auto;
}
@media (width < 768px) {
  .reader-navigation { display: none; }
}
</style>
