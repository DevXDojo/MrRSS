<script setup lang="ts">
import ContextMenuTrigger from '@/components/common/ContextMenuTrigger.vue';
import { withShortcut } from '@/composables/ui/shortcutBindings';
import { ref, computed, onMounted, onBeforeUnmount } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhCheckSquare, PhEyeSlash, PhSquare, PhStar, PhClockCountdown } from '@phosphor-icons/vue';
import type { Article } from '@/types/models';
import { useArticleDateFormat } from '@/composables/article/useArticleDateFormat';
import { useArticleHoverRead } from '@/composables/article/useArticleHoverRead';
import { getProxiedMediaUrl, isMediaCacheEnabled } from '@/utils/mediaProxy';
import { useShowPreviewImages } from '@/composables/ui/useShowPreviewImages';
import { useAppStore } from '@/stores/app';
import { useSettings } from '@/composables/core/useSettings';
import { imageCache } from '@/utils/imageCache';

interface Props {
  article: Article;
  isActive: boolean;
  disabled?: boolean;
  selectionMode?: boolean;
  selected?: boolean;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  click: [event: MouseEvent];
  contextmenu: [event: MouseEvent];
  observeElement: [element: Element | null];
  hoverMarkAsRead: [articleId: number];
}>();

const { t } = useI18n();
const { showPreviewImages } = useShowPreviewImages();
const { settings } = useSettings();
const store = useAppStore();
const hasTranslation = computed(
  () =>
    !settings.value.translation_skip_title &&
    props.article.translated_title &&
    props.article.translated_title !== props.article.title
);

// Compact mode setting (layout_mode === 'compact')
const compactMode = computed(() => {
  return settings.value.layout_mode === 'compact';
});

const { enter: handleMouseEnter, leave: handleMouseLeave } = useArticleHoverRead(
  () => props.article,
  (id) => emit('hoverMarkAsRead', id),
  () => props.disabled === true || props.selectionMode === true
);

// Check if article is from RSSHub feed - O(1) lookup using feedMap
const isRSSHubArticle = computed(() => {
  // Early return if no feed_title
  if (!props.article.feed_title) return false;

  // Use feedMap for O(1) lookup instead of O(n) find/some
  const feed = store.feedMap.get(props.article.feed_id);
  return feed?.url.startsWith('rsshub://') || false;
});

const { formatArticleDate: formatDateWithI18n, formatArticleDateTime } = useArticleDateFormat();

const mediaCacheEnabled = ref(false);

const imageUrl = computed(() => {
  if (!props.article.image_url) return '';

  const originalUrl = props.article.image_url;
  const finalUrl = mediaCacheEnabled.value
    ? getProxiedMediaUrl(props.article.image_url, props.article.url)
    : originalUrl;

  // Use global cache manager to get the appropriate URL
  return imageCache.getImageUrl(finalUrl);
});

const shouldShowImage = computed(() => {
  return showPreviewImages.value && props.article.image_url;
});

// Track if image has failed to load - use a ref to avoid recomputation
const imageFailed = ref(false);
const imageLoading = ref(true);
// Track if image is in viewport for lazy loading
const imageInViewport = ref(false);
const imageContainerRef = ref<HTMLDivElement | null>(null);

// Shared intersection observer for all ArticleItem instances
let sharedObserver: IntersectionObserver | null = null;
const observerTargets = new WeakMap<Element, () => void>();

onMounted(() => {
  // Use IntersectionObserver to load images only when near viewport
  if ('IntersectionObserver' in window && imageContainerRef.value) {
    // Create or get shared observer
    if (!sharedObserver) {
      sharedObserver = new IntersectionObserver(
        (entries) => {
          entries.forEach((entry) => {
            const callback = observerTargets.get(entry.target);
            if (callback && entry.isIntersecting) {
              callback();
            }
          });
        },
        {
          // Start loading when image is 200px away from viewport
          rootMargin: '200px',
          // Trigger as soon as any part is visible
          threshold: 0,
        }
      );
    }

    // Setup callback for this image
    const callback = () => {
      imageInViewport.value = true;
      // Once loaded, stop observing this specific target
      if (sharedObserver && imageContainerRef.value) {
        sharedObserver.unobserve(imageContainerRef.value);
        observerTargets.delete(imageContainerRef.value);
      }
    };

    observerTargets.set(imageContainerRef.value, callback);
    sharedObserver.observe(imageContainerRef.value);
  } else {
    // Fallback: always load if IntersectionObserver not available
    imageInViewport.value = true;
  }

  // Check media cache setting
  isMediaCacheEnabled().then((enabled) => {
    mediaCacheEnabled.value = enabled;
  });
});

onBeforeUnmount(() => {
  if (sharedObserver && imageContainerRef.value) {
    sharedObserver.unobserve(imageContainerRef.value);
    observerTargets.delete(imageContainerRef.value);
  }
});

function handleImageLoad(event: Event) {
  const target = event.target as HTMLImageElement;
  const url = target.src;

  // Mark as loaded in global cache
  imageCache.markAsLoaded(url);
  imageLoading.value = false;
  imageFailed.value = false;

  // Add fade-in animation
  target.style.opacity = '1';
}

function handleImageError(event: Event) {
  const target = event.target as HTMLImageElement;
  const url = target.src;

  // Mark as failed and stop retrying
  imageLoading.value = false;
  imageFailed.value = true;

  // Update cache to mark as permanently failed
  imageCache.handleLoadError(url);
}
</script>

<template>
  <div
    :ref="(el) => emit('observeElement', el as Element | null)"
    :data-article-id="article.id"
    :title="
      selectionMode
        ? t(selected ? 'article.action.deselectArticle' : 'article.action.selectArticle')
        : withShortcut(t('article.action.openArticle'), 'openArticle')
    "
    :class="[
      'article-card',
      article.is_read ? 'read' : '',
      article.is_favorite ? 'favorite' : '',
      article.is_hidden ? 'hidden' : '',
      article.is_read_later ? 'read-later' : '',
      isActive ? 'active' : '',
      compactMode ? 'compact' : '',
      selected ? 'selected' : '',
    ]"
    @click="emit('click', $event)"
    @contextmenu="emit('contextmenu', $event)"
    @pointerenter="handleMouseEnter"
    @pointerleave="handleMouseLeave"
  >
    <span
      v-if="selectionMode"
      class="flex h-5 w-5 shrink-0 items-center justify-center self-center text-accent"
      aria-hidden="true"
    >
      <PhCheckSquare v-if="selected" :size="19" weight="fill" />
      <PhSquare v-else :size="19" />
    </span>
    <!-- Image placeholder with lazy loading - hidden completely on error -->
    <div
      v-if="shouldShowImage && !imageFailed"
      ref="imageContainerRef"
      class="article-thumbnail-placeholder"
      :class="{ 'compact-thumbnail': compactMode }"
    >
      <img
        v-if="imageInViewport && imageUrl"
        :src="imageUrl"
        :alt="article.title"
        class="article-thumbnail"
        :class="{ 'image-loaded': !imageLoading }"
        decoding="async"
        @load="handleImageLoad"
        @error="handleImageError"
      />
      <!-- Loading placeholder - only shown while loading -->
      <div
        v-if="imageLoading && imageInViewport"
        class="article-thumbnail article-thumbnail-loading"
      />
    </div>

    <div class="article-copy flex-1 min-w-0">
      <div class="flex items-start gap-1.5 sm:gap-2">
        <!-- Normal mode or no translation: single line title -->
        <h4
          v-if="!hasTranslation || compactMode"
          class="flex-1 m-0 text-base sm:text-base font-semibold leading-snug text-text-primary article-title"
          :class="{
            'mb-0.5 sm:mb-1': !compactMode,
            'mb-0': compactMode,
            'compact-title': compactMode,
            'read-title': article.is_read && compactMode,
          }"
        >
          <span
            v-if="hasTranslation"
            :class="{ 'read-translated-title': article.is_read && compactMode }"
          >
            {{ article.translated_title }}
          </span>
          <span v-else>{{ article.title }}</span>
          <span
            v-if="compactMode && hasTranslation"
            class="original-title-inline"
          >
            {{ article.title }}
          </span>
        </h4>
        <!-- Non-compact mode with translation: separate lines -->
        <div v-else class="min-w-0 flex-1">
          <h4
            class="m-0 mb-0 sm:mb-0.5 text-base sm:text-base font-semibold leading-snug text-text-primary article-title"
          >
            {{ article.translated_title }}
          </h4>
          <div class="article-original-title text-text-secondary mb-0.5 sm:mb-1">
            {{ article.title }}
          </div>
        </div>
        <PhEyeSlash
          v-if="article.is_hidden"
          :size="18"
          class="text-text-secondary flex-shrink-0 sm:w-5 sm:h-5"
          :title="t('article.action.hideArticle')"
        />
        <!-- Compact mode icons on the right -->
        <div
          v-if="compactMode"
          class="flex items-center gap-1.5 sm:gap-2 shrink-0 ml-1 self-center"
        >
          <PhClockCountdown
            v-if="article.is_read_later"
            :size="16"
            class="text-blue-500"
            weight="fill"
          />
          <PhStar v-if="article.is_favorite" :size="16" class="text-yellow-500" weight="fill" />
          <!-- FreshRSS indicator -->
          <img
            v-if="article.freshrss_item_id"
            src="/assets/plugin_icons/freshrss.svg"
            class="w-4 h-4 shrink-0"
            :title="t('setting.freshrss.syncedFeed')"
            alt="FreshRSS"
          />
          <!-- RSSHub indicator -->
          <img
            v-if="isRSSHubArticle"
            src="/assets/plugin_icons/rsshub.svg"
            class="w-4 h-4 shrink-0"
            :title="t('setting.rsshub.feed')"
            alt="RSSHub"
          />
        </div>
      </div>

      <!-- Feed source name and time - shown in both normal and compact mode -->
      <div class="article-meta flex items-center justify-between text-text-secondary tabular-nums">
        <span class="flex items-center gap-1.5 truncate flex-1 min-w-0 mr-2">
          <span class="article-source truncate font-normal" :title="article.feed_title">{{
            article.feed_title
          }}</span>
          <span
            v-if="article.author && article.author !== article.feed_title"
            class="article-author truncate"
            :title="article.author"
            >{{ article.author }}</span
          >
        </span>
        <div
          class="flex items-center gap-1 sm:gap-2 shrink-0 max-w-[80%] min-h-[14px] sm:min-h-[18px]"
        >
          <!-- Icons only shown in normal mode -->
          <template v-if="!compactMode">
            <PhClockCountdown
              v-if="article.is_read_later"
              :size="14"
              class="text-blue-500 sm:w-[18px] sm:h-[18px]"
              weight="fill"
            />
            <PhStar
              v-if="article.is_favorite"
              :size="14"
              class="text-yellow-500 sm:w-[18px] sm:h-[18px]"
              weight="fill"
            />
            <!-- FreshRSS indicator -->
            <img
              v-if="article.freshrss_item_id"
              src="/assets/plugin_icons/freshrss.svg"
              class="w-3.5 h-3.5 shrink-0 sm:w-4 sm:h-4"
              :title="t('setting.freshrss.syncedFeed')"
              alt="FreshRSS"
            />
            <!-- RSSHub indicator -->
            <img
              v-if="isRSSHubArticle"
              src="/assets/plugin_icons/rsshub.svg"
              class="w-3.5 h-3.5 shrink-0 sm:w-4 sm:h-4"
              :title="t('setting.rsshub.feed')"
              alt="RSSHub"
            />
          </template>
          <span class="truncate" :title="formatArticleDateTime(article.published_at)">{{
            formatDateWithI18n(article.published_at)
          }}</span>
        </div>
      </div>
    </div>
    <ContextMenuTrigger
      v-if="!selectionMode && !disabled"
      :subject="article.translated_title || article.title"
      @open="emit('contextmenu', $event)"
    />
  </div>
</template>

<style scoped>
@reference "../../style.css";
.article-card {
  @apply border-b border-border py-2 px-2 sm:p-3 cursor-pointer transition-colors flex gap-2 sm:gap-3 relative;
}

/* Compact mode: reduce padding */
.article-card.compact {
  @apply py-1 ps-3 pe-2;
}

.article-card.read h4 {
  @apply text-text-secondary font-normal;
}

.article-meta {
  font-size: calc(0.75rem * var(--ui-font-scale));
  line-height: 1.4;
}

.article-author {
  min-width: min(40%, 4em);
  max-width: 7.5rem;
}

.article-source {
  color: var(--ui-accent-text);
}

.article-card.read .article-source {
  color: var(--ui-muted);
}

.article-author::before {
  content: '·';
  margin-inline-end: 0.375rem;
}

.article-card.favorite {
  --article-mark: #ffbf18;
}

.article-card.read-later {
  --article-mark: var(--accent-color);
}

@media (width >= 768px) {
  .article-card:is(.favorite, .read-later):not(.selected, .active, :hover, .hidden) {
    background-image: linear-gradient(
      100deg,
      color-mix(in srgb, var(--article-mark) 3%, transparent),
      color-mix(in srgb, var(--article-mark) 10%, transparent)
    );
  }
}

.article-card.hidden {
  @apply opacity-60 bg-bg-secondary;
}

.article-card.hidden:hover {
  @apply opacity-80;
}

@media (hover: hover) {
  .article-card:hover {
    background-color: var(--ui-hover);
  }
}

.article-card:is(.active, .selected) {
  background-color: var(--ui-selected);
  background-image: linear-gradient(
    110deg,
    transparent 55%,
    color-mix(in srgb, var(--accent-color) 6%, transparent)
  );
}

.article-title,
.article-original-title {
  word-break: break-word;
  overflow-wrap: anywhere;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  display: -webkit-box;
  overflow: hidden;
}

.article-title.compact-title {
  -webkit-line-clamp: 1;
  font-size: calc(0.875rem * var(--ui-font-scale, 1)); /* 14px at the default scale */
}

.article-original-title {
  font-size: calc(0.75rem * var(--ui-font-scale));
  line-height: 1.35;
}

.original-title-inline {
  @apply ml-2 text-xs font-normal text-text-secondary;
}

.article-thumbnail,
.article-thumbnail-placeholder {
  border-radius: var(--ui-radius-control);
}

.article-thumbnail {
  @apply w-16 h-12 sm:w-20 sm:h-[60px] object-cover bg-bg-tertiary shrink-0;
  dynamic-range-limit: standard;
  /* Performance optimizations */
  contain: layout style paint;
  will-change: auto;
  opacity: 0;
  transition: opacity 0.2s ease-in-out;
}

/* Compact mode: smaller thumbnails */
.article-card.compact .article-thumbnail {
  @apply w-12 h-9 sm:w-14 sm:h-[42px];
}

.article-thumbnail.image-loaded {
  opacity: 1;
}

.article-thumbnail-placeholder {
  @apply w-16 h-12 sm:w-20 sm:h-[60px] shrink-0 overflow-hidden bg-bg-tertiary;
  /* Prevent layout shift and optimize rendering */
  contain: layout style;
  flex-shrink: 0;
}

/* Compact mode: smaller thumbnails */
.article-thumbnail-placeholder.compact-thumbnail {
  @apply w-12 h-9 sm:w-14 sm:h-[42px];
}

.article-thumbnail-loading {
  @apply w-full h-full bg-bg-tertiary animate-pulse;
  /* Minimal styling for loading state */
  contain: layout style;
}

/* Responsive optimizations for medium screens */
@media (max-width: 1400px) {
  /* Smaller thumbnails */
  .article-thumbnail,
  .article-thumbnail-placeholder {
    width: 56px !important;
    height: 42px !important;
  }

  .article-card:not(.compact)::after {
    content: '';
    position: absolute;
    inset: auto 1rem 0;
    height: 1px;
    background: var(--ui-line);
  }
  .article-card:not(.compact) .article-meta { color: var(--text-secondary); }
  .article-card:not(.compact) .article-title {
    font-size: calc(0.9375rem * var(--ui-font-scale));
  }

  .article-card:not(.compact) {
    padding-block: 0.5rem;
    padding-inline: 0.75rem;
    gap: 0.5rem;
  }
}
@media (width < 768px) {
  .article-card:is(.selected, .active) {
    background-image: none;
  }

  .article-card:not(.compact) :deep(.context-trigger) {
    position: absolute;
    inset: 0.125rem 0.25rem auto auto;
    margin: 0;
    color: var(--ui-muted);
  }
  .article-card:not(.compact):has(.context-trigger) .article-meta {
    padding-inline-end: 2rem;
  }
  .article-card:not(.compact) .article-copy {
    display: flex;
    flex-direction: column-reverse;
    gap: 0.375rem;
  }

  .article-card:not(.compact) .article-source {
    color: inherit;
  }

  .article-card:not(.compact, .read) .article-source {
    font-weight: 500;
  }

  .article-card:not(.compact, .read) .article-meta::before {
    content: '';
    flex: none;
    width: 0.375rem;
    height: 0.375rem;
    margin-inline-end: 0.375rem;
    border-radius: 50%;
    background: var(--accent-fill);
  }
  .article-card:not(.compact) {
    border-color: transparent;
    padding: 1rem;
    align-items: center;
  }

  .article-card:not(.compact) .article-title {
    font-size: calc(1rem * var(--ui-font-scale));
    line-height: 1.5;
    margin-bottom: 0;
  }
}
@media (width < 360px) {
  .article-meta .article-author { display: none; }
}
</style>
