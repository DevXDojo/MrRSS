<script setup lang="ts">
import ContextMenuTrigger from '@/components/common/ContextMenuTrigger.vue';
import { useArticleDateFormat } from '@/composables/article/useArticleDateFormat';
import { PhImage, PhStar, PhPlay } from '@phosphor-icons/vue';
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import type { Article } from '@/types/models';
import { getProxiedMediaUrl } from '@/utils/mediaProxy';
import { isYouTubeArticle, extractYouTubeVideoId, getYouTubeThumbnailUrl } from '@/utils/youtube';
import { isBilibiliArticle } from '@/utils/bilibili';
import { isVideoArticle } from '@/utils/video';

interface Props {
  article: Article;
  imageSize?: { width: number; height: number };
  imageCount: number;
  showTextOverlay: boolean;
}

const props = defineProps<Props>();
const { t } = useI18n();

const emit = defineEmits<{
  imageSize: [width: number, height: number];
  click: [];
  favorite: [event: Event];
  contextMenu: [event: MouseEvent];
}>();

/**
 * Check if this article has a YouTube video
 */
const isYouTube = computed(() => isYouTubeArticle(props.article));

/**
 * Check if this article has a Bilibili video
 */
const isBilibili = computed(() => isBilibiliArticle(props.article));

/**
 * Check if this article has any video (YouTube or Bilibili)
 */
const isVideo = computed(() => isVideoArticle(props.article));

/**
 * Get platform badge icon path
 */
const platformBadge = computed(() => {
  if (isYouTube.value) {
    return {
      label: 'YouTube',
      iconPath: '/assets/video_icons/youtube.svg',
    };
  }
  if (isBilibili.value) {
    return {
      label: 'Bilibili',
      iconPath: '/assets/video_icons/bilibili.svg',
    };
  }
  return null;
});

/**
 * Get the display URL (image, YouTube thumbnail, or Bilibili thumbnail)
 */
const displayUrl = computed(() => {
  if (isYouTube.value && props.article.video_url) {
    const videoId = extractYouTubeVideoId(props.article.video_url);
    if (videoId) {
      return getYouTubeThumbnailUrl(videoId, 'high');
    }
  }
  // For Bilibili, use the article's image_url which contains the thumbnail from RSS
  if (isBilibili.value && props.article.image_url) {
    return getProxiedMediaUrl(props.article.image_url, undefined, true);
  }
  // Use proxy with force_cache=true for cover images
  return getProxiedMediaUrl(props.article.image_url || '', undefined, true);
});

/**
 * Handle favorite button click
 * Emits the favorite event and closes any open context menu
 */
function handleFavoriteClick(event: Event): void {
  emit('favorite', event);
  // Close any open context menu by dispatching a click event to document
  // The ContextMenu component's handleClickOutside will catch this
  document.dispatchEvent(new MouseEvent('click', { bubbles: true }));
}

const { formatArticleDate: formatDate, formatArticleDateTime } = useArticleDateFormat();
</script>

<template>
  <div
    class="relative cursor-pointer group min-w-0"
    :data-gallery-article="article.id"
    @click="emit('click')"
    @contextmenu="emit('contextMenu', $event)"
  >
    <div class="relative overflow-hidden rounded-sm bg-bg-secondary">
      <img
        :src="displayUrl"
        :alt="article.title"
        :width="imageSize?.width || 4"
        :height="imageSize?.height || 3"
        class="w-full h-auto block relative z-0"
        loading="lazy"
        @load="
          (event) => {
            const image = event.target as HTMLImageElement;
            emit('imageSize', image.naturalWidth, image.naturalHeight);
          }
        "
      />

      <span
        v-if="!showTextOverlay && !article.is_read"
        class="gallery-unread absolute start-2 top-2 ring-2 ring-white shadow-md"
        data-testid="gallery-unread-badge"
        :title="t('article.table.unread')"
      >
        <span class="sr-only">{{ t('article.table.unread') }}</span>
      </span>

      <div
        v-if="isVideo || (!showTextOverlay && imageCount > 1)"
        class="absolute bottom-2 start-2 flex h-6 items-center gap-1 rounded-sm bg-black/55 px-1.5 text-xs text-white"
        :class="{ 'group-hover:opacity-0 group-focus-within:opacity-0': !showTextOverlay }"
      >
        <PhPlay v-if="isVideo" :size="13" weight="fill" aria-hidden="true" />
        <template v-else>
          <PhImage :size="14" />
          <span class="tabular-nums">{{ imageCount }}</span>
        </template>
      </div>

      <!-- Favorite button -->
      <ContextMenuTrigger
        class="gallery-menu"
        :subject="article.title"
        @open="emit('contextMenu', $event)"
      />
      <button
        class="gallery-star absolute top-2 right-2 opacity-0 group-hover:opacity-100 focus-visible:opacity-100 transition-opacity duration-200 bg-black/50 rounded-full p-1.5 hover:bg-black/70 z-10 pointer-events-auto"
        :aria-label="t('article.action.toggleFavoriteStatus')"
        :aria-pressed="article.is_favorite"
        @click.stop="handleFavoriteClick($event)"
      >
        <PhStar
          :size="20"
          :weight="article.is_favorite ? 'fill' : 'regular'"
          :class="article.is_favorite ? 'text-yellow-500' : 'text-white'"
        />
      </button>
    </div>

    <div
      class="gallery-caption"
      :class="
        showTextOverlay
          ? 'py-2 text-text-primary'
          : 'absolute inset-x-0 bottom-0 bg-linear-to-t from-black/90 via-black/55 to-transparent px-3 pt-7 pb-2 text-white opacity-0 group-hover:opacity-100 group-focus-within:opacity-100 motion-safe:transition-opacity'
      "
    >
      <div class="mb-1 flex items-start gap-1.5">
        <span
          v-if="showTextOverlay && !article.is_read"
          class="gallery-unread mt-1.5"
          data-testid="gallery-unread-badge"
          :title="t('article.table.unread')"
        >
          <span class="sr-only">{{ t('article.table.unread') }}</span>
        </span>
        <p class="min-w-0 flex-1 line-clamp-2 text-sm font-medium">{{ article.title }}</p>
        <span
          v-if="imageCount > 1 && !isVideo"
          class="inline-flex shrink-0 items-center gap-1 text-xs leading-5 tabular-nums"
          :class="showTextOverlay ? 'text-text-secondary' : 'text-white/90'"
        >
          <PhImage :size="14" />{{ imageCount }}
        </span>
      </div>
      <div
        class="flex items-center gap-1.5 text-xs"
        :class="showTextOverlay ? 'text-text-secondary' : 'text-white/90'"
      >
        <img
          v-if="platformBadge"
          :src="platformBadge.iconPath"
          class="size-3.5 shrink-0"
          :title="platformBadge.label"
          :alt="platformBadge.label"
        />
        <span class="min-w-0 flex-1 truncate" :title="article.feed_title">{{
          article.feed_title
        }}</span>
        <time
          class="shrink-0 tabular-nums"
          :datetime="article.published_at"
          :title="formatArticleDateTime(article.published_at)"
          >{{ formatDate(article.published_at) }}</time
        >
      </div>
    </div>
  </div>
</template>

<style scoped>
@media (width < 768px), (pointer: coarse), (hover: none) {
  .gallery-star {
    display: none;
  }

  .gallery-menu.context-trigger {
    position: absolute;
    top: 4px;
    right: 4px;
    z-index: 10;
    margin: 0;
    color: white;
    background: rgb(0 0 0 / 55%);
  }
}
.gallery-unread {
  width: 0.4375rem;
  height: 0.4375rem;
  flex: none;
  border-radius: 50%;
  background: var(--accent-color);
}
</style>
