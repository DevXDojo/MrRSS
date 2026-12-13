<script setup lang="ts">
import { ref, watch, nextTick, onMounted, useId } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhCaretDown, PhCaretUp } from '@phosphor-icons/vue';
import { getProxiedMediaUrl, isMediaCacheEnabled } from '@/utils/mediaProxy';

interface Props {
  images: string[];
  currentIndex: number;
  show: boolean;
  coverImageURL?: string; // Optional: URL of the cover image (always cached)
}

const props = defineProps<Props>();

const emit = defineEmits<{
  select: [index: number];
  toggle: [];
}>();

const { t } = useI18n();
const stripId = useId();

// Track media cache setting
const mediaCacheEnabled = ref(false);

// Check media cache setting on mount
onMounted(async () => {
  mediaCacheEnabled.value = await isMediaCacheEnabled();
});

const thumbnailStripRef = ref<HTMLElement | null>(null);
const thumbnailStripWidth = ref(0);

// Update thumbnail strip width when the ref is available
watch(
  () => thumbnailStripRef.value,
  () => {
    if (thumbnailStripRef.value) {
      thumbnailStripWidth.value = thumbnailStripRef.value.offsetWidth;
    }
  }
);

// Watch for images changes and update thumbnail strip width
watch(
  () => props.images,
  async () => {
    await nextTick();
    if (thumbnailStripRef.value) {
      thumbnailStripWidth.value = thumbnailStripRef.value.offsetWidth;
    }
  }
);

// Watch for currentIndex changes and auto-scroll to keep current thumbnail visible
watch(
  () => props.currentIndex,
  async (newIndex) => {
    await nextTick();
    if (!thumbnailStripRef.value || newIndex < 0) return;

    // Each thumbnail is 64px (w-16) + 8px (gap-2) = 72px
    const thumbnailWidth = 72;
    const containerWidth = thumbnailStripRef.value.offsetWidth;
    const scrollLeft = thumbnailStripRef.value.scrollLeft;

    // Calculate thumbnail position
    const thumbnailLeft = newIndex * thumbnailWidth;
    const thumbnailRight = thumbnailLeft + thumbnailWidth;

    // Scroll into view if needed
    if (thumbnailLeft < scrollLeft) {
      // Thumbnail is to the left of viewport, scroll to show it
      thumbnailStripRef.value.scrollTo({
        left: thumbnailLeft,
        behavior: 'smooth',
      });
    } else if (thumbnailRight > scrollLeft + containerWidth) {
      // Thumbnail is to the right of viewport, scroll to show it
      thumbnailStripRef.value.scrollTo({
        left: thumbnailRight - containerWidth,
        behavior: 'smooth',
      });
    }
  }
);

/**
 * Check if thumbnails should be centered (when they don't fill the container)
 */
const shouldCenterThumbnails = () => {
  if (props.images.length === 0) return false;
  // Each thumbnail is 64px (w-16) + 8px (gap-2) = 72px
  const thumbnailWidth = 72;
  const totalThumbnailsWidth = props.images.length * thumbnailWidth;
  return totalThumbnailsWidth < thumbnailStripWidth.value;
};

/**
 * Handle mouse wheel on thumbnail strip for horizontal scrolling
 */
function handleThumbnailWheel(e: WheelEvent): void {
  if (!thumbnailStripRef.value) return;

  // Prevent vertical scrolling
  e.preventDefault();

  // Scroll horizontally with smooth behavior
  thumbnailStripRef.value.scrollBy({
    left: e.deltaY,
    behavior: 'smooth',
  });
}

/**
 * Handle thumbnail selection
 */
function selectThumbnail(index: number): void {
  emit('select', index);
}

/**
 * Get proxied URL for a thumbnail
 * Cover images are always cached
 * Other images are cached only if global media cache is enabled
 */
function getProxiedUrl(url: string): string {
  // Check if this is the cover image
  const isCoverImage = props.coverImageURL && url === props.coverImageURL;

  // Cover images are always cached to ensure they display correctly
  if (isCoverImage) {
    return getProxiedMediaUrl(url, undefined, true);
  }

  // Non-cover images: only cache if global media cache is enabled
  if (mediaCacheEnabled.value) {
    return getProxiedMediaUrl(url, undefined, true);
  }

  // If cache is disabled for non-cover images, use original URL directly
  return url;
}
</script>

<template>
  <!-- Thumbnail strip (only shown when there are multiple images) -->
  <div v-if="images.length > 1" class="w-full shrink-0" @click.stop>
    <button
      type="button"
      class="filmstrip-toggle mx-auto flex min-h-9 items-center gap-2 px-3 text-xs font-semibold"
      :aria-expanded="show"
      :aria-controls="show ? stripId : undefined"
      @click="emit('toggle')"
    >
      {{ t('common.imageViewer.thumbnails') }}
      <span class="font-normal tabular-nums opacity-70">{{ images.length }}</span>
      <PhCaretDown v-if="show" :size="13" aria-hidden="true" />
      <PhCaretUp v-else :size="13" aria-hidden="true" />
    </button>

      <div v-if="show" :id="stripId" class="w-full px-2" @click.stop>
        <div
          ref="thumbnailStripRef"
          class="flex gap-2 overflow-x-auto p-2 scrollbar-hide scroll-smooth motion-reduce:scroll-auto"
          :class="shouldCenterThumbnails() ? 'justify-center' : 'justify-start'"
          @wheel="handleThumbnailWheel"
        >
          <button
            v-for="(image, index) in images"
            :key="index"
            type="button"
            class="filmstrip-thumbnail relative shrink-0 size-16 overflow-hidden border transition-[opacity,border-color]"
            :aria-current="index === currentIndex ? 'true' : undefined"
            :class="
              index === currentIndex
                ? 'border-white'
                : 'border-transparent opacity-65 hover:opacity-100 focus-visible:opacity-100'
            "
            @click="selectThumbnail(index)"
          >
            <img
              :src="getProxiedUrl(image)"
              :alt="`${t('common.text.image')} ${index + 1}`"
              class="w-full h-full object-cover"
              loading="lazy"
            />
          </button>
        </div>
      </div>
  </div>
</template>

<style scoped>
.filmstrip-toggle,
.filmstrip-thumbnail {
  border-radius: 2px;
}

.filmstrip-thumbnail[aria-current]::after {
  content: '';
  position: absolute;
  bottom: 3px;
  inset-inline: 32%;
  height: 3px;
  border-radius: 2px;
  background: white;
  box-shadow: 0 1px 3px rgb(0 0 0 / 60%);
  pointer-events: none;
}

.filmstrip-toggle:hover {
  background: var(--overlay-viewer-control);
}

.filmstrip-thumbnail[aria-current] {
  outline: 2px solid currentColor;
  outline-offset: 2px;
}

/* Hide scrollbar but keep functionality */
.scrollbar-hide {
  -ms-overflow-style: none; /* IE and Edge */
  scrollbar-width: none; /* Firefox */
}

.scrollbar-hide::-webkit-scrollbar {
  display: none; /* Chrome, Safari and Opera */
}
</style>
