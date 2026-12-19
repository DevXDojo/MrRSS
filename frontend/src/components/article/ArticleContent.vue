<script setup lang="ts">
import { mobileControls } from '@/composables/ui/useReaderLayout';
import { ref, watch, onMounted, onBeforeUnmount, computed, nextTick } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhSpinnerGap, PhArrowUp, PhArticle, PhArrowRight } from '@phosphor-icons/vue';
import type { Article } from '@/types/models';
import ArticleTitle from './parts/ArticleTitle.vue';
import ArticleSummary from './parts/ArticleSummary.vue';
import ArticleSpeech from './parts/ArticleSpeech.vue';
import ArticleBody from './parts/ArticleBody.vue';
import RelatedArticles from './parts/RelatedArticles.vue';
import FloatingToc from './parts/FloatingToc.vue';
import AudioPlayer from './parts/AudioPlayer.vue';
import VideoPlayer from './parts/VideoPlayer.vue';
import TranslationQueueStatus from './parts/TranslationQueueStatus.vue';
import ArticleChatButton from './ArticleChatButton.vue';
import ArticleChatPanel from './ArticleChatPanel.vue';
import { useArticleSummary } from '@/composables/article/useArticleSummary';
import { useArticleTranslation } from '@/composables/article/useArticleTranslation';
import { requestTranslation, notifyTranslationError } from '@/utils/translationRequest';
import { useArticleRendering } from '@/composables/article/useArticleRendering';
import {
  extractTextWithPlaceholders,
  restorePreservedElements,
  hasOnlyPreservedContent,
} from '@/composables/article/useContentTranslation';
import { useSettings } from '@/composables/core/useSettings';
import { useAppStore } from '@/stores/app';
import { openInBrowser } from '@/utils/browser';
import { withLazyImages } from '@/utils/lazyImages';
import { getProxiedMediaUrl } from '@/utils/mediaProxy';
import { wrapOrphanedTextNodes } from '@/utils/translationParagraphs';
import { useArticleSelectionMenu } from '@/composables/article/useArticleSelectionMenu';
import { useFullArticle } from '@/composables/article/useFullArticle';
import { useArticleSwipe } from '@/composables/article/useArticleSwipe';
import './ArticleContent.css';

interface SummaryResult {
  summary: string;
  html?: string;
  sentence_count: number;
  is_too_short: boolean;
  limit_reached?: boolean;
  used_fallback?: boolean;
  source?: string;
  thinking?: string;
  error?: string;
}

interface TranslationResult {
  text: string;
  html: string;
  failed: boolean;
  alreadyTarget?: boolean;
}

interface ArticleTranslationBatch {
  entries: { element: HTMLElement; text: string }[];
  heading: string;
  previous: string;
  results?: Map<HTMLElement, TranslationResult> | null;
}

interface ContentTranslationOptions {
  force?: boolean;
  interactive?: boolean;
  paragraph?: HTMLElement;
}

interface Props {
  article: Article;
  articleContent: string;
  isLoadingContent: boolean;
  attachImageEventListeners?: () => void;
  showTranslations?: boolean;
  translationOnlyOverride?: boolean;
  showContent?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  showTranslations: true,
  translationOnlyOverride: undefined,
  attachImageEventListeners: undefined,
  showContent: true,
});

const emit = defineEmits<{
  related: [article: Article];
  retryLoadContent: [];
  previous: [];
  next: [];
}>();

const { t } = useI18n();

// Handle retry load content
function handleRetryLoad() {
  emit('retryLoadContent');
}

// Chat state
const { settings: appSettings, fetchSettings } = useSettings();
const store = useAppStore();
const isChatPanelOpen = ref(false);
const swipe = useArticleSwipe({
  articleId: () => props.article.id,
  enabled: () => props.showContent && !props.isLoadingContent && !isChatPanelOpen.value,
  previous: () => emit('previous'),
  next: () => emit('next'),
});
const articleScrollContainer = ref<HTMLElement | null>(null);
const articleBody = ref<InstanceType<typeof ArticleBody> | null>(null);
const speech = ref<InstanceType<typeof ArticleSpeech> | null>(null);
const readingProgress = ref(0);
const showBackToTop = ref(false);
const { onContextMenu: onTextContextMenu } = useArticleSelectionMenu(articleScrollContainer);
const ARTICLE_SCROLL_POSITIONS_KEY = 'mrrssArticleScrollPositions';
let scrollSaveTimer: ReturnType<typeof setTimeout> | null = null;
let pendingScrollRestoreArticleId: number | null = null;
let pendingScrollRestoreAttempts = 0;

// Full-text fetching state
const autoShowAllContent = ref(false);

// Computed property to determine if auto-expand should be enabled for this feed
const shouldAutoExpandContent = computed(() => {
  // First check if feed has auto_expand_content setting
  const feed = store.feeds.find((f) => f.id === props.article.feed_id);

  // Special case: For XPath feeds without content xpath, always auto-expand regardless of settings
  const isXPathFeedWithoutContent =
    feed &&
    (feed.type === 'HTML+XPath' || feed.type === 'XML+XPath') &&
    !feed.xpath_item_content &&
    feed.xpath_item_uri;

  // For XPath feeds without content xpath, always return true
  if (isXPathFeedWithoutContent) {
    return true;
  }

  if (feed?.auto_expand_content) {
    if (feed.auto_expand_content === 'enabled') return true;
    if (feed.auto_expand_content === 'disabled') return false;
    // If 'global', fall through to global setting
  }

  // Fall back to global setting
  return autoShowAllContent.value;
});

// Fetch settings on mount to get actual values
onMounted(async () => {
  try {
    const data = await fetchSettings();
    autoShowAllContent.value = data.auto_show_all_content === true;
  } catch (e) {
    console.error('Error fetching settings for chat:', e);
  }

  // Listen for auto show all content setting changes
  window.addEventListener(
    'auto-show-all-content-changed',
    onAutoShowAllContentChanged as EventListener
  );

  // Listen for summary settings changes
  window.addEventListener('summary-settings-changed', onSummarySettingsChanged as EventListener);

  // Listen for translation settings changes so RSS summaries follow the new target language.
  window.addEventListener(
    'translation-settings-changed',
    onTranslationSettingsChanged as EventListener
  );
});

// Computed to check if chat should be shown
const showChatButton = computed(() => {
  return (
    appSettings.value.ai_chat_enabled && !props.isLoadingContent && props.articleContent
    // Removed: props.showContent requirement - chat should work in both modes
  );
});

const showFloatingToc = computed(() => appSettings.value.show_floating_toc);
const showRelatedArticles = computed(
  () => appSettings.value.related_articles_enabled && !props.isLoadingContent
);

// Computed to check if full-text fetching should be shown
const showFullTextButton = computed(() => {
  return (
    appSettings.value.full_text_fetch_enabled &&
    !props.isLoadingContent &&
    props.article?.url &&
    props.showContent &&
    !fullArticleContent.value // Don't show if we already have full content
  );
});

const fullTextHost = computed(() => {
  if (!props.article.url) return '';
  try {
    const url = new URL(props.article.url);
    return url.protocol === 'https:' || url.protocol === 'http:' ? url.hostname : '';
  } catch {
    return '';
  }
});

const audioCoverUrl = computed(() => {
  const { audio_url, image_url, url } = props.article;
  if (!audio_url || !image_url) return '';
  try {
    const source = url ? new URL(url) : undefined;
    const cover = new URL(image_url, source);
    if (!['http:', 'https:'].includes(cover.protocol) || cover.username || cover.password) return '';
    return appSettings.value.media_cache_enabled
      ? getProxiedMediaUrl(cover.href, source && !source.username && !source.password ? source.href : undefined)
      : cover.href;
  } catch {
    return '';
  }
});

// Computed for the content to display (full article if available, otherwise RSS content)
// Images get native lazy-loading hints so offscreen article images are not
// fetched and decoded until they approach the viewport.
const displayContent = computed(() => {
  return withLazyImages(fullArticleContent.value || props.articleContent, props.article.video_url);
});

// Use composables for summary and translation
const {
  summarySettings,
  loadSummarySettings,
  generateSummary: generateSummaryComposable,
  isSummaryLoading,
  cancelSummaryGeneration,
} = useArticleSummary();

const { translationSettings, loadTranslationSettings } = useArticleTranslation();

// Use composable for enhanced rendering (math formulas, etc.)
const { enhanceRendering, renderMathFormulas, highlightCodeBlocks } = useArticleRendering();

// Computed properties for easier access
const summaryEnabled = computed(() => summarySettings.value.enabled);
const summaryProvider = computed(() => summarySettings.value.provider);
const summaryTriggerMode = computed(() => summarySettings.value.triggerMode);
const pickingParagraph = ref(false);
watch([() => props.article.id, mobileControls], () => { pickingParagraph.value = false; });
const manualTranslation = computed(() => translationSettings.value.triggerMode === 'manual');
let titleTranslationRequestId = 0;
const translationEnabled = computed(() => translationSettings.value.enabled);
const titleTranslationEnabled = computed(
  () => translationEnabled.value && !appSettings.value.translation_skip_title
);
const translationOnlyMode = computed(
  () =>
    translationEnabled.value &&
    props.showTranslations &&
    (props.translationOnlyOverride ?? appSettings.value.translation_only_mode)
);
const targetLanguage = computed(() => translationSettings.value.targetLang);
const relatedTitleTranslation = computed(() =>
  titleTranslationEnabled.value
    ? {
        visible: props.showTranslations,
        translationOnly: translationOnlyMode.value,
        manual: manualTranslation.value,
        targetLanguage: targetLanguage.value,
        provider: translationSettings.value.provider,
      }
    : undefined
);

// Current article summary
const summaryResult = ref<SummaryResult | null>(null);
const isLoadingSummary = computed(() =>
  props.article ? isSummaryLoading(props.article.id) : false
);

// Additional state for translation
const translatedTitle = ref('');
const isTranslatingTitle = ref(false);
const translatedSummary = ref<{ text: string; html: string } | null>(null);
const isTranslatingSummary = ref(false);
const isTranslatingContent = ref(false);
const lastTranslatedArticleId = ref<number | null>(null);
const lastTranslatedContentHash = ref<string>(''); // Track translated content by hash
const translationSkipped = ref(false);
let summaryTranslationRequestId = 0;
let contentTranslationRequestId = 0;

function loadArticleScrollPositions(): Record<string, number> {
  try {
    const raw = localStorage.getItem(ARTICLE_SCROLL_POSITIONS_KEY);
    if (!raw) return {};
    const parsed = JSON.parse(raw);
    return parsed && typeof parsed === 'object' ? parsed : {};
  } catch {
    return {};
  }
}

function saveArticleScrollPosition(articleId: number | null | undefined = props.article?.id) {
  const container = articleScrollContainer.value;
  if (!appSettings.value.remember_article_position || !container || !articleId) return;

  const positions = loadArticleScrollPositions();
  positions[String(articleId)] = Math.round(container.scrollTop);

  const entries = Object.entries(positions);
  if (entries.length > 200) {
    const trimmed = Object.fromEntries(entries.slice(entries.length - 200));
    localStorage.setItem(ARTICLE_SCROLL_POSITIONS_KEY, JSON.stringify(trimmed));
    return;
  }

  localStorage.setItem(ARTICLE_SCROLL_POSITIONS_KEY, JSON.stringify(positions));
}

function scheduleSaveArticleScrollPosition() {
  if (!appSettings.value.remember_article_position) return;

  if (pendingScrollRestoreArticleId === props.article?.id) {
    return;
  }

  if (scrollSaveTimer) {
    clearTimeout(scrollSaveTimer);
  }
  scrollSaveTimer = setTimeout(() => {
    saveArticleScrollPosition();
    scrollSaveTimer = null;
  }, 200);
}

function updateReadingProgress() {
  const container = articleScrollContainer.value;
  if (!container) {
    readingProgress.value = 0;
    return;
  }

  const scrollableHeight = container.scrollHeight - container.clientHeight;
  showBackToTop.value = container.scrollTop > 480;
  readingProgress.value =
    scrollableHeight > 0
      ? Math.min(100, Math.max(0, (container.scrollTop / scrollableHeight) * 100))
      : 100;
}

function handleArticleScroll() {
  updateReadingProgress();
  scheduleSaveArticleScrollPosition();
}

function scrollToArticleTop() {
  articleScrollContainer.value?.scrollTo({ top: 0, behavior: 'smooth' });
}

function restoreArticleScrollPosition(articleId: number | null | undefined = props.article?.id) {
  const container = articleScrollContainer.value;
  if (!container || !articleId) return;

  if (!appSettings.value.remember_article_position) {
    pendingScrollRestoreArticleId = null;
    pendingScrollRestoreAttempts = 0;
    return;
  }

  const savedTop = loadArticleScrollPositions()[String(articleId)];
  if (savedTop === undefined) {
    pendingScrollRestoreArticleId = null;
    pendingScrollRestoreAttempts = 0;
    return;
  }

  window.requestAnimationFrame(() => {
    const maxScrollTop = Math.max(0, container.scrollHeight - container.clientHeight);
    container.scrollTop = Math.min(savedTop, maxScrollTop);

    pendingScrollRestoreAttempts += 1;
    if (maxScrollTop >= savedTop || savedTop === 0 || pendingScrollRestoreAttempts >= 5) {
      pendingScrollRestoreArticleId = null;
      pendingScrollRestoreAttempts = 0;
    }
  });
}

async function restorePendingArticleScrollPosition() {
  if (!pendingScrollRestoreArticleId || pendingScrollRestoreArticleId !== props.article?.id) return;

  await nextTick();
  restoreArticleScrollPosition(pendingScrollRestoreArticleId);
}

// Load settings using composables
async function loadSettings() {
  await loadSummarySettings();
  await loadTranslationSettings();
}

// Translate text using the API
async function translateText(
  text: string,
  force: boolean = false,
  requestIsCurrent: () => boolean = () => true,
  interactive = force
): Promise<TranslationResult> {
  if (!text || !translationEnabled.value) {
    return { text: '', html: '', failed: false };
  }

  const requestBody = {
    text: text,
    target_language: targetLanguage.value,
    force: force,
  };

  try {
    const res = await requestTranslation(
      '/api/articles/translate-text',
      requestBody,
      requestIsCurrent
    );

    if (!requestIsCurrent() || res.status === 204) return { text: '', html: '', failed: false };
    if (res.ok) {
      const data = await res.json();
      if (!requestIsCurrent()) return { text: '', html: '', failed: false };

      return {
        text: data.translated_text || '',
        html: data.html || '',
        failed: false,
        alreadyTarget:
          (data.skipped === 'true' || data.skipped === true) &&
          data.reason === 'already_target_language',
      };
    } else {
      if (interactive && requestIsCurrent())
        notifyTranslationError(t('common.errors.translatingContent'));
    }
  } catch {
    if (interactive && requestIsCurrent()) notifyTranslationError(t('common.errors.translating'));
  }
  return { text: '', html: '', failed: true };
}

function clipTranslationContext(text: string, length: number): string {
  return Array.from(text.replace(/\s+/g, ' ').trim()).slice(0, length).join('');
}

async function translateBatch(
  batch: ArticleTranslationBatch,
  previousTranslation: string,
  force: boolean,
  requestIsCurrent: () => boolean
): Promise<Map<HTMLElement, TranslationResult> | null> {
  try {
    const response = await requestTranslation(
      '/api/articles/translate-text',
      {
        segments: batch.entries.map(({ text }) => text),
        target_language: targetLanguage.value,
        force,
        article_context: {
          title: clipTranslationContext(props.article.title, 220),
          heading: batch.heading,
          previous: batch.previous,
          previous_translation: clipTranslationContext(previousTranslation, 180),
        },
      },
      requestIsCurrent
    );
    if (!requestIsCurrent() || response.status === 204) return new Map();
    if (!response.ok) return new Map();
    const data: {
      use_single?: boolean;
      segments?: { translated_text: string; failed?: boolean; already_target_language?: boolean }[];
    } = await response.json();
    if (data.use_single) return null;
    return new Map(
      batch.entries.flatMap(({ element }, index) => {
        const result = data.segments?.[index];
        return result
          ? [
              [
                element,
                {
                  text: result.translated_text,
                  html: '',
                  failed: result.failed === true,
                  alreadyTarget: result.already_target_language,
                },
              ] as const,
            ]
          : [];
      })
    );
  } catch {
    return new Map();
  }
}

function clearTranslatedSummary() {
  summaryTranslationRequestId += 1;
  translatedSummary.value = null;
  isTranslatingSummary.value = false;
}

// Translate the finished summary regardless of its source. Language detection
// and the translation cache still avoid unnecessary provider requests.
async function translateSummary(result: SummaryResult | null) {
  clearTranslatedSummary();

  if (
    !translationEnabled.value ||
    manualTranslation.value ||
    !result?.summary ||
    result.is_too_short
  ) {
    return;
  }

  const requestId = summaryTranslationRequestId;
  const articleId = props.article.id;
  const requestIsCurrent = () =>
    requestId === summaryTranslationRequestId &&
    props.article.id === articleId &&
    translationEnabled.value;
  isTranslatingSummary.value = true;
  const translation = await translateText(result.summary, false, requestIsCurrent);

  if (!requestIsCurrent()) {
    return;
  }

  isTranslatingSummary.value = false;
  if (!translation.text) return;

  translatedSummary.value = translation;
}

// Force translate content
async function forceTranslateContent() {
  if (!displayContent.value) return;

  lastTranslatedArticleId.value = null;
  lastTranslatedContentHash.value = '';
  await translateContentParagraphs(displayContent.value, { force: true });
}

const isTranslatingArticle = computed(() => isTranslatingTitle.value || isTranslatingContent.value);
const canTranslateEntireArticle = computed(
  () => Boolean(displayContent.value) && !props.isLoadingContent && !isTranslatingArticle.value
);

async function translateEntireArticle() {
  if (!canTranslateEntireArticle.value || !translationEnabled.value) return;
  await Promise.all([
    translateTitle(props.article, { interactive: true }),
    translateContentParagraphs(displayContent.value, { interactive: true }),
  ]);
}

const { fullArticleContent, isFetchingFullArticle, fetchFullArticle } = useFullArticle({
  article: () => props.article,
  rssContent: () => props.articleContent,
  enabled: () => appSettings.value.full_text_fetch_enabled,
  automatic: () => shouldAutoExpandContent.value,
  loading: () => props.isLoadingContent,
  onSuccess: () => window.showToast(t('article.action.fullArticleFetched'), 'success'),
  onError: () => window.showToast(t('common.errors.fetchingFullArticle'), 'error'),
  onAutomaticFallback: () => {
    if (shouldWaitForFullContentBeforeSummary.value && props.articleContent)
      void generateSummary(props.article);
  },
  onContent: async (content) => {
    const article = props.article;
    if (shouldWaitForFullContentBeforeSummary.value) void generateSummary(article);
    await nextTick();
    if (props.article.id !== article.id) return;
    enhanceRendering('.prose-content');
    if (translationEnabled.value) await translateContentParagraphs(content);
  },
});

const canReadAloud = computed(
  () => !!displayContent.value && !props.isLoadingContent &&
    !(translationOnlyMode.value && isTranslatingContent.value)
);

function readBody() {
  const prose = articleBody.value?.prose;
  if (prose && canReadAloud.value) speech.value?.start(prose, translationOnlyMode.value);
}

// Changing the rendered text invalidates the current sentence positions.
watch([displayContent, translationOnlyMode, canReadAloud], () => speech.value?.stop());

async function enterReadingMode() {
  if (!appSettings.value.full_text_fetch_enabled) {
    window.showToast(t('article.action.readingModeRssOnly'), 'info');
    return;
  }
  if (!fullArticleContent.value) await fetchFullArticle();
}

defineExpose({
  enterReadingMode,
  isFetchingFullArticle,
  translateEntireArticle,
  canTranslateEntireArticle,
  isTranslatingArticle,
  translationOnlyMode,
});

// Generate summary for the current article
async function generateSummary(article: Article, force: boolean = false) {
  if (!summaryEnabled.value || !article) {
    return;
  }

  // Only clear state if forcing regeneration
  if (force) {
    summaryResult.value = null;
  }

  const result = await generateSummaryComposable(article, displayContent.value, force);
  if (props.article.id !== article.id) return;

  // Update the article summary in store for caching
  if (result?.summary && result.source !== 'rss') {
    store.updateArticleSummary(article.id, result.summary);
  }

  // Set summary result
  summaryResult.value = result;
  void translateSummary(result);
}

// Check if should auto-generate summary
function shouldAutoGenerateSummary(): boolean {
  if (!summaryEnabled.value) return false;

  // Local and RSS summaries are inexpensive and do not consume AI quota.
  if (summaryProvider.value === 'local' || summaryProvider.value === 'rss') return true;

  // For AI provider, check trigger mode
  if (summaryProvider.value === 'ai') {
    return summaryTriggerMode.value === 'auto';
  }

  return false;
}

// Check if should wait for full content before generating summary
// This returns true when:
// 1. Summary uses AI with auto trigger mode, OR uses local algorithm
// 2. AND "auto show all content" is enabled
const shouldWaitForFullContentBeforeSummary = computed(() => {
  if (!summaryEnabled.value) return false;

  // Check if summary should be auto-generated
  const shouldAutoGen = shouldAutoGenerateSummary();
  if (!shouldAutoGen) return false;

  // If summary is auto-generated and auto-expand content is enabled, wait for full content
  return appSettings.value.full_text_fetch_enabled && shouldAutoExpandContent.value;
});

// Translate title
async function translateTitle(article: Article, { force = false, interactive = force } = {}) {
  const requestId = ++titleTranslationRequestId;
  isTranslatingTitle.value = false;
  if (!titleTranslationEnabled.value || !article?.title || (manualTranslation.value && !interactive))
    return;
  const requestIsCurrent = () =>
    requestId === titleTranslationRequestId &&
    props.article?.id === article.id &&
    titleTranslationEnabled.value;
  isTranslatingTitle.value = true;
  const translation = await translateText(article.title, force, requestIsCurrent, interactive);
  if (!requestIsCurrent()) return;
  translatedTitle.value = translation.text;
  isTranslatingTitle.value = false;
}

watch(
  () => appSettings.value.translation_skip_title,
  () => {
    if (!titleTranslationEnabled.value) translatedTitle.value = '';
    void translateTitle(props.article);
  }
);

// Simple hash function for content (for detecting content changes)
function simpleHash(str: string): string {
  let hash = 0;
  for (let i = 0; i < str.length; i++) {
    const char = str.charCodeAt(i);
    hash = (hash << 5) - hash + char;
    hash = hash & hash; // Convert to 32bit integer
  }
  return hash.toString(36);
}

// Translate content paragraphs while preserving inline elements (formulas, code, images)
async function translateContentParagraphs(
  content: string,
  { force = false, interactive = force, paragraph }: ContentTranslationOptions = {}
): Promise<boolean> {
  if (!translationEnabled.value || !content) {
    return true;
  }

  if (manualTranslation.value && !interactive) {
    await nextTick();
    const prose = articleScrollContainer.value?.querySelector('.prose-content');
    if (prose) wrapOrphanedTextNodes(prose);
    return true;
  }

  // Calculate content hash to detect if content has changed
  const contentHash = simpleHash(content);

  // Prevent duplicate translations for the same content
  // Check both article ID and content hash to handle RSS content vs full content
  if (
    !interactive &&
    !paragraph &&
    lastTranslatedArticleId.value === props.article?.id &&
    lastTranslatedContentHash.value === contentHash
  ) {
    return true;
  }

  isTranslatingContent.value = true;
  translationSkipped.value = false;
  const articleID = props.article?.id || null;
  const requestID = ++contentTranslationRequestId;
  const requestIsCurrent = () =>
    requestID === contentTranslationRequestId &&
    props.article?.id === articleID &&
    translationEnabled.value;
  lastTranslatedArticleId.value = paragraph ? null : articleID;
  lastTranslatedContentHash.value = paragraph ? '' : contentHash;

  // Wait for content to render
  await nextTick();
  if (!requestIsCurrent()) return false;

  // Find all text elements in the prose content
  const proseContainer = articleScrollContainer.value?.querySelector('.prose-content');
  if (!proseContainer) {
    isTranslatingContent.value = false;
    lastTranslatedArticleId.value = null;
    lastTranslatedContentHash.value = '';
    return false;
  }

  // Remove any existing translations first
  if (paragraph && !proseContainer.contains(paragraph)) {
    isTranslatingContent.value = false;
    return false;
  }
  const existingTranslations = (paragraph || proseContainer).querySelectorAll('.translation-text');
  if (paragraph?.nextElementSibling?.classList.contains('translation-text'))
    paragraph.nextElementSibling.remove();
  existingTranslations.forEach((el) => el.remove());
  if (paragraph?.classList.contains('translation-source')) {
    paragraph.classList.remove('translation-source');
  }
  (paragraph || proseContainer)
    .querySelectorAll<HTMLElement>('.translation-source')
    .forEach((el) => el.classList.remove('translation-source'));
  (paragraph || proseContainer)
    .querySelectorAll<HTMLElement>('.translation-source-content')
    .forEach((source) => source.replaceWith(...Array.from(source.childNodes)));

  wrapOrphanedTextNodes(proseContainer);

  // Find all translatable elements
  // For lists: translate individual li items, translation stays inside the same li
  // For tables: translate td/th cells, translation stays inside the same cell
  // For blockquotes: translate inner paragraphs, not the blockquote itself
  const textTags = [
    'P',
    'H1',
    'H2',
    'H3',
    'H4',
    'H5',
    'H6',
    'LI',
    'TD',
    'TH',
    'FIGCAPTION',
    'DT',
    'DD',
  ];

  // Track which elements we've already translated to avoid duplicates
  const translatedElements = new Set<HTMLElement>();
  let translationFailed = false;
  let checkedParagraphs = 0;
  let alreadyTargetParagraphs = 0;

  // Process elements level by level to handle nested structures correctly
  // First, get all elements and sort them by depth (shallowest first)
  const allElements = paragraph
    ? [paragraph]
    : Array.from(proseContainer.querySelectorAll<HTMLElement>(textTags.join(',')));

  const useContextualTranslation = translationSettings.value.provider === 'ai';
  const batchFor = new Map<Element, ArticleTranslationBatch>();
  const prepared = new Map<Element, ReturnType<typeof extractTextWithPlaceholders>>();
  let previousTranslation = '';
  function isTechnicalContent(element: HTMLElement): boolean {
    return (
      !!element.closest('pre,kbd') ||
      element.tagName === 'CODE' ||
      element.matches('.katex,.katex-display,.katex-inline') ||
      hasOnlyPreservedContent(element)
    );
  }

  if (useContextualTranslation) {
    // Collect in article order before inserting translations into the DOM.
    let heading = '';
    if (paragraph) {
      for (const title of proseContainer.querySelectorAll('h1,h2,h3,h4,h5,h6')) {
        if (!(title.compareDocumentPosition(paragraph) & Node.DOCUMENT_POSITION_FOLLOWING)) break;
        heading = clipTranslationContext(title.textContent || '', 160);
      }
    }
    let previous = '';
    let batch: ArticleTranslationBatch | undefined;
    let batchSize = 0;
    for (const element of allElements) {
      if (/^H[1-6]$/.test(element.tagName)) {
        heading = clipTranslationContext(element.textContent || '', 160);
        batch = undefined;
      }
      if (isTechnicalContent(element)) continue;
      const source = extractTextWithPlaceholders(element);
      if (source.text.length < 2) continue;
      prepared.set(element, source);
      const size = Array.from(source.text).length;
      if (size > 2450) {
        batch = undefined;
      } else {
        if (!batch || batch.entries.length === 8 || batchSize + size > 2450) {
          batch = { entries: [], heading, previous };
          batchSize = 0;
        }
        batch.entries.push({ element, text: source.text });
        batchSize += size;
        batchFor.set(element, batch);
      }
      previous = clipTranslationContext(source.text, 180);
    }
  }

  // Sort by depth (number of ancestors) to process outermost elements first
  if (!useContextualTranslation)
    allElements.sort((a, b) => {
      const getDepth = (el: Element): number => {
        let depth = 0;
        let parent = el.parentElement;
        while (parent && parent !== proseContainer) {
          depth++;
          parent = parent.parentElement;
        }
        return depth;
      };
      return getDepth(a) - getDepth(b);
    });

  // Helper function to check if an element can contain nested translatable content
  const canContainNestedTranslatableElements = (el: HTMLElement): boolean => {
    // These elements can contain other translatable elements
    const nestableTags = ['LI', 'BLOCKQUOTE', 'DD', 'DT', 'TD', 'TH'];
    return nestableTags.includes(el.tagName);
  };

  // Helper function to get nested translatable children (direct children only)
  const getNestedTranslatableChildren = (el: HTMLElement): Element[] => {
    return Array.from(el.children).filter((child) => textTags.includes(child.tagName));
  };

  for (const htmlEl of allElements) {
    // Skip if inside a translation element
    if (htmlEl.closest('.translation-text')) continue;

    // Skip if already has translation inside
    if (htmlEl.querySelector('.translation-text')) continue;

    // Skip if we've already translated this element
    if (translatedElements.has(htmlEl)) continue;

    // Skip if this element's parent or any ancestor was already translated
    // EXCEPTION: For LI/BLOCKQUOTE/DD/DT/TD/TH elements, if the parent element
    // also contains nested elements, allow translation
    let hasTranslatedAncestor = false;
    let ancestor = htmlEl.parentElement;
    while (ancestor && ancestor !== proseContainer) {
      if (translatedElements.has(ancestor)) {
        // If current element is also nestable (like LI), check if ancestor has nested children
        if (canContainNestedTranslatableElements(htmlEl)) {
          const ancestorNested = getNestedTranslatableChildren(ancestor as HTMLElement);
          if (ancestorNested.length > 0) {
            // Both are nestable and ancestor has nested children, allow this one
            ancestor = ancestor.parentElement;
            continue;
          }
        }
        hasTranslatedAncestor = true;
        break;
      }
      ancestor = ancestor.parentElement;
    }
    if (hasTranslatedAncestor) continue;

    // Skip elements that are entirely technical content (no translatable text)
    if (isTechnicalContent(htmlEl)) continue;

    // Extract text with placeholders for inline elements (formulas, code, images) and hyperlinks
    const {
      text: textWithPlaceholders,
      preservedElements,
      hyperlinks,
    } = prepared.get(htmlEl) || extractTextWithPlaceholders(htmlEl);

    if (!textWithPlaceholders || textWithPlaceholders.length < 2) continue;

    // Translate the text (with placeholders and link markers)
    const batch = batchFor.get(htmlEl);
    if (batch && batch.results === undefined) {
      batch.results = await translateBatch(batch, previousTranslation, force, requestIsCurrent);
    }
    const translation = batch?.results
      ? (batch.results.get(htmlEl) ?? { text: '', html: '', failed: true })
      : await translateText(textWithPlaceholders, force, requestIsCurrent, interactive);
    if (!requestIsCurrent()) return false;
    checkedParagraphs++;
    if (translation.alreadyTarget) alreadyTargetParagraphs++;
    if (translation.failed) {
      translationFailed = true;
      previousTranslation = '';
      if (batch?.results && interactive)
        notifyTranslationError(t('common.errors.translatingContent'));
      continue;
    }
    const translatedText = translation.text;
    previousTranslation = translatedText;

    // Skip if translation is same as original or empty
    if (!translatedText || translatedText === textWithPlaceholders) {
      continue;
    }

    // Restore preserved elements and hyperlinks in the translated text
    const translatedHTML = withLazyImages(
      restorePreservedElements(translatedText, preservedElements, hyperlinks)
    );

    // Determine how to insert translation based on element type
    const tagName = htmlEl.tagName;

    if (
      tagName === 'LI' ||
      tagName === 'TD' ||
      tagName === 'TH' ||
      tagName === 'DD' ||
      tagName === 'DT'
    ) {
      // Keep structurally constrained content inside its parent, but wrap the
      // original nodes so translation-only mode can hide them independently.
      const sourceEl = document.createElement('div');
      sourceEl.className = 'translation-source-content';
      while (htmlEl.firstChild) sourceEl.appendChild(htmlEl.firstChild);
      const translationEl = document.createElement('div');
      translationEl.className = 'translation-text translation-inline';
      translationEl.innerHTML = translatedHTML;
      htmlEl.appendChild(sourceEl);
      htmlEl.appendChild(translationEl);
    } else if (htmlEl.closest('blockquote')) {
      // Insert blockquote translations as siblings so the original paragraph
      // can be hidden without also hiding its translation.
      const translationEl = document.createElement('div');
      translationEl.className = 'translation-text translation-blockquote';
      translationEl.innerHTML = translatedHTML;
      htmlEl.classList.add('translation-source');
      htmlEl.parentNode?.insertBefore(translationEl, htmlEl.nextSibling);
    } else {
      // For standalone paragraphs, headings, figcaption: insert after as sibling
      const translationEl = document.createElement('div');
      translationEl.className = 'translation-text';
      translationEl.innerHTML = translatedHTML;
      htmlEl.classList.add('translation-source');
      htmlEl.parentNode?.insertBefore(translationEl, htmlEl.nextSibling);
    }

    // Mark this element as translated
    translatedElements.add(htmlEl);
  }

  // Re-apply rendering enhancements to translation elements (for math formulas)
  await nextTick();
  if (!requestIsCurrent()) return false;
  proseContainer.querySelectorAll('.translation-text').forEach((el) => {
    renderMathFormulas(el as HTMLElement);
    highlightCodeBlocks(el as HTMLElement);
  });

  // Re-attach ALL event listeners after translation modifies the DOM
  // This includes unwrapping images from links, attaching image handlers, and link handlers
  await reattachContentInteractions();

  isTranslatingContent.value = false;
  // A mixed-language article must not be labelled skipped because its last paragraph is Chinese.
  translationSkipped.value =
    !paragraph &&
    !translationFailed &&
    checkedParagraphs > 0 &&
    alreadyTargetParagraphs === checkedParagraphs;
  if (translationFailed) {
    lastTranslatedArticleId.value = null;
    lastTranslatedContentHash.value = '';
  }
  return !translationFailed;
}

async function reattachContentInteractions() {
  await nextTick();
  await reattachImageInteractions();
  attachExternalLinkHandlers();
}

async function reattachImageInteractions() {
  if (!props.attachImageEventListeners || !displayContent.value) return;
  props.attachImageEventListeners();
}

function resolveExternalHref(rawHref: string | null): string | null {
  if (!rawHref || rawHref.startsWith('#')) return null;

  try {
    const url = props.article?.url ? new URL(rawHref, props.article.url) : new URL(rawHref);
    if (url.protocol !== 'http:' && url.protocol !== 'https:') return null;
    return url.href;
  } catch {
    return null;
  }
}

function attachExternalLinkHandlers() {
  const container = articleScrollContainer.value;
  if (!container) return;

  container.querySelectorAll<HTMLAnchorElement>('.prose-content a[href]').forEach((link) => {
    if (link.dataset.externalBrowserHandlerAttached === 'true') return;
    if (link.querySelector('img')) return;

    link.dataset.externalBrowserHandlerAttached = 'true';
    link.addEventListener(
      'click',
      (event: MouseEvent) => {
        const href = resolveExternalHref(link.getAttribute('href'));
        if (!href) return;

        event.preventDefault();
        event.stopPropagation();
        event.stopImmediatePropagation();
        void openInBrowser(href);
      },
      { capture: true }
    );
  });
}

// Clear text selection when clicking outside the selected content
function handleContainerClick(event: MouseEvent) {
  const clicked = event.target;
  if (
    translationEnabled.value &&
    (mobileControls.value
      ? manualTranslation.value && pickingParagraph.value && !window.getSelection()?.toString()
      : event.ctrlKey || event.metaKey) &&
    clicked instanceof Element &&
    !clicked.closest(
      'a,button,input,textarea,select,code,pre,kbd,.katex,.translation-text,[contenteditable]'
    )
  ) {
    const paragraph = clicked.closest<HTMLElement>('p,li,h1,h2,h3,h4,h5,h6,td,th,figcaption,dt,dd');
    const prose = articleScrollContainer.value?.querySelector('.prose-content');
    if (paragraph && prose?.contains(paragraph)) {
      event.preventDefault();
      event.stopPropagation();
      if (!isTranslatingContent.value) {
        pickingParagraph.value = false;
        void translateContentParagraphs(displayContent.value, { force: true, paragraph });
      }
      return;
    }
  }
  const selection = window.getSelection();
  if (!selection || selection.toString().length === 0) return;

  const target = event.target as HTMLElement;

  // Don't clear if clicking on:
  // - Links, buttons, or interactive elements
  // - Inputs, textareas
  // - Elements within the selection
  const isInteractive =
    target.tagName === 'A' ||
    target.tagName === 'BUTTON' ||
    target.tagName === 'INPUT' ||
    target.tagName === 'TEXTAREA' ||
    target.closest('a') !== null ||
    target.closest('button') !== null;

  if (isInteractive) return;

  // Check if target is within the current selection
  try {
    if (selection.containsNode(target, true)) {
      return;
    }
  } catch {
    // containsNode can throw in some cases, ignore and proceed
  }

  // Clear the selection
  selection.removeAllRanges();
}

// Handle auto show all content setting change
function onAutoShowAllContentChanged(e: Event): void {
  const customEvent = e as CustomEvent<{ value: boolean }>;
  autoShowAllContent.value = customEvent.detail.value;
}

// Handle summary settings change
async function onSummarySettingsChanged(): Promise<void> {
  // Reload summary settings to get the latest enabled state
  await loadSummarySettings();

  // Clear cached summary when settings change
  if (props.article) {
    summaryResult.value = null;
    clearTranslatedSummary();
    // Auto-generate summary if newly enabled
    // But wait for full content if both conditions are met:
    // 1. Summary uses AI auto trigger OR local algorithm
    // 2. AND auto-show all content is enabled
    if (shouldAutoGenerateSummary() && props.articleContent) {
      if (!shouldWaitForFullContentBeforeSummary.value) {
        setTimeout(() => generateSummary(props.article), 100);
      }
      // If we should wait for full content, and full content exists, generate summary now
      else if (fullArticleContent.value) {
        setTimeout(() => generateSummary(props.article), 100);
      }
      // If we should wait but full content doesn't exist yet,
      // it will be generated after fetchFullArticle completes
    }
  }
}

// Re-translate the RSS summary when translation settings or the target language change.
async function onTranslationSettingsChanged(): Promise<void> {
  translationSkipped.value = false;
  titleTranslationRequestId += 1;
  isTranslatingTitle.value = false;
  contentTranslationRequestId += 1;
  isTranslatingContent.value = false;
  await loadTranslationSettings();
  clearTranslatedSummary();

  if (!props.article) return;

  if (translationEnabled.value) {
    translateTitle(props.article);
    if (summaryResult.value) {
      void translateSummary(summaryResult.value);
    }
    if (displayContent.value) {
      lastTranslatedArticleId.value = null;
      await nextTick();
      translateContentParagraphs(displayContent.value);
    }
  } else {
    translatedTitle.value = '';
    lastTranslatedArticleId.value = null;
  }
}

// Watch for article changes and regenerate summary + translations
watch(
  () => props.article?.id,
  async (newId, oldId) => {
    if (newId !== oldId) {
      if (oldId !== undefined) {
        saveArticleScrollPosition(oldId);
      }

      // Scroll to top when switching articles
      if (articleScrollContainer.value) {
        articleScrollContainer.value.scrollTop = 0;
      }
      readingProgress.value = 0;
      showBackToTop.value = false;
      pendingScrollRestoreArticleId = appSettings.value.remember_article_position
        ? (newId ?? null)
        : null;
      pendingScrollRestoreAttempts = 0;

      // Cancel any ongoing summary generation for the previous article
      if (oldId !== undefined) {
        cancelSummaryGeneration(oldId);
      }

      summaryResult.value = null;
      clearTranslatedSummary();
      translatedTitle.value = '';
      translationSkipped.value = false;
      titleTranslationRequestId += 1;
      isTranslatingTitle.value = false;
      contentTranslationRequestId += 1;
      isTranslatingContent.value = false;
      lastTranslatedArticleId.value = null; // Reset translation tracking
      lastTranslatedContentHash.value = '';

      if (props.article) {
        // Check if article has a cached summary first
        if (props.article.summary && props.article.summary.trim() !== '') {
          // Load the cached summary by calling API to get HTML
          // Don't use on-the-fly summarization, let backend convert cached markdown to HTML
          const result = await generateSummaryComposable(props.article, '', false);

          // Set summary result
          if (result) {
            summaryResult.value = result;
            void translateSummary(result);
          }
        } else if (shouldAutoGenerateSummary()) {
          // Only auto-generate if no cached summary exists
          // But wait for full content if both conditions are met:
          // 1. Summary uses AI auto trigger OR local algorithm
          // 2. AND auto-show all content is enabled
          if (!shouldWaitForFullContentBeforeSummary.value) {
            setTimeout(() => generateSummary(props.article), 100);
          }
        }

        await restorePendingArticleScrollPosition();

        // Translate title
        if (translationEnabled.value) {
          translateTitle(props.article);
        }
      }
    }
  }
);

// Watch for article content changes to trigger translation
// This handles both cases:
// 1. Content is loaded from cache (isLoadingContent never changes)
// 2. Content is fetched and becomes available
watch(
  () => [props.article?.id, props.articleContent, translationEnabled.value] as const,
  async (newValue, oldValue) => {
    const [newArticleId, newContent, newTranslationEnabled] = newValue || [
      undefined,
      undefined,
      false,
    ];
    const [oldArticleId, oldContent, oldTranslationEnabled] = oldValue || [
      undefined,
      undefined,
      false,
    ];

    // Trigger when:
    // 1. Article changes AND content is present
    // 2. Same article but content changes (from empty to loaded) AND translation is enabled
    // 3. Translation setting changes from false to true AND content is present
    const articleChanged = newArticleId !== oldArticleId;
    const contentJustLoaded =
      newArticleId && oldContent === '' && newContent && newContent !== oldContent;
    const translationJustEnabled =
      oldTranslationEnabled === false && newTranslationEnabled === true;

    const shouldTrigger =
      newContent && newArticleId && (articleChanged || contentJustLoaded || translationJustEnabled);

    if (shouldTrigger) {
      // Wait for DOM to update with the new content
      await nextTick();

      // Enhance rendering first (math formulas, etc.)
      enhanceRendering('.prose-content');

      // Re-attach image and link event listeners after rendering enhancements
      await reattachContentInteractions();
      await restorePendingArticleScrollPosition();

      // Generate summary if needed
      // But wait for full content if both conditions are met:
      // 1. Summary uses AI auto trigger OR local algorithm
      // 2. AND auto-show all content is enabled
      if (shouldAutoGenerateSummary()) {
        // If we should wait for full content, don't generate summary here
        // It will be generated after fetchFullArticle completes
        if (!shouldWaitForFullContentBeforeSummary.value) {
          setTimeout(() => generateSummary(props.article), 100);
        }
      }

      // Translate content if enabled
      if (newTranslationEnabled && lastTranslatedArticleId.value !== newArticleId) {
        await nextTick();
        translateContentParagraphs(newContent);
      }
    }
  },
  { immediate: true } // Run immediately on component mount
);

onMounted(async () => {
  await loadSettings();
  await nextTick();
  updateReadingProgress();
  if (props.article) {
    pendingScrollRestoreArticleId = props.article.id;
    pendingScrollRestoreAttempts = 0;

    // Check for cached summary first
    if (props.article.summary && props.article.summary.trim() !== '') {
      // Load the cached summary by calling API to get HTML
      const result = await generateSummaryComposable(props.article, '', false);

      // Set summary result
      if (result) {
        summaryResult.value = result;
        void translateSummary(result);
      }
    } else if (shouldAutoGenerateSummary() && props.articleContent) {
      // Only auto-generate if no cached summary exists
      // But wait for full content if both conditions are met:
      // 1. Summary uses AI auto trigger OR local algorithm
      // 2. AND auto-show all content is enabled
      if (!shouldWaitForFullContentBeforeSummary.value) {
        setTimeout(() => generateSummary(props.article), 100);
      }
    }

    // Translate title
    if (translationEnabled.value) {
      translateTitle(props.article);
    }
    // Content translation is handled by the watch on [article.id, articleContent]

    // Enhance rendering if content is already loaded
    if (props.articleContent && !props.isLoadingContent) {
      await nextTick();
      enhanceRendering('.prose-content');
      // Re-attach image and link event listeners after rendering
      await reattachContentInteractions();
      await restorePendingArticleScrollPosition();
    }
  }
});

// Ensure image interactions stay attached when content is (re)rendered
watch(
  () => props.articleContent,
  async (content) => {
    if (content) {
      // Wait for v-html to update the DOM before attaching event listeners
      await nextTick();
      await reattachContentInteractions();
      await restorePendingArticleScrollPosition();
    }
  },
  { immediate: true }
);

// Watch for full article content changes and reattach event listeners
// This is necessary because displayContent uses fullArticleContent when available,
// but the watch above only monitors props.articleContent
watch(fullArticleContent, async (content) => {
  if (content) {
    // Wait for v-html to update the DOM before attaching event listeners
    await nextTick();
    await reattachContentInteractions();
    await restorePendingArticleScrollPosition();
  }
});

// Clean up event listeners
onBeforeUnmount(() => {
  clearTranslatedSummary();
  titleTranslationRequestId += 1;
  isTranslatingTitle.value = false;
  contentTranslationRequestId += 1;
  if (scrollSaveTimer) {
    clearTimeout(scrollSaveTimer);
    scrollSaveTimer = null;
  }
  saveArticleScrollPosition();

  // Cancel any ongoing summary generation
  if (props.article?.id) {
    cancelSummaryGeneration(props.article.id);
  }

  window.removeEventListener(
    'auto-show-all-content-changed',
    onAutoShowAllContentChanged as EventListener
  );

  window.removeEventListener('summary-settings-changed', onSummarySettingsChanged as EventListener);
  window.removeEventListener(
    'translation-settings-changed',
    onTranslationSettingsChanged as EventListener
  );
});
</script>

<template>
  <div class="article-reader relative min-h-0 flex-1 overflow-hidden bg-bg-primary">
    <div class="reader-stage">
      <FloatingToc
        :auto-dock="showFloatingToc"
        :article-id="article.id"
        :scroll-container="articleScrollContainer"
        :show-translations="showTranslations"
        :translation-only="translationOnlyMode"
      />
      <div class="reader-column flex flex-col">
        <ArticleSpeech ref="speech" :article-id="article.id" />
        <div
          class="pointer-events-none absolute inset-x-0 top-0 z-20 h-0.5 bg-border/40"
          role="progressbar"
          :aria-label="t('article.content.readingProgress')"
          aria-valuemin="0"
          aria-valuemax="100"
          :aria-valuenow="Math.round(readingProgress)"
        >
          <div
            class="h-full bg-linear-to-r from-[var(--accent-companion)] to-accent motion-safe:transition-[width] duration-100 ease-out"
            :style="{ width: `${readingProgress}%` }"
          ></div>
        </div>
        <button v-if="mobileControls && manualTranslation && translationEnabled && pickingParagraph"
          class="min-h-11 bg-bg-secondary text-sm text-accent" @click="pickingParagraph = false">
          {{ t('article.translation.pickParagraphActive') }} · {{ t('common.cancel') }}
        </button>
        <div
          ref="articleScrollContainer"
          data-article-content
          class="min-h-0 flex-1 overflow-y-auto p-3 sm:p-6 scroll-smooth motion-reduce:scroll-auto"
          @click="handleContainerClick"
          @contextmenu="onTextContextMenu"
          @scroll="handleArticleScroll"
          @touchstart.passive="swipe.touchstart"
          @touchmove="swipe.touchmove"
          @touchend="swipe.touchend"
          @touchcancel="swipe.touchcancel"
          @wheel="swipe.wheel"
        >
          <article
            class="max-w-3xl mx-auto [container-type:inline-size]"
            :class="{
              'hide-translations': !showTranslations,
              'translation-only-mode': translationOnlyMode,
            }"
          >
            <ArticleTitle
              :article="article"
              :can-read-aloud="canReadAloud && !speech?.active"
              :translated-title="showTranslations && titleTranslationEnabled ? translatedTitle : ''"
              :is-translating-title="showTranslations && isTranslatingTitle"
              :translation-enabled="translationEnabled"
              :translation-only-mode="translationOnlyMode"
              :translate-title-enabled="titleTranslationEnabled"
              :manual-translation="manualTranslation"
              :translation-skipped="translationSkipped"
              :is-translating-content="isTranslatingContent"
              @translate-title="translateTitle(article, { force: true })"
              @force-translate="forceTranslateContent"
              @read-aloud="readBody"
            />

            <TranslationQueueStatus
              v-if="
                translationEnabled &&
                (isTranslatingTitle || isTranslatingContent || isTranslatingSummary)
              "
              class="mb-4"
            />

            <div v-if="translationEnabled && manualTranslation" class="text-xs text-text-secondary mb-4">
              <button v-if="mobileControls && !pickingParagraph" type="button" class="overlay-button overlay-secondary w-full min-h-11"
                :disabled="isTranslatingContent" @click="pickingParagraph = true">
                {{ t('article.translation.pickParagraph') }}
              </button>
              <span v-else-if="!mobileControls">{{ t('article.translation.manualHint') }}</span>
            </div>

            <div v-if="article.audio_url || article.video_url" class="mb-4 space-y-3">
              <AudioPlayer
                v-if="article.audio_url"
                :audio-url="article.audio_url"
                :article-title="article.title"
                :cover-url="audioCoverUrl"
              />
              <VideoPlayer
                v-if="article.video_url"
                :key="article.id"
                :video-url="article.video_url"
                :article-title="article.title"
              />
            </div>

            <ArticleSummary
              v-if="summaryEnabled"
              :summary-result="summaryResult"
              :is-loading-summary="isLoadingSummary"
              :translated-summary="translatedSummary"
              :is-translating-summary="isTranslatingSummary"
              :translation-enabled="translationEnabled && showTranslations"
              :translation-only-mode="translationOnlyMode"
              :summary-provider="summaryProvider"
              :summary-trigger-mode="summaryTriggerMode"
              :is-loading-content="props.isLoadingContent"
              @generate-summary="generateSummary(props.article, true)"
            />

            <ArticleBody
              ref="articleBody"
              :article-content="displayContent"
              :is-translating-content="isTranslatingContent"
              :has-media-content="!!(article.audio_url || article.video_url)"
              :is-loading-content="isLoadingContent"
              @retry-load="handleRetryLoad"
            />

            <footer
              v-if="showFullTextButton || showRelatedArticles"
              class="article-ending"
              @keydown.enter.stop
              @keydown.space.stop
            >
              <button
                v-if="showFullTextButton"
                type="button"
                :disabled="isFetchingFullArticle"
                :aria-busy="isFetchingFullArticle"
                class="full-text-action reader-panel group mt-5 flex w-full items-center gap-3 text-start enabled:cursor-pointer disabled:cursor-wait"
                @click="fetchFullArticle()"
              >
                <span v-if="fullTextHost" class="reader-panel-heading min-w-0">
                  <PhArticle weight="duotone" :size="17" aria-hidden="true" />
                  <bdi class="truncate font-medium text-[var(--ui-muted)]" :title="fullTextHost">
                    {{ fullTextHost }}
                  </bdi>
                </span>
                <span class="full-text-button">
                  <PhSpinnerGap v-if="isFetchingFullArticle" :size="15" class="motion-safe:animate-spin" aria-hidden="true" />
                  {{ t(isFetchingFullArticle ? 'article.action.fetchingFullArticle' : 'article.action.fetchFullArticle') }}
                  <PhArrowRight v-if="!isFetchingFullArticle" :size="15" weight="bold" aria-hidden="true" />
                </span>
              </button>
              <RelatedArticles
                v-if="showRelatedArticles"
                :key="article.id"
                :article-id="article.id"
                :title-translation="relatedTitleTranslation"
                @open="emit('related', $event)"
              />
            </footer>
          </article>
        </div>

        <Transition
          enter-active-class="transition duration-200 ease-out"
          enter-from-class="translate-y-2 opacity-0"
          enter-to-class="translate-y-0 opacity-100"
          leave-active-class="transition duration-150 ease-in"
          leave-from-class="translate-y-0 opacity-100"
          leave-to-class="translate-y-2 opacity-0"
        >
          <button
            v-if="showBackToTop"
            class="absolute bottom-6 z-30 flex h-10 w-10 items-center justify-center rounded-full bg-bg-primary text-text-secondary shadow-md transition-colors hover:bg-accent/10 hover:text-accent cursor-pointer"
            :class="showChatButton && !isChatPanelOpen ? 'right-24' : 'right-6'"
            :title="t('article.action.backToTop')"
            :aria-label="t('article.action.backToTop')"
            @click="scrollToArticleTop"
          >
            <PhArrowUp :size="20" />
          </button>
        </Transition>

        <!-- Chat Button (shown when content is loaded and chat is enabled) -->
        <ArticleChatButton v-if="showChatButton && !isChatPanelOpen" @click="isChatPanelOpen = true" />
      </div>
    </div>

    <!-- Chat Panel -->
    <ArticleChatPanel
      v-if="isChatPanelOpen"
      :article="article"
      :article-content="fullArticleContent || articleContent"
      :settings="{
        ai_chat_enabled: appSettings.ai_chat_enabled,
        ai_chat_profile_id: appSettings.ai_chat_profile_id,
        ai_chat_quick_prompts: appSettings.ai_chat_quick_prompts,
        ai_chat_save_history: appSettings.ai_chat_save_history,
      }"
      @close="isChatPanelOpen = false"
    />
  </div>
</template>

<style scoped>
.article-reader {
  container: reader / inline-size;
}

.reader-stage {
  display: grid;
  grid-template: auto minmax(0, 1fr) / minmax(0, 1fr);
  height: 100%;
}

.reader-column {
  grid-area: 2 / 1;
  position: relative;
  min-width: 0;
  min-height: 0;
}

.full-text-action {
  padding-block: 0.625rem;
}

.full-text-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  margin-inline-start: auto;
  gap: 0.5rem;
  min-height: 2rem;
  padding: 0.375rem 0.875rem;
  border-radius: var(--ui-radius-control);
  box-shadow: inset 0 0 0 1px var(--ui-strong-fill), 0 1px 2px rgb(0 0 0 / 10%);
  background: var(--accent-fill);
  color: white;
  font-size: 0.8125rem;
  font-weight: 600;
}

.full-text-action:enabled:is(:hover, :focus-visible) .full-text-button {
  background: var(--accent-fill-hover);
}

.full-text-action:enabled:active .full-text-button {
  transform: translateY(1px);
  box-shadow: inset 0 2px 3px rgb(0 0 0 / 16%);
}

.full-text-action:disabled .full-text-button {
  background: var(--ui-ink);
  box-shadow: none;
}

.article-ending:has(> .full-text-action, > section) {
  padding-block-end: 3.25rem;
}

@container reader (min-width: 46rem) {
  .reader-stage:has(> .article-outline.auto-dock) {
    grid-template: minmax(0, 1fr) / minmax(0, 1fr) auto;
  }

  .reader-stage:has(> .article-outline.auto-dock) .reader-column {
    grid-area: 1 / 1;
  }
}
@media (width < 768px) {
  [data-article-content] {
    padding: calc(1.25rem + env(safe-area-inset-top)) clamp(1rem, 5vw, 2rem) 3rem;
    overscroll-behavior-y: contain;
  }
}
</style>
