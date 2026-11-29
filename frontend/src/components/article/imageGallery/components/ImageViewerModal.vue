<script setup lang="ts">
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue';
import { useI18n } from 'vue-i18n';
import { useArticleDateFormat } from '@/composables/article/useArticleDateFormat';
import {
  PhX,
  PhCopy,
  PhDownloadSimple,
  PhStar,
  PhMagnifyingGlassPlus,
  PhMagnifyingGlassMinus,
  PhArrowsOut,
  PhArrowsIn,
} from '@phosphor-icons/vue';
import type { Article } from '@/types/models';
import { useImageViewer } from '../composables/useImageViewer';
import { useViewerFullscreen } from '../composables/useViewerFullscreen';
import ThumbnailStrip from './ThumbnailStrip.vue';
import { getProxiedMediaUrl, isMediaCacheEnabled } from '@/utils/mediaProxy';
import { isYouTubeArticle, extractYouTubeVideoId } from '@/utils/youtube';
import { isBilibiliArticle } from '@/utils/bilibili';
import { isVideoArticle, safeVideoUrl } from '@/utils/video';

interface Props {
  article: Article | null;
  allImages: string[];
  currentImageIndex: number;
  showThumbnailStrip: boolean;
  articles: Article[];
}

const props = defineProps<Props>();

const emit = defineEmits<{
  close: [];
  navigate: [direction: 'prev' | 'next'];
  action: [action: string, data?: any];
  updateIndex: [index: number];
  toggleThumbnailStrip: [];
}>();

const { t } = useI18n();
const viewerElement = ref<HTMLElement | null>(null);
const fullscreen = useViewerFullscreen(viewerElement, () =>
  window.showToast(t('common.imageViewer.fullscreenFailed'), 'error')
);
defineExpose({ exitFullscreen: fullscreen.exitFullscreen });
const onVideoError = () => window.showToast(t('article.videoPlayer.videoLoadError'), 'error');
const { formatArticleDateTime } = useArticleDateFormat();

// Track media cache setting
const mediaCacheEnabled = ref(false);
const imageFailed = ref(false);

// Check if current article is a YouTube video
const isYouTube = computed(() => (props.article ? isYouTubeArticle(props.article) : false));

// Check if current article is a Bilibili video
const isBilibili = computed(() => (props.article ? isBilibiliArticle(props.article) : false));

// Check if current article is any video (YouTube or Bilibili)
const isVideo = computed(() => isVideoArticle(props.article));

// Get YouTube embed URL if applicable
const youtubeEmbedUrl = computed(() => {
  if (isYouTube.value && props.article?.video_url) {
    const videoId = extractYouTubeVideoId(props.article.video_url);
    if (videoId) {
      return `https://www.youtube.com/embed/${videoId}?autoplay=1`;
    }
  }
  return '';
});

// Get Bilibili video URL (already in embed format)
const bilibiliVideoUrl = computed(() => {
  if (isBilibili.value && props.article?.video_url) {
    return props.article.video_url;
  }
  return '';
});

// Check media cache setting on mount
onMounted(async () => {
  mediaCacheEnabled.value = await isMediaCacheEnabled();
});

// Local state for image index (managed separately for navigation)
const localImageIndex = ref(props.currentImageIndex);

// Sync with prop changes
watch(
  () => props.currentImageIndex,
  (newIndex) => {
    localImageIndex.value = newIndex;
  }
);

// Use image viewer composable
// Pass getter functions to ensure we always get the latest values
const viewer = useImageViewer(
  () => props.allImages,
  localImageIndex,
  () => props.articles,
  () => props.article
);

// Get current image URL
// Cover images (article.image_url) are always cached
// Other images (from article content) are cached only if global media cache is enabled
const currentImageUrl = computed(() => {
  let originalUrl: string;
  let isCoverImage: boolean;

  if (props.allImages.length > 0 && localImageIndex.value < props.allImages.length) {
    originalUrl = props.allImages[localImageIndex.value];
    // Check if this is the cover image
    isCoverImage = originalUrl === props.article?.image_url;
  } else {
    originalUrl = props.article?.image_url || '';
    isCoverImage = true;
  }

  // Cover images are always cached to ensure they display correctly
  if (isCoverImage) {
    return getProxiedMediaUrl(originalUrl, undefined, true);
  }

  // Non-cover images: only cache if global media cache is enabled
  if (mediaCacheEnabled.value) {
    return getProxiedMediaUrl(originalUrl, undefined, true);
  }

  // If cache is disabled for non-cover images, use original URL directly
  return originalUrl;
});
watch(currentImageUrl, () => { imageFailed.value = false; });

function showImageError() {
  viewer.handleImageError();
  imageFailed.value = true;
}

/**
 * Navigate to previous image (with cross-article support)
 */
async function previousImage(): void {
  if (!viewer.canNavigatePrevious.value) return;

  // Reset zoom and position when navigating
  viewer.resetView();

  if (localImageIndex.value > 0) {
    localImageIndex.value--;
    // Reset loading state
    viewer.currentImageLoading.value = true;
    emit('updateIndex', localImageIndex.value);
  } else {
    // At first image of current article, signal parent to navigate to previous article
    emit('navigate', 'prev');
  }
}

/**
 * Navigate to next image (with cross-article support)
 */
async function nextImage(): void {
  if (!viewer.canNavigateNext.value) return;

  // Reset zoom and position when navigating
  viewer.resetView();

  if (localImageIndex.value < props.allImages.length - 1) {
    localImageIndex.value++;
    // Reset loading state
    viewer.currentImageLoading.value = true;
    emit('updateIndex', localImageIndex.value);
  } else {
    // At last image of current article, signal parent to navigate to next article
    emit('navigate', 'next');
  }
}

/**
 * Handle thumbnail selection
 */
function handleThumbnailSelect(index: number): void {
  // Clicking the active thumbnail does not change the image src, so no new
  // load event would fire to clear a freshly enabled loading indicator.
  if (index === localImageIndex.value) return;
  localImageIndex.value = index;
  viewer.currentImageLoading.value = true;
  viewer.resetView();
  emit('updateIndex', index);
}

/**
 * Handle viewer action (copy, download, favorite, etc.)
 */
function handleViewerAction(action: string): void {
  emit('action', action, props.article);
  // Close any open context menu when clicking action buttons
  document.dispatchEvent(new MouseEvent('click', { bubbles: true }));
}

/**
 * Handle wheel navigation
 */
function handleWheel(e: WheelEvent): void {
  // Determine direction
  const isNavigatingForward = e.deltaY > 0 || e.deltaX > 0;
  const isNavigatingBackward = e.deltaY < 0 || e.deltaX < 0;

  // Check if navigation is possible
  if (isNavigatingForward && !viewer.canNavigateNext.value) return;
  if (isNavigatingBackward && !viewer.canNavigatePrevious.value) return;

  // Prevent default scrolling only if we can navigate
  e.preventDefault();

  // Navigate
  if (isNavigatingForward) {
    nextImage();
  } else if (isNavigatingBackward) {
    previousImage();
  }
}

// Listen for custom wheel navigation event from composable
const onWheelNavigate = ((e: CustomEvent) => {
  if (e.detail.direction === 'prev') {
    previousImage();
  } else if (e.detail.direction === 'next') {
    nextImage();
  }
}) as EventListener;
function onFullscreenKey(event: KeyboardEvent) {
  if (
    event.key.toLowerCase() !== 'f' ||
    event.ctrlKey ||
    event.metaKey ||
    event.altKey ||
    event.repeat
  )
    return;
  if (
    event.target instanceof Element &&
    event.target.closest('input, textarea, select, [contenteditable="true"]')
  )
    return;
  if (fullscreen.supported.value) {
    event.preventDefault();
    void fullscreen.toggle();
  }
}
onMounted(() => {
  window.addEventListener('image-wheel-navigate', onWheelNavigate);
  window.addEventListener('keydown', onFullscreenKey);
});
onBeforeUnmount(() => {
  window.removeEventListener('image-wheel-navigate', onWheelNavigate);
  window.removeEventListener('keydown', onFullscreenKey);
});
</script>

<template>
  <div
    ref="viewerElement"
    role="dialog"
    aria-modal="true"
    :aria-label="t('common.imageViewer.title')"
    class="overlay-viewer image-viewer-modal fixed inset-0 z-50 flex flex-col p-3 sm:p-4"
    data-image-viewer="true"
    @click="emit('close')"
  >
    <!-- Top bar: Close button, Image counter, Zoom controls, Action buttons -->
    <div class="mb-2 grid shrink-0 grid-cols-[minmax(0,1fr)_auto] items-start gap-1.5 sm:grid-cols-[1fr_auto_1fr]" @click.stop>
      <!-- Left: Image counter -->
      <div class="col-start-1 row-start-1 flex items-center gap-2">
        <div
          v-if="!isVideo && allImages.length > 1"
          class="px-2 py-1 text-center text-sm font-medium tabular-nums"
        >
          {{ localImageIndex + 1 }} / {{ allImages.length }}
        </div>
        <div
          v-else-if="isYouTube"
          class="px-2 py-1 rounded bg-red-600/80 text-white text-sm font-medium backdrop-blur-sm flex items-center gap-1"
        >
          YouTube
        </div>
        <div
          v-else-if="isBilibili"
          class="px-2 py-1 rounded bg-pink-600/80 text-white text-sm font-medium backdrop-blur-sm flex items-center gap-1"
        >
          Bilibili
        </div>
      </div>

      <!-- Center: Zoom controls and Action buttons -->
      <div class="overlay-viewer-chrome col-span-2 row-start-2 flex max-w-full flex-wrap items-center justify-center gap-1 justify-self-center p-1 sm:col-span-1 sm:col-start-2 sm:row-start-1">
        <button
          v-if="fullscreen.supported.value"
          class="viewer-toolbar-action"
          :disabled="fullscreen.pending.value"
          :title="
            t(
              fullscreen.isFullscreen.value
                ? 'common.imageViewer.exitFullscreen'
                : 'common.imageViewer.enterFullscreen'
            )
          "
          :aria-label="
            t(
              fullscreen.isFullscreen.value
                ? 'common.imageViewer.exitFullscreen'
                : 'common.imageViewer.enterFullscreen'
            )
          "
          :aria-pressed="fullscreen.isFullscreen.value"
          @click="fullscreen.toggle"
        >
          <PhArrowsIn v-if="fullscreen.isFullscreen.value" :size="20" />
          <PhArrowsOut v-else :size="20" />
        </button>
        <!-- Zoom controls (only for images) -->
        <template v-if="!isVideo">
          <button
            class="viewer-toolbar-action"
            :disabled="viewer.scale.value <= 0.5"
            :title="t('common.imageViewer.zoomOut')"
            @click="viewer.zoomOut"
          >
            <PhMagnifyingGlassMinus :size="20" />
          </button>
          <button
            class="viewer-toolbar-action min-w-[3.25rem] text-sm font-medium tabular-nums"
            :title="t('common.imageViewer.resetZoom')"
            @click="viewer.resetView"
          >
            {{ Math.round(viewer.scale.value * 100) }}%
          </button>
          <button
            class="viewer-toolbar-action"
            :disabled="viewer.scale.value >= 5"
            :title="t('common.imageViewer.zoomIn')"
            @click="viewer.zoomIn"
          >
            <PhMagnifyingGlassPlus :size="20" />
          </button>
        </template>

        <!-- Action buttons -->
        <button
          v-if="!isVideo"
          class="viewer-toolbar-action"
          :title="t('common.contextMenu.copyImage')"
          @click="handleViewerAction('copyImage')"
        >
          <PhCopy :size="20" />
        </button>
        <button
          v-if="!isVideo"
          class="viewer-toolbar-action"
          :title="t('common.contextMenu.downloadImage')"
          @click="handleViewerAction('downloadImage')"
        >
          <PhDownloadSimple :size="20" />
        </button>
        <button
          class="viewer-toolbar-action"
          :title="
            article?.is_favorite
              ? t('article.imageGallery.actionUnfavorite')
              : t('article.imageGallery.actionFavorite')
          "
          @click="handleViewerAction('toggleFavorite')"
        >
          <PhStar
            :size="20"
            :weight="article?.is_favorite ? 'fill' : 'regular'"
            :class="article?.is_favorite ? 'text-yellow-500' : 'text-white'"
          />
        </button>
      </div>

      <!-- Right: Close button -->
      <div class="col-start-2 row-start-1 justify-self-end sm:col-start-3">
        <button
          class="overlay-viewer-chrome viewer-toolbar-action"
          :aria-label="t('common.close')"
          @click="emit('close')"
        >
          <PhX :size="20" />
        </button>
      </div>
    </div>

    <!-- Navigation buttons (available for both images and videos) -->
    <template v-if="viewer.canNavigatePrevious.value">
      <button
        class="absolute top-[calc(50%-64px-8px)] left-4 -translate-y-1/2 w-12 h-12 rounded text-white text-4xl flex items-center justify-center transition-all duration-200 hover:scale-110 hover:bg-white/10 active:scale-95 z-10"
        style="
          text-shadow:
            0 1px 3px rgba(0, 0, 0, 0.8),
            0 1px 2px rgba(0, 0, 0, 0.6);
        "
        @click.stop="previousImage"
        :aria-label="t('common.imageViewer.previousImage')"
      >
        ‹
      </button>
    </template>
    <template v-if="viewer.canNavigateNext.value">
      <button
        class="absolute top-[calc(50%-64px-8px)] right-4 -translate-y-1/2 w-12 h-12 rounded text-white text-4xl flex items-center justify-center transition-all duration-200 hover:scale-110 hover:bg-white/10 active:scale-95 z-10"
        style="
          text-shadow:
            0 1px 3px rgba(0, 0, 0, 0.8),
            0 1px 2px rgba(0, 0, 0, 0.6);
        "
        @click.stop="nextImage"
        :aria-label="t('common.imageViewer.nextImage')"
      >
        ›
      </button>
    </template>

    <!-- Main image area -->
    <div class="flex-1 flex flex-col items-center justify-center min-h-0 relative" @click.stop>
      <!-- YouTube video player -->
      <div
        v-if="isYouTube && youtubeEmbedUrl"
        class="flex-1 flex items-center justify-center w-full min-h-0"
      >
        <div class="relative w-full h-full max-w-5xl max-h-[80vh]">
          <iframe
            :src="youtubeEmbedUrl"
            :title="article?.title || ''"
            class="w-full h-full border-none rounded-lg"
            allow="
              accelerometer;
              autoplay;
              clipboard-write;
              encrypted-media;
              gyroscope;
              picture-in-picture;
              web-share;
            "
            allowfullscreen
          />
        </div>
      </div>

      <!-- Bilibili video player -->
      <div
        v-else-if="isBilibili && bilibiliVideoUrl"
        class="flex-1 flex items-center justify-center w-full min-h-0"
      >
        <div class="relative w-full h-full max-w-5xl max-h-[80vh]">
          <iframe
            :src="bilibiliVideoUrl"
            :title="article?.title || ''"
            class="w-full h-full border-none rounded-lg"
            allow="
              accelerometer;
              autoplay;
              clipboard-write;
              encrypted-media;
              gyroscope;
              picture-in-picture;
              web-share;
            "
            allowfullscreen
            sandbox="allow-forms allow-scripts allow-same-origin allow-presentation"
          />
        </div>
      </div>

      <video
        v-else-if="isVideo"
        :key="article?.id"
        :src="safeVideoUrl(article?.video_url)"
        :aria-label="article?.title"
        class="w-full max-w-5xl max-h-[80vh] rounded-lg"
        controls
        playsinline
        preload="metadata"
        @error="onVideoError"
      />

      <!-- Image viewer -->
      <div
        v-else
        class="flex-1 flex items-center justify-center w-full min-h-0 overflow-hidden"
        :class="{
          'cursor-grab': !viewer.isDragging.value,
          'cursor-grabbing': viewer.isDragging.value,
        }"
        @wheel="handleWheel"
        @mousedown="viewer.startDrag"
        @mousemove="viewer.onDrag"
        @mouseup="viewer.stopDrag"
        @mouseleave="viewer.stopDrag"
      >
        <!-- Loading placeholder -->
        <div
          v-if="viewer.currentImageLoading.value"
          class="absolute inset-0 flex items-center justify-center z-10"
        >
          <div
            class="w-12 h-12 border-4 border-white/20 border-t-white rounded-full animate-spin"
          ></div>
        </div>

        <p v-if="imageFailed" role="status" class="px-12 text-center text-sm">
          {{ t('common.imageViewer.loadFailed') }}
        </p>
        <img
          v-else
          :src="currentImageUrl"
          :alt="article?.title || ''"
          class="max-w-full max-h-full object-contain select-none"
          :class="[
            viewer.isDragging.value ? '' : 'transition-transform duration-150',
            { 'opacity-0': viewer.currentImageLoading.value },
          ]"
          :style="viewer.imageStyle.value"
          @load="viewer.handleImageLoad"
          @error="showImageError"
          @dragstart.prevent
        />
      </div>

      <!-- Thumbnail strip (only show for images, not videos) -->
      <ThumbnailStrip
        v-if="!isVideo && !fullscreen.isFullscreen.value"
        :images="allImages"
        :current-index="localImageIndex"
        :show="showThumbnailStrip"
        :cover-image-u-r-l="article?.image_url"
        @select="handleThumbnailSelect"
        @toggle="emit('toggleThumbnailStrip')"
      />
    </div>

    <!-- Info bar -->
    <div
      v-if="!fullscreen.isFullscreen.value"
      class="overlay-viewer-chrome mt-2 shrink-0 px-3 py-3"
      @click.stop
    >
      <!-- Basic info -->
      <div class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between sm:gap-4">
        <div class="min-w-0">
          <h2 class="line-clamp-2 break-words text-base font-semibold">{{ article?.title }}</h2>
          <div class="mt-1 flex flex-wrap items-center gap-x-3 text-xs text-white/80">
            <span class="truncate">{{ article?.feed_title }}</span>
            <span class="shrink-0">{{ article?.published_at ? formatArticleDateTime(article.published_at) : '' }}</span>
          </div>
        </div>
        <div class="flex flex-wrap items-center gap-2 sm:shrink-0">
          <button
            v-if="!isVideo"
            type="button"
            class="overlay-button overlay-primary"
            @click="handleViewerAction('openArticleDetail')"
          >
            {{ t('article.action.viewArticle') }}
          </button>
          <button
            type="button"
            class="viewer-toolbar-action px-2 text-sm"
            @click="handleViewerAction('openOriginal')"
          >
            {{ t('article.action.viewOriginal') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.viewer-toolbar-action {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 2rem;
  padding: 0.25rem 0.375rem;
  border-radius: var(--ui-radius-control);
}

.viewer-toolbar-action:not(:disabled, :focus-visible):hover {
  background: var(--overlay-viewer-control);
}

.viewer-toolbar-action:disabled {
  opacity: 0.45;
}

.image-viewer-modal button:not(:disabled) {
  cursor: pointer;
}

/* Define keyframes for spinner animation */
@keyframes spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}
</style>
