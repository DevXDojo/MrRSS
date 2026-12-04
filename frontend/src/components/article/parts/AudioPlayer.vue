<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue';
import {
  PhMusicNotes,
  PhSpeakerHigh,
  PhPlay,
  PhPause,
  PhSpinner,
  PhArrowCounterClockwise,
  PhArrowClockwise,
  PhDownloadSimple,
  PhHeadphones,
} from '@phosphor-icons/vue';
import { useI18n } from 'vue-i18n';

interface Props {
  audioUrl: string;
  articleTitle: string;
  coverUrl?: string;
  sourceTitle?: string;
}

const props = defineProps<Props>();

const { t } = useI18n();
const coverFailed = ref(false);
const sourceMark = computed(() => Array.from(props.sourceTitle?.trim() || '')[0]);
watch(
  () => props.coverUrl,
  () => { coverFailed.value = false; }
);

const audioRef = ref<HTMLAudioElement | null>(null);
const isPlaying = ref(false);
const currentTime = ref(0);
const duration = ref(0);
const buffered = ref(0); // Buffered progress
const isLoading = ref(false); // Loading state
const hasLoadedMetadata = ref(false); // Metadata loaded state

// Local audio controls (not global settings)
const playbackSpeed = ref(1.0);
const volume = ref(1.0);

// Load metadata on mount to display duration immediately
onMounted(() => {
  if (audioRef.value) {
    // Load metadata to get duration without starting playback
    audioRef.value.load();
  }
});

// Speed options
const speedOptions = [0.5, 0.75, 1.0, 1.25, 1.5, 1.75, 2.0];
const currentSpeedIndex = ref(2); // Default to 1.0 (index 2)

// Show loading state
let loadingTimeout: number | null = null;
function showLoading() {
  if (loadingTimeout !== null) {
    clearTimeout(loadingTimeout);
  }
  // Show loading after a short delay to avoid flickering
  loadingTimeout = window.setTimeout(() => {
    isLoading.value = true;
  }, 200);
}

function hideLoading() {
  if (loadingTimeout !== null) {
    clearTimeout(loadingTimeout);
    loadingTimeout = null;
  }
  isLoading.value = false;
}

// Format time in MM:SS format
function formatTime(seconds: number): string {
  if (!isFinite(seconds)) return '0:00';
  const mins = Math.floor(seconds / 60);
  const secs = Math.floor(seconds % 60);
  return `${mins}:${secs.toString().padStart(2, '0')}`;
}

// Toggle play/pause
async function togglePlay() {
  if (!audioRef.value) return;

  if (isPlaying.value) {
    audioRef.value.pause();
  } else {
    // Show loading state immediately when trying to play
    showLoading();
    try {
      await audioRef.value.play();
    } catch (err) {
      console.error('[AudioPlayer] Failed to play audio:', err);
      hideLoading();
      window.showToast(t('article.audioPlayer.audioPlaybackError'), 'error');
    }
  }
}

// Handle audio events
function onPlay() {
  isPlaying.value = true;
  // Don't hide loading immediately, wait for actual audio playback
}

function onPause() {
  isPlaying.value = false;
  hideLoading();
}

function onTimeUpdate() {
  if (!audioRef.value) return;
  currentTime.value = audioRef.value.currentTime;
  updateBufferedProgress();
  // Hide loading when we're actually playing and making progress
  if (isLoading.value && isPlaying.value && currentTime.value > 0) {
    hideLoading();
  }
}

function onLoadedMetadata() {
  if (!audioRef.value) return;
  duration.value = audioRef.value.duration;
  hasLoadedMetadata.value = true;
  updateBufferedProgress();
}

function onEnded() {
  isPlaying.value = false;
  currentTime.value = 0;
  hideLoading();
}

function onWaiting() {
  // Browser is buffering data, show loading if we're playing
  if (isPlaying.value) {
    showLoading();
  }
}

function onCanPlay() {
  // Audio has enough data to start playing
  hasLoadedMetadata.value = true;
  // Always hide loading when audio can play
  // This ensures loading state is cleared once data is ready
  hideLoading();
}

// Handle when audio actually starts playing (fired when playback resumes)
function onPlaying() {
  hideLoading();
}

// Handle seeking start
function onSeeking() {
  // When user seeks, check if we need to show loading
  // Only show loading if we're currently playing
  if (audioRef.value && isPlaying.value) {
    const currentTime = audioRef.value.currentTime;
    const buffered = audioRef.value.buffered;
    let isBuffered = false;

    if (buffered.length > 0) {
      for (let i = 0; i < buffered.length; i++) {
        const start = buffered.start(i);
        const end = buffered.end(i);
        if (currentTime >= start && currentTime <= end) {
          isBuffered = true;
          break;
        }
      }
    }

    if (!isBuffered) {
      showLoading();
    }
  }
}

// Handle seek complete
function onSeeked() {
  // Seek is complete, hide loading if we're not playing
  // The canplay event will hide it when ready to play
  updateBufferedProgress();
  if (!isPlaying.value) {
    hideLoading();
  }
}

// Update buffered progress
function updateBufferedProgress() {
  if (!audioRef.value || !duration.value) {
    buffered.value = 0;
    return;
  }

  try {
    const audioBuffered = audioRef.value.buffered;
    if (audioBuffered && audioBuffered.length > 0) {
      const bufferedEnd = audioBuffered.end(audioBuffered.length - 1);
      buffered.value = (bufferedEnd / duration.value) * 100;
    } else {
      buffered.value = 0;
    }
  } catch {
    // If accessing buffered fails, just set to 0
    buffered.value = 0;
  }
}

// Watch for time updates to update buffer
watch(currentTime, () => {
  updateBufferedProgress();
});

// Handle dragging on progress bar
const isDragging = ref(false);
let progressBarRect: DOMRect | null = null;

function onProgressMouseDown(event: MouseEvent) {
  if (!audioRef.value) return;
  const progressBar = event.currentTarget as HTMLElement;
  isDragging.value = true;
  progressBarRect = progressBar.getBoundingClientRect();

  // Seek to initial position
  const newTime = calculateSeekPosition(event);
  seekToTime(newTime);

  const handleMouseMove = (e: MouseEvent) => {
    if (isDragging.value && progressBarRect) {
      const seekTime = calculateSeekPosition(e);
      seekToTime(seekTime);
    }
  };

  const handleMouseUp = () => {
    isDragging.value = false;
    progressBarRect = null;
    document.removeEventListener('mousemove', handleMouseMove);
    document.removeEventListener('mouseup', handleMouseUp);
  };

  document.addEventListener('mousemove', handleMouseMove);
  document.addEventListener('mouseup', handleMouseUp);
}

// Calculate seek time from mouse event
function calculateSeekPosition(event: MouseEvent): number {
  if (!progressBarRect || !duration.value) return 0;
  const clickX = event.clientX - progressBarRect.left;
  const percentage = Math.max(0, Math.min(1, clickX / progressBarRect.width));
  return percentage * duration.value;
}

// Seek to specific time and handle loading state
function seekToTime(newTime: number) {
  if (!audioRef.value) return;

  // Show loading state if seeking to unbuffered region
  const buffered = audioRef.value.buffered;
  let isBuffered = false;
  if (buffered.length > 0) {
    for (let i = 0; i < buffered.length; i++) {
      const start = buffered.start(i);
      const end = buffered.end(i);
      if (newTime >= start && newTime <= end) {
        isBuffered = true;
        break;
      }
    }
  }

  // If seeking to unbuffered region, show loading state
  if (!isBuffered && isPlaying.value) {
    showLoading();
  }

  audioRef.value.currentTime = newTime;
}

// Computed progress percentage
const progressPercentage = computed(() => {
  if (!duration.value) return 0;
  return (currentTime.value / duration.value) * 100;
});

// Change playback speed
function cycleSpeed() {
  currentSpeedIndex.value = (currentSpeedIndex.value + 1) % speedOptions.length;
  playbackSpeed.value = speedOptions[currentSpeedIndex.value];
  if (audioRef.value) {
    audioRef.value.playbackRate = playbackSpeed.value;
  }
}

// Change volume
function onVolumeChange(event: Event) {
  const target = event.target as HTMLInputElement;
  volume.value = parseFloat(target.value);
  if (audioRef.value) {
    audioRef.value.volume = volume.value;
  }
}

// Skip backward 10 seconds
function skipBackward() {
  if (!audioRef.value) return;
  audioRef.value.currentTime = Math.max(0, audioRef.value.currentTime - 10);
}

// Skip forward 10 seconds
function skipForward() {
  if (!audioRef.value) return;
  audioRef.value.currentTime = Math.min(duration.value, audioRef.value.currentTime + 10);
}

// Extract filename from audio URL
const downloadFilename = computed(() => {
  try {
    const url = new URL(props.audioUrl);
    const pathname = url.pathname;
    const filename = pathname.substring(pathname.lastIndexOf('/') + 1);
    // If filename has no extension or is empty, use article title with .mp3
    if (!filename || !filename.includes('.')) {
      return `${props.articleTitle}.mp3`;
    }
    return filename;
  } catch {
    // Fallback if URL parsing fails
    return `${props.articleTitle}.mp3`;
  }
});
</script>

<template>
  <div
    class="audio-player grid items-center gap-2.5 rounded-lg border border-border bg-bg-secondary p-2.5 @lg:gap-3.5"
    @keydown.enter.stop
    @keydown.space.stop
  >
    <audio
      ref="audioRef"
      :src="audioUrl"
      preload="metadata"
      hidden
      @play="onPlay"
      @pause="onPause"
      @playing="onPlaying"
      @seeking="onSeeking"
      @seeked="onSeeked"
      @timeupdate="onTimeUpdate"
      @loadedmetadata="onLoadedMetadata"
      @ended="onEnded"
      @waiting="onWaiting"
      @canplay="onCanPlay"
      @progress="updateBufferedProgress"
    />

    <div class="audio-cover relative grid aspect-square min-w-0 place-items-center overflow-hidden rounded bg-accent/10 text-accent" aria-hidden="true">
      <div v-if="sourceMark" class="grid w-full min-w-0 justify-items-center gap-0.5 px-1.5 text-center">
        <span class="audio-source-mark font-semibold leading-none">{{ sourceMark }}</span>
        <span class="block max-w-full truncate text-xs" :title="sourceTitle">{{ sourceTitle }}</span>
      </div>
      <PhMusicNotes v-else :size="22" />
      <img
        v-if="coverUrl && !coverFailed"
        :key="coverUrl"
        :src="coverUrl"
        class="absolute inset-0 size-full object-cover"
        alt=""
        decoding="async"
        @error="coverFailed = true"
      />
    </div>

    <div class="grid min-w-0 gap-0.5">
      <div class="flex items-center justify-between gap-2">
        <div class="flex min-w-0 items-center gap-1.5 text-xs font-semibold text-text-primary">
          <PhHeadphones :size="15" class="shrink-0 text-accent" aria-hidden="true" />
          {{ t('article.audioPlayer.podcastAudio') }}
        </div>
        <a
          :href="audioUrl"
          :download="downloadFilename"
          :aria-label="t('common.contextMenu.downloadAudio')"
          :title="t('common.contextMenu.downloadAudio')"
          class="grid size-7 shrink-0 place-items-center rounded text-text-secondary transition-colors hover:bg-bg-tertiary hover:text-accent"
          target="_blank"
        >
          <PhDownloadSimple :size="15" aria-hidden="true" />
        </a>
      </div>

      <div class="audio-timeline min-w-0">
        <div class="relative flex h-4 cursor-pointer items-center" @mousedown="onProgressMouseDown">
          <div class="relative h-1 w-full rounded-full bg-border">
            <!-- Buffered progress -->
            <div
              class="absolute top-0 left-0 h-full rounded-full bg-text-secondary/40 transition-all duration-300"
              :style="{ width: `${Math.min(buffered, 100)}%` }"
            />
            <!-- Played progress -->
            <div
              class="absolute top-0 left-0 h-full bg-accent rounded-full transition-all duration-75"
              :style="{ width: `${progressPercentage}%` }"
            />
            <div
              class="absolute top-1/2 size-2.5 -translate-y-1/2 rounded-full bg-accent"
              :style="{ left: `clamp(0px, ${progressPercentage}% - 5px, 100% - 10px)` }"
            />
            <!-- Loading text indicator -->
            <span
              v-if="isLoading"
              class="absolute left-1/2 -translate-x-1/2 top-1/2 -translate-y-1/2 text-[10px] text-text-secondary font-medium px-2 py-0.5 bg-bg-tertiary/95 rounded-full backdrop-blur-sm whitespace-nowrap z-10"
            >
              {{ t('common.pagination.loading') }}...
            </span>
          </div>
        </div>
        <div class="flex justify-between gap-2 text-xs tabular-nums leading-tight text-text-secondary">
          <span>{{ formatTime(currentTime) }}</span>
          <span>{{ formatTime(duration) }}</span>
        </div>
      </div>

      <div class="flex flex-wrap items-center justify-between gap-x-2 gap-y-1">
        <div class="audio-transport flex items-center gap-0.5">
          <button
            type="button"
            class="relative grid h-8 w-6 shrink-0 place-items-center rounded-md text-text-secondary transition-colors hover:bg-bg-tertiary hover:text-text-primary @sm:w-8"
            :title="t('article.audioPlayer.skipBackward')"
            :aria-label="t('article.audioPlayer.skipBackward')"
            @click="skipBackward"
          >
            <PhArrowCounterClockwise :size="20" aria-hidden="true" />
            <span class="pointer-events-none absolute inset-0 grid place-items-center pt-0.5 text-[8px] font-semibold" aria-hidden="true">10</span>
          </button>
          <button
            type="button"
            class="grid size-8 shrink-0 place-items-center rounded-full bg-accent transition-colors hover:bg-accent/90 @sm:size-9"
            :title="isPlaying ? t('article.audioPlayer.pause') : t('article.audioPlayer.play')"
            :aria-label="isPlaying ? t('article.audioPlayer.pause') : t('article.audioPlayer.play')"
            @click="togglePlay"
          >
            <PhSpinner v-if="isLoading" :size="16" class="animate-spin text-white" aria-hidden="true" />
            <PhPlay v-else-if="!isPlaying" :size="16" weight="fill" class="ms-0.5 text-white" aria-hidden="true" />
            <PhPause v-else :size="16" weight="fill" class="text-white" aria-hidden="true" />
          </button>
          <button
            type="button"
            class="relative grid h-8 w-6 shrink-0 place-items-center rounded-md text-text-secondary transition-colors hover:bg-bg-tertiary hover:text-text-primary @sm:w-8"
            :title="t('article.audioPlayer.skipForward')"
            :aria-label="t('article.audioPlayer.skipForward')"
            @click="skipForward"
          >
            <PhArrowClockwise :size="20" aria-hidden="true" />
            <span class="pointer-events-none absolute inset-0 grid place-items-center pt-0.5 text-[8px] font-semibold" aria-hidden="true">10</span>
          </button>
        </div>

        <div class="audio-options flex items-center gap-2">
          <div class="flex items-center gap-1.5">
            <PhSpeakerHigh :size="14" class="shrink-0 text-text-secondary" aria-hidden="true" />
            <input
              type="range"
              min="0"
              max="1"
              step="0.05"
              :value="volume"
              class="audio-volume h-1 w-8 cursor-pointer appearance-none rounded-full bg-border @sm:w-11 @lg:w-16 [&::-moz-range-thumb]:size-2.5 [&::-moz-range-thumb]:rounded-full [&::-moz-range-thumb]:border-0 [&::-moz-range-thumb]:bg-accent [&::-webkit-slider-thumb]:size-2.5 [&::-webkit-slider-thumb]:appearance-none [&::-webkit-slider-thumb]:rounded-full [&::-webkit-slider-thumb]:bg-accent"
              :style="{ '--volume-progress': `${volume * 100}%` }"
              :aria-valuetext="`${Math.round(volume * 100)}%`"
              :title="t('article.audioPlayer.volume')"
              @input="onVolumeChange"
            />
          </div>
          <button
            type="button"
            class="min-h-7 min-w-10 rounded border border-border bg-bg-primary px-1.5 text-xs font-medium text-text-primary transition-colors hover:bg-bg-tertiary"
            :title="t('article.audioPlayer.playbackSpeed')"
            @click="cycleSpeed"
          >
            <span class="tabular-nums">{{ playbackSpeed }}×</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.audio-player {
  grid-template-columns: clamp(3.5rem, 15cqi, 6rem) minmax(0, 1fr);
}

.audio-source-mark {
  font-size: clamp(1.125rem, 5cqi, 1.75rem);
}

.audio-volume {
  background: linear-gradient(to right, var(--accent-color) var(--volume-progress), var(--border-color) var(--volume-progress));
}
</style>
