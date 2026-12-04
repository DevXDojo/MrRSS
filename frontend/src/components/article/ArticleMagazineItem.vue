<script setup lang="ts">
import { withShortcut } from '@/composables/ui/shortcutBindings';
import { ref, computed, onMounted, onBeforeUnmount } from 'vue';
import { useI18n } from 'vue-i18n';
import {
  PhCheckSquare,
  PhEyeSlash,
  PhSquare,
  PhStar,
  PhClockCountdown,
} from '@phosphor-icons/vue';
import type { Article } from '@/types/models';
import FeedIcon from '../common/FeedIcon.vue';
import { useArticleDateFormat } from '@/composables/article/useArticleDateFormat';
import { useShowPreviewImages } from '@/composables/ui/useShowPreviewImages';
import { getProxiedMediaUrl, isMediaCacheEnabled } from '@/utils/mediaProxy';
import { useAppStore } from '@/stores/app';
import { useSettings } from '@/composables/core/useSettings';
import { imageCache } from '@/utils/imageCache';

interface Props {
  article: Article;
  isActive: boolean;
  selectionMode?: boolean;
  selected?: boolean;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  click: [];
  contextmenu: [event: MouseEvent];
  observeElement: [element: Element | null];
}>();

const { t } = useI18n();
const store = useAppStore();
const { settings } = useSettings();
const { showPreviewImages } = useShowPreviewImages();
const { formatArticleDate: formatDateWithI18n, formatArticleDateTime } = useArticleDateFormat();

const feed = computed(() => store.feedMap.get(props.article.feed_id));

const hasTranslation = computed(
  () =>
    !settings.value.translation_skip_title &&
    props.article.translated_title &&
    props.article.translated_title !== props.article.title
);

const isRSSHubArticle = computed(() => {
  return feed.value?.url.startsWith('rsshub://') || false;
});

function extractPlainExcerpt(raw?: string): string {
  if (!raw) return '';
  let text: string;
  if (typeof DOMParser !== 'undefined' && /<[a-z][\s\S]*>/i.test(raw)) {
    try {
      const doc = new DOMParser().parseFromString(raw, 'text/html');
      doc
        .querySelectorAll('script, style, noscript, figure, figcaption')
        .forEach((el) => el.remove());
      text = doc.body.textContent || '';
    } catch {
      text = raw.replace(/<[^>]+>/g, ' ');
    }
  } else {
    text = raw.replace(/<[^>]+>/g, ' ');
  }
  const normalized = text.replace(/\s+/g, ' ').trim();
  if (normalized.length <= 240) return normalized;
  return normalized.slice(0, 240).trimEnd() + '…';
}

const excerpt = computed(() => {
  const source = props.article.summary?.trim() || props.article.original_summary?.trim() || '';
  return extractPlainExcerpt(source);
});

const mediaCacheEnabled = ref(false);
const imageFailed = ref(false);
const imageLoading = ref(true);
const imageInViewport = ref(false);
const imageContainerRef = ref<HTMLDivElement | null>(null);

const imageUrl = computed(() => {
  if (!props.article.image_url) return '';
  const originalUrl = props.article.image_url;
  const finalUrl = mediaCacheEnabled.value
    ? getProxiedMediaUrl(originalUrl, props.article.url)
    : originalUrl;
  return imageCache.getImageUrl(finalUrl);
});

const shouldShowImage = computed(() => {
  return Boolean(showPreviewImages.value && props.article.image_url && !imageFailed.value);
});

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
        { rootMargin: '250px', threshold: 0 }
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
  <article
    :ref="(el) => emit('observeElement', el as Element | null)"
    :data-article-id="article.id"
    :title="
      selectionMode
        ? t(selected ? 'article.action.deselectArticle' : 'article.action.selectArticle')
        : withShortcut(t('article.action.openArticle'), 'openArticle')
    "
    :class="[
      'article-magazine-item',
      article.is_read ? 'read' : 'unread',
      isActive ? 'active' : '',
      selected ? 'selected' : '',
      shouldShowImage ? 'has-thumbnail' : 'no-thumbnail',
    ]"
    @click="emit('click')"
    @contextmenu="emit('contextmenu', $event)"
  >
    <span
      v-if="selectionMode"
      class="magazine-select-badge"
      aria-hidden="true"
    >
      <PhCheckSquare v-if="selected" :size="20" weight="fill" />
      <PhSquare v-else :size="20" />
    </span>

    <div v-if="shouldShowImage" ref="imageContainerRef" class="magazine-thumbnail">
      <img
        v-if="imageInViewport && imageUrl"
        :src="imageUrl"
        :alt="article.title"
        class="magazine-thumbnail-image"
        :class="{ 'image-loaded': !imageLoading }"
        decoding="async"
        @load="handleImageLoad"
        @error="handleImageError"
      />
      <div v-if="imageLoading && imageInViewport" class="magazine-thumbnail-loading" />
    </div>

    <div class="magazine-body">
      <div class="magazine-text">
        <h3 class="magazine-title" :class="{ 'read-title': article.is_read }">
          <span v-if="hasTranslation">{{ article.translated_title }}</span>
          <span v-else>{{ article.title }}</span>
        </h3>
        <div v-if="hasTranslation" class="magazine-original-title">
          {{ article.title }}
        </div>
        <p v-if="excerpt" class="magazine-excerpt">
          {{ excerpt }}
        </p>
      </div>

      <div class="magazine-meta">
        <div class="magazine-source">
          <FeedIcon v-if="feed" :feed="feed" :lazy="true" class="w-4 h-4 rounded-sm overflow-hidden" />
          <span class="magazine-feed-name">{{ article.feed_title }}</span>
          <span v-if="article.author" class="magazine-author">/ {{ article.author }}</span>
        </div>

        <div class="magazine-right-meta">
          <PhEyeSlash
            v-if="article.is_hidden"
            :size="14"
            class="text-text-secondary shrink-0"
            :title="t('article.action.hideArticle')"
          />
          <PhClockCountdown
            v-if="article.is_read_later"
            :size="14"
            class="text-blue-500 shrink-0"
            weight="fill"
          />
          <PhStar
            v-if="article.is_favorite"
            :size="14"
            class="text-yellow-500 shrink-0"
            weight="fill"
          />
          <img
            v-if="article.freshrss_item_id"
            src="/assets/plugin_icons/freshrss.svg"
            class="w-3.5 h-3.5 shrink-0 opacity-75"
            :title="t('setting.freshrss.syncedFeed')"
            alt="FreshRSS"
          />
          <img
            v-if="isRSSHubArticle"
            src="/assets/plugin_icons/rsshub.svg"
            class="w-3.5 h-3.5 shrink-0 opacity-75"
            :title="t('setting.rsshub.feed')"
            alt="RSSHub"
          />
          <span
            v-if="!article.is_read"
            class="magazine-unread-dot"
            aria-hidden="true"
          />
          <span class="magazine-date" :title="formatArticleDateTime(article.published_at)">
            {{ formatDateWithI18n(article.published_at) }}
          </span>
        </div>
      </div>
    </div>
  </article>
</template>

<style scoped>
@reference "../../style.css";

.article-magazine-item {
  @apply relative flex flex-row items-start gap-4 py-4 px-3.5 rounded-xl cursor-pointer transition-colors;
  border-bottom: 1px solid color-mix(in srgb, var(--color-border) 75%, transparent);
}

.article-magazine-item:hover {
  background-color: color-mix(in srgb, var(--color-bg-secondary) 65%, transparent);
}

.article-magazine-item.active,
.article-magazine-item.selected {
  background-color: color-mix(in srgb, var(--accent-color) 10%, transparent);
  box-shadow: inset 3px 0 0 0 var(--accent-color);
}

.magazine-select-badge {
  @apply absolute left-2 top-2 z-10 flex h-7 w-7 items-center justify-center rounded-md bg-bg-primary/90 text-accent shadow;
}

.magazine-thumbnail {
  @apply relative shrink-0 rounded-lg overflow-hidden bg-bg-secondary;
  width: 112px;
  height: 88px;
}

@container (min-width: 520px) {
  .article-magazine-item {
    gap: 1.25rem;
    padding: 1.25rem 1rem;
  }

  .magazine-thumbnail {
    width: 168px;
    height: 116px;
  }

  .magazine-title {
    font-size: 17px;
  }
}

.magazine-thumbnail-image {
  @apply w-full h-full object-cover opacity-0;
  transition: opacity 0.25s ease, transform 0.3s ease;
}

.magazine-thumbnail-image.image-loaded {
  @apply opacity-100;
}

.article-magazine-item:hover .magazine-thumbnail-image.image-loaded {
  transform: scale(1.02);
}

.magazine-thumbnail-loading {
  @apply absolute inset-0 bg-bg-tertiary animate-pulse;
}

.magazine-body {
  @apply flex-1 min-w-0 flex flex-col justify-between;
}

.article-magazine-item.has-thumbnail .magazine-body {
  min-height: 88px;
}

@container (min-width: 520px) {
  .article-magazine-item.has-thumbnail .magazine-body {
    min-height: 116px;
  }
}

.magazine-text {
  @apply flex flex-col;
}

.magazine-title {
  @apply m-0 text-[15.5px] font-semibold leading-[1.45] text-text-primary;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  word-break: break-word;
}

.magazine-title.read-title {
  @apply text-text-secondary font-medium;
}

.magazine-original-title {
  @apply mt-1 text-[12.5px] leading-snug text-text-secondary/80 line-clamp-1;
}

.magazine-excerpt {
  @apply mt-2 mb-0 text-[13.5px] leading-[1.65] text-text-secondary;
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
  word-break: break-word;
}

.article-magazine-item.read .magazine-excerpt {
  @apply opacity-75;
}

.magazine-meta {
  @apply mt-3 flex items-center justify-between gap-2.5 text-[12.5px] text-text-secondary;
}

.magazine-source {
  @apply flex items-center gap-2 min-w-0 flex-1;
}

.magazine-feed-name {
  @apply truncate font-medium text-text-secondary;
}

.magazine-author {
  @apply truncate text-text-secondary/75 hidden sm:inline;
}

.magazine-right-meta {
  @apply flex items-center gap-2 shrink-0;
}

.magazine-unread-dot {
  @apply w-2 h-2 rounded-full shrink-0;
  background-color: #f59e0b;
}

.magazine-date {
  @apply whitespace-nowrap text-text-secondary/85;
}
</style>
