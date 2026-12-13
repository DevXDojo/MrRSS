<script setup lang="ts">
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue';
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
}

const props = defineProps<Props>();

const { t } = useI18n();
const coverFailed = ref(false);
watch(
  () => props.coverUrl,
  () => {
    coverFailed.value = false;
  }
);

const audioRef = ref<HTMLAudioElement | null>(null);
const isPlaying = ref(false);
const currentTime = ref(0);
const duration = ref(0);
const buffered = ref(0); // Buffered progress
const isLoading = ref(false); // Loading state
const canSeek = computed(() => Number.isFinite(duration.value) && duration.value > 0);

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

onBeforeUnmount(hideLoading);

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

// A native range supports keyboard, touch, and mouse seeking. The audio
// seeking and waiting events above handle buffering regardless of input method.
function seekToTime(event: Event) {
  if (!audioRef.value || !canSeek.value) return;
  const next = (event.target as HTMLInputElement).valueAsNumber;
  audioRef.value.currentTime = next;
  currentTime.value = next;
}

const progressPercentage = computed(() => {
  if (!canSeek.value) return 0;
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
  if (!audioRef.value || !canSeek.value) return;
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
  <div class="audio-player reader-panel" @keydown.enter.stop @keydown.space.stop>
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

    <div class="flex items-center justify-between gap-2">
      <h2 class="reader-panel-heading min-w-0">
        <PhHeadphones :size="16" weight="duotone" aria-hidden="true" />
        {{ t('article.audioPlayer.podcastAudio') }}
      </h2>
      <span v-if="isLoading" role="status" class="text-xs text-text-secondary">
        {{ t('common.state.loading') }}
      </span>
      <a
        :href="audioUrl"
        :download="downloadFilename"
        :aria-label="t('common.contextMenu.downloadAudio')"
        :title="t('common.contextMenu.downloadAudio')"
        class="toolbar-button size-7 ms-auto"
        target="_blank"
      >
        <PhDownloadSimple :size="16" aria-hidden="true" />
      </a>
    </div>

    <div class="audio-body grid items-center gap-3 pt-1 pb-2.5 @sm:gap-4">
      <div
        :class="{ 'is-playing': isPlaying, 'has-cover': coverUrl && !coverFailed }"
        class="audio-cover relative grid aspect-square min-w-0 place-items-center overflow-hidden"
        aria-hidden="true"
      >
        <img
          v-if="coverUrl && !coverFailed"
          :key="coverUrl"
          :src="coverUrl"
          class="absolute inset-0 size-full object-cover"
          alt=""
          decoding="async"
          @error="coverFailed = true"
        />
        <PhMusicNotes v-else class="disc-icon" weight="fill" :size="20" />
      </div>

      <div class="grid min-w-0 gap-2.5">
        <div
          class="audio-timeline flex min-w-0 items-center gap-2 text-xs tabular-nums text-text-secondary"
        >
          <span class="text-[var(--ui-accent-text)]">{{ formatTime(currentTime) }}</span>
          <input
            type="range"
            class="reader-slider flex-1"
            min="0"
            :max="canSeek ? duration : 0"
            step="any"
            :value="currentTime"
            :disabled="!canSeek"
            :aria-label="t('article.audioPlayer.position')"
            :aria-valuetext="formatTime(currentTime)"
            :style="{
              '--played': progressPercentage + '%',
              '--buffered': Math.min(buffered, 100) + '%',
            }"
            @input="seekToTime"
            @keydown.stop
          />
          <span>{{ formatTime(duration) }}</span>
        </div>

        <div class="flex flex-wrap items-center justify-between gap-x-2 gap-y-1">
          <div class="audio-transport flex items-center gap-0.5">
            <button
              type="button"
              class="toolbar-button relative size-8"
              :title="t('article.audioPlayer.skipBackward')"
              :aria-label="t('article.audioPlayer.skipBackward')"
              @click="skipBackward"
            >
              <PhArrowCounterClockwise :size="20" aria-hidden="true" />
              <span
                class="pointer-events-none absolute inset-0 grid place-items-center pt-0.5 text-[8px] font-semibold"
                aria-hidden="true"
                >10</span
              >
            </button>
            <button
              type="button"
              class="reader-play size-8 @sm:size-9"
              :title="isPlaying ? t('article.audioPlayer.pause') : t('article.audioPlayer.play')"
              :aria-label="
                isPlaying ? t('article.audioPlayer.pause') : t('article.audioPlayer.play')
              "
              @click="togglePlay"
            >
              <PhSpinner
                v-if="isLoading"
                :size="16"
                class="motion-safe:animate-spin text-white"
                aria-hidden="true"
              />
              <PhPlay
                v-else-if="!isPlaying"
                :size="16"
                weight="fill"
                class="ms-0.5 text-white"
                aria-hidden="true"
              />
              <PhPause v-else :size="16" weight="fill" class="text-white" aria-hidden="true" />
            </button>
            <button
              type="button"
              class="toolbar-button relative size-8"
              :title="t('article.audioPlayer.skipForward')"
              :aria-label="t('article.audioPlayer.skipForward')"
              @click="skipForward"
            >
              <PhArrowClockwise :size="20" aria-hidden="true" />
              <span
                class="pointer-events-none absolute inset-0 grid place-items-center pt-0.5 text-[8px] font-semibold"
                aria-hidden="true"
                >10</span
              >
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
                class="reader-slider audio-volume w-10 @sm:w-14 @lg:w-20"
                :style="{ '--played': volume * 100 + '%' }"
                :aria-label="t('article.audioPlayer.volume')"
                @keydown.stop
                :aria-valuetext="`${Math.round(volume * 100)}%`"
                :title="t('article.audioPlayer.volume')"
                @input="onVolumeChange"
              />
            </div>
            <button
              type="button"
              class="toolbar-button w-auto min-w-10 px-1.5 text-xs font-semibold text-[var(--ui-accent-text)]"
              :title="t('article.audioPlayer.playbackSpeed')"
              @click="cycleSpeed"
            >
              <span class="tabular-nums">{{ playbackSpeed }}×</span>
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.audio-body {
  grid-template-columns: clamp(3.5rem, 14cqi, 5.25rem) minmax(0, 1fr);
}

.audio-cover {
  border-radius: var(--ui-radius-control);
}

.audio-cover:not(.has-cover) {
  color: var(--ui-accent-text);
  border-radius: 50%;
  --vinyl: color-mix(in srgb, var(--ui-strong-fill) 24%, #161b24);
  background:
    radial-gradient(circle, var(--disc-label, var(--bg-primary)) 35%, transparent 37%),
    repeating-radial-gradient(circle, var(--vinyl) 0 2px, transparent 2px 3px),
    conic-gradient(
      from 55deg,
      var(--ui-ink),
      var(--vinyl),
      var(--ui-ink),
      var(--vinyl),
      var(--ui-ink)
    );
}

.audio-cover.is-playing {
  --disc-label: var(--ui-selected);
}

.disc-icon {
  width: 25%;
  height: 25%;
}

@container (max-width: 21rem) {
  .audio-body {
    grid-template-columns: minmax(0, 1fr);
  }
  .audio-cover {
    display: none;
  }
}
</style>
