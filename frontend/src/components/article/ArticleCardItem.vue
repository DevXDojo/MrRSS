<script setup lang="ts">
import ContextMenuTrigger from '@/components/common/ContextMenuTrigger.vue';
import { withShortcut } from '@/composables/ui/shortcutBindings';
import { ref, computed, onMounted, onBeforeUnmount } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhCheckSquare, PhEyeSlash, PhSquare, PhStar, PhClockCountdown } from '@phosphor-icons/vue';
import type { Article } from '@/types/models';
import { useArticleDateFormat } from '@/composables/article/useArticleDateFormat';
import { getProxiedMediaUrl, isMediaCacheEnabled } from '@/utils/mediaProxy';
import { useAppStore } from '@/stores/app';
import { useSettings } from '@/composables/core/useSettings';
import { imageCache } from '@/utils/imageCache';
import { formatArticleExcerpt } from '@/utils/articleExcerpt';

interface Props {
  article: Article;
  isActive: boolean;
  selectionMode?: boolean;
  selected?: boolean;
  showExcerpt?: boolean;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  click: [event: MouseEvent];
  contextmenu: [event: MouseEvent];
  observeElement: [element: Element | null];
}>();

const { t } = useI18n();
const store = useAppStore();
const { settings } = useSettings();
const rssExcerpt = computed(() =>
  props.showExcerpt
    ? formatArticleExcerpt(props.article.original_summary || '', props.article.title, 240)
    : ''
);
const hasTranslation = computed(
  () =>
    !settings.value.translation_skip_title &&
    props.article.translated_title &&
    props.article.translated_title !== props.article.title
);

// Check if article is from RSSHub feed - O(1) lookup using feedMap
const isRSSHubArticle = computed(() => {
  if (!props.article.feed_title) return false;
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
  return imageCache.getImageUrl(finalUrl);
});

const shouldShowImage = computed(() => {
  return props.article.image_url && !imageFailed.value;
});

// Track if image has failed to load
const imageFailed = ref(false);
const imageLoading = ref(true);
const imageInViewport = ref(false);
const imageContainerRef = ref<HTMLDivElement | null>(null);

// Shared intersection observer for lazy loading
let sharedObserver: IntersectionObserver | null = null;
const observerTargets = new WeakMap<Element, () => void>();

onMounted(() => {
  if ('IntersectionObserver' in window && imageContainerRef.value) {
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
        { rootMargin: '200px', threshold: 0 }
      );
    }

    const callback = () => {
      imageInViewport.value = true;
      if (sharedObserver && imageContainerRef.value) {
        sharedObserver.unobserve(imageContainerRef.value);
        observerTargets.delete(imageContainerRef.value);
      }
    };

    observerTargets.set(imageContainerRef.value, callback);
    sharedObserver.observe(imageContainerRef.value);
  } else {
    imageInViewport.value = true;
  }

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
  imageCache.markAsLoaded(target.src);
  imageLoading.value = false;
  imageFailed.value = false;
  target.style.opacity = '1';
}

function handleImageError(event: Event) {
  const target = event.target as HTMLImageElement;
  imageLoading.value = false;
  imageFailed.value = true;
  imageCache.handleLoadError(target.src);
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
      'article-card-item',
      article.is_hidden ? 'hidden-article' : '',
      isActive ? 'active' : '',
      shouldShowImage ? 'has-thumbnail' : 'no-thumbnail',
      selected ? 'selected' : '',
    ]"
    @click="emit('click', $event)"
    @contextmenu="emit('contextmenu', $event)"
  >
    <!-- Thumbnail area - only shown when image exists -->
    <div v-if="shouldShowImage" ref="imageContainerRef" class="card-thumbnail">
      <img
        v-if="imageInViewport && imageUrl"
        :src="imageUrl"
        :alt="article.title"
        class="thumbnail-image"
        :class="{ 'image-loaded': !imageLoading }"
        decoding="async"
        @load="handleImageLoad"
        @error="handleImageError"
      />
      <div v-if="imageLoading && imageInViewport" class="thumbnail-loading" />
    </div>

    <!-- Content area -->
    <div class="card-content">
      <!-- Title row with indicators on the right -->
      <div class="card-title-row">
        <span v-if="selectionMode" class="card-checkbox shrink-0 text-accent" aria-hidden="true">
          <PhCheckSquare v-if="selected" :size="20" weight="fill" />
          <PhSquare v-else :size="20" />
        </span>
        <div class="card-title-wrapper">
          <!-- Title -->
          <h4 class="card-title" :class="{ 'read-title': article.is_read }">
            <span v-if="hasTranslation">
              {{ article.translated_title }}
            </span>
            <span v-else>{{ article.title }}</span>
          </h4>
          <!-- Original title when translated -->
          <div
            v-if="hasTranslation"
            class="card-original-title"
          >
            {{ article.title }}
          </div>
        </div>
        <!-- Status indicators on the right -->
        <div class="card-indicators">
          <PhEyeSlash
            v-if="article.is_hidden"
            :size="14"
            class="text-text-secondary"
            :title="t('article.action.hideArticle')"
          />
          <PhClockCountdown
            v-if="article.is_read_later"
            :size="14"
            class="text-blue-500"
            weight="fill"
          />
          <PhStar v-if="article.is_favorite" :size="14" class="text-yellow-500" weight="fill" />
          <img
            v-if="article.freshrss_item_id"
            src="/assets/plugin_icons/freshrss.svg"
            class="w-3.5 h-3.5"
            :title="t('setting.freshrss.syncedFeed')"
            alt="FreshRSS"
          />
          <img
            v-if="isRSSHubArticle"
            src="/assets/plugin_icons/rsshub.svg"
            class="w-3.5 h-3.5"
            :title="t('setting.rsshub.feed')"
            alt="RSSHub"
          />
        </div>
        <ContextMenuTrigger
          v-if="!selectionMode"
          :subject="article.translated_title || article.title"
          @open="emit('contextmenu', $event)"
        />
      </div>

      <p v-if="rssExcerpt" class="card-excerpt">{{ rssExcerpt }}</p>

      <!-- Meta info -->
      <div class="card-meta">
        <span class="feed-name">{{ article.feed_title }}</span>
        <span class="publish-date" :title="formatArticleDateTime(article.published_at)">
          {{ formatDateWithI18n(article.published_at) }}
        </span>
      </div>
    </div>
  </div>
</template>

<style scoped>
@reference "../../style.css";
.article-card-item {
  @apply flex-1 bg-bg-primary border overflow-hidden cursor-pointer;
  border-color: var(--overlay-line);
  border-radius: var(--ui-radius-surface);
  transition:
    border-color var(--ui-transition-fast),
    box-shadow var(--ui-transition-fast);
  display: flex;
  flex-direction: column;
  position: relative;
}

.article-card-item:is(:hover, :focus-within) {
  border-color: var(--ui-hairline);
  box-shadow: var(--ui-shadow);
}

.article-card-item:not(.active):is(:hover, :focus-within) .card-title {
  color: var(--ui-accent-text);
}

.article-card-item.selected {
  border-color: var(--accent-color);
}

.article-card-item.hidden-article {
  @apply opacity-50;
}

/* Thumbnail area - fixed height */
.card-thumbnail {
  @apply w-full bg-bg-secondary relative overflow-hidden flex-shrink-0;
  aspect-ratio: 16 / 9;
  max-height: 11rem;
}

.thumbnail-image {
  @apply w-full h-full object-cover;
  dynamic-range-limit: standard;
  opacity: 0;
  transition: opacity var(--ui-transition-fast), transform 200ms ease-out;
}

.thumbnail-image.image-loaded {
  opacity: 1;
}

@media (hover: hover) and (prefers-reduced-motion: no-preference) {
  .article-card-item:hover .thumbnail-image {
    transform: scale(1.025);
  }
}

.thumbnail-loading {
  @apply w-full h-full bg-bg-tertiary animate-pulse;
}

/* Content area */
.card-content {
  @apply flex flex-col flex-1 min-h-0;
  padding: 1rem;
}

.card-title-row {
  @apply flex items-start gap-2 mb-1.5;
}

.card-excerpt {
  @apply line-clamp-2 text-sm leading-relaxed text-text-secondary;
  margin-bottom: 0.625rem;
  overflow-wrap: anywhere;
}

.no-thumbnail .card-excerpt {
  @apply line-clamp-4;
}

.card-title-wrapper {
  @apply flex-1 min-w-0;
}

.card-title {
  @apply text-base font-semibold text-text-primary leading-snug;
  font-size: calc(0.9375rem * var(--ui-font-scale));
  display: -webkit-box;
  -webkit-line-clamp: 3;
  line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
  word-break: break-word;
}

/* Allow more lines for cards without thumbnails */
.no-thumbnail .card-title {
  -webkit-line-clamp: 6;
  line-clamp: 6;
}

.card-title.read-title {
  @apply text-text-secondary font-normal;
}

.card-original-title {
  @apply text-xs text-text-secondary italic mt-0.5;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  word-break: break-word;
}

/* Allow more lines for original title in cards without thumbnails */
.no-thumbnail .card-original-title {
  -webkit-line-clamp: 6;
  line-clamp: 6;
}

.card-indicators {
  @apply flex items-center gap-1 shrink-0 mt-0.5;
}

.card-meta {
  @apply flex flex-wrap items-center justify-between text-xs text-text-secondary gap-x-2 gap-y-0.5;
  margin-top: auto;
  padding-top: 0.5rem;
}

.feed-name {
  @apply font-normal truncate flex-1;
  color: var(--ui-accent-text);
}

.publish-date {
  @apply whitespace-nowrap flex-shrink-0 tabular-nums;
}

/* Keep the menu at the trailing edge of touch cards, outside the main tap area. */
@media (width >= 768px) and (pointer: fine) and (hover: hover) {
  @container article-tile (min-width: 15rem) {
    .article-card-item.has-thumbnail {
      display: grid;
      grid-template-columns: minmax(0, 1fr) clamp(4rem, 28cqi, 6.5rem);
      align-items: start;
      gap: 0.75rem;
      padding: 0.875rem;
    }

    .has-thumbnail .card-thumbnail {
      grid-area: 1 / 2;
      aspect-ratio: 1;
      border: 0;
      border-radius: var(--ui-radius-control);
    }

    .has-thumbnail .card-content {
      grid-area: 1 / 1;
      align-self: stretch;
      min-width: 0;
      padding: 0;
    }

    .has-thumbnail .card-excerpt {
      -webkit-line-clamp: 3;
    }

    .has-thumbnail .card-meta .feed-name {
      flex-basis: 100%;
    }
  }
}
</style>
