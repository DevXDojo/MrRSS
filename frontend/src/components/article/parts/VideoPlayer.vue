<script setup lang="ts">
import { ref, computed, watch } from 'vue';
import { PhYoutubeLogo, PhArrowUpRight, PhPlay, PhPlayCircle } from '@phosphor-icons/vue';
import { useI18n } from 'vue-i18n';
import { isYouTubeUrl } from '@/utils/youtube';
import { getBilibiliEmbedUrl, isBilibiliUrl } from '@/utils/bilibili';
import { safeVideoUrl } from '@/utils/video';

interface Props {
  videoUrl: string;
  articleTitle: string;
}

const props = defineProps<Props>();

const { t } = useI18n();

const isYouTube = computed(() => isYouTubeUrl(props.videoUrl));
const isBilibili = computed(() => isBilibiliUrl(props.videoUrl));
const isLoading = ref(true);
const videoRequested = ref(false);
const videoSource = computed(() =>
  safeVideoUrl(isBilibili.value ? getBilibiliEmbedUrl(props.videoUrl) : props.videoUrl)
);
watch(videoSource, () => {
  isLoading.value = true;
  videoRequested.value = false;
});

// Get video platform name
const videoPlatform = computed(() => {
  if (isYouTube.value) return 'YouTube';
  if (isBilibili.value) return 'Bilibili';
  return '';
});

// Get video platform icon color
const iconColor = computed(() => {
  if (isYouTube.value) return 'text-red-600';
  if (isBilibili.value) return 'text-pink-600';
  return 'text-accent';
});

function onLoad() {
  isLoading.value = false;
}

function onError() {
  isLoading.value = false;
  window.showToast(t('article.videoPlayer.videoLoadError'), 'error');
}

// Open video in new tab
function openInNewTab() {
  if (isYouTube.value) {
    // Convert embed URL back to watch URL
    const watchURL = props.videoUrl.replace('/embed/', '/watch?v=');
    window.open(watchURL, '_blank');
  } else if (isBilibili.value) {
    // For Bilibili, the video_url is already the iframe URL
    // Extract BVID and open the watch page
    const bvidMatch = props.videoUrl.match(/bvid=([A-Za-z0-9]+)/);
    if (bvidMatch && bvidMatch[1]) {
      window.open(`https://www.bilibili.com/video/${bvidMatch[1]}`, '_blank');
    } else {
      // Fallback: open the video_url as-is
      window.open(props.videoUrl, '_blank');
    }
  } else {
    if (videoSource.value) window.open(videoSource.value, '_blank', 'noopener,noreferrer');
  }
}
</script>

<template>
  <div class="overflow-hidden" @keydown.enter.stop @keydown.space.stop>
    <div class="relative aspect-video w-full bg-bg-tertiary">
      <button
        v-if="videoSource && isBilibili && !videoRequested"
        type="button"
        class="group absolute inset-0 bg-[radial-gradient(ellipse_at_center,color-mix(in_srgb,var(--accent-fill)_30%,#202531),#101318)] flex w-full cursor-pointer flex-col items-center justify-center gap-2.5 text-sm font-medium text-white focus-visible:-outline-offset-4"
        @click="videoRequested = true"
      >
        <span
          class="grid size-11 place-items-center rounded-full bg-white ring-4 ring-white/15 group-hover:ring-white/25 text-[var(--accent-fill)] transition-colors group-hover:bg-[var(--accent-fill)] group-hover:text-white"
        >
          <PhPlay :size="19" weight="fill" class="ms-0.5" aria-hidden="true" />
        </span>
        {{ t('article.videoPlayer.loadVideo') }}
      </button>
      <iframe
        v-else-if="videoSource && (isYouTube || isBilibili)"
        :key="videoSource"
        :src="videoSource"
        :title="articleTitle"
        class="absolute top-0 left-0 w-full h-full border-none"
        :allow="
          isBilibili
            ? `autoplay 'none'; picture-in-picture`
            : 'accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share'
        "
        allowfullscreen
        @load="onLoad"
        @error="onError"
        :sandbox="
          isBilibili ? 'allow-forms allow-scripts allow-same-origin allow-presentation' : undefined
        "
      />
      <video
        v-else-if="videoSource"
        :key="videoSource"
        :src="videoSource"
        :aria-label="articleTitle"
        class="absolute inset-0 h-full w-full bg-black"
        controls
        playsinline
        preload="metadata"
        @loadedmetadata="onLoad"
        @error="onError"
      />

      <!-- Loading indicator -->
      <div
        v-if="isLoading && videoSource && (!isBilibili || videoRequested)"
        class="pointer-events-none absolute inset-0 flex items-center justify-center bg-bg-tertiary"
      >
        <div
          class="animate-spin rounded-full h-12 w-12 border-4 border-accent border-t-transparent"
        ></div>
      </div>
    </div>

    <div class="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 border-t border-border px-3 py-1.5 @lg:px-4">
      <div class="flex items-center gap-2 text-sm font-medium text-text-primary">
        <PhYoutubeLogo v-if="isYouTube" :size="17" class="shrink-0" :class="iconColor" aria-hidden="true" />
        <PhPlayCircle v-else :size="17" class="shrink-0" :class="iconColor" aria-hidden="true" />
        {{
          videoPlatform
            ? t('article.videoPlayer.videoPlayer', { platform: videoPlatform })
            : t('article.videoPlayer.genericPlatform')
        }}
      </div>
      <button
        type="button"
        class="toolbar-button h-7 w-auto gap-1.5 px-2 text-xs text-accent"
        @click="openInNewTab"
      >
        {{
          videoPlatform
            ? t('article.videoPlayer.openInPlatform', { platform: videoPlatform })
            : t('article.action.openInBrowser')
        }}
        <PhArrowUpRight :size="14" class="shrink-0" aria-hidden="true" />
      </button>
    </div>
  </div>
</template>
