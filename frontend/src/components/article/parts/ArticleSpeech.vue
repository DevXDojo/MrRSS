<script setup lang="ts">
import { computed, onBeforeUnmount, ref, shallowRef, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import {
  PhPause,
  PhPlay,
  PhStop,
  PhSpinnerGap,
  PhCaretDown,
  PhUserSound,
  PhWaveform,
} from '@phosphor-icons/vue';
import { prepareArticleSpeech, speechChunks } from '@/utils/articleSpeech';

const props = defineProps<{ articleId: number }>();
const { t } = useI18n();
const article = shallowRef<ReturnType<typeof prepareArticleSpeech>>();
const sentence = ref(0);
const voices = shallowRef<SpeechSynthesisVoice[]>([]);
const voiceURI = ref('');
const rate = ref(1);
const paused = ref(false);
const playbackFailed = ref(false);
const preview = ref<number>();
const index = computed(() => preview.value ?? sentence.value);
const pauseLabel = computed(() =>
  t(paused.value ? 'article.speech.resume' : 'article.audioPlayer.pause')
);
const voiceName = computed(
  () =>
    voices.value.find((voice) => voice.voiceURI === voiceURI.value)?.name ??
    t('article.speech.auto')
);
let chunks: string[] = [];
let position = 0;
let current: SpeechSynthesisUtterance | undefined;
let voiceTimer: number | undefined;

function cancelCurrent() {
  if (!current) return;
  // Some engines dispatch error or end synchronously on cancellation.
  current = undefined;
  window.speechSynthesis.cancel();
  if (window.speechSynthesis.paused) window.speechSynthesis.resume();
}

function stop() {
  window.clearTimeout(voiceTimer);
  window.speechSynthesis?.removeEventListener?.('voiceschanged', loadVoices);
  cancelCurrent();
  article.value?.dispose();
  article.value = undefined;
  paused.value = false;
  playbackFailed.value = false;
  preview.value = undefined;
  voices.value = [];
  chunks = [];
}

function fail(message: string) {
  stop();
  window.showToast(message, 'error');
}

function playbackError() {
  cancelCurrent();
  // Keep the sentence and controls available for a different voice or a retry.
  paused.value = true;
  playbackFailed.value = true;
  voiceURI.value = '';
  window.showToast(t('article.speech.failed'), 'error');
}

function changeVoice() {
  if (playbackFailed.value) paused.value = false;
  playChunk();
}

function seek(index: number) {
  const reading = article.value;
  if (!reading) return;
  if (index >= reading.sentences.length) return stop();
  sentence.value = index;
  position = 0;
  chunks = speechChunks(reading.sentences[index].text);
  reading.highlight(index);
  if (voices.value.length) playChunk();
}

function finishSeek(event: Event) {
  preview.value = undefined;
  seek((event.target as HTMLInputElement).valueAsNumber);
}

function playChunk() {
  cancelCurrent();
  if (!article.value || paused.value) return;
  playbackFailed.value = false;

  const text = chunks[position];
  const language = /\p{Script=Han}/u.test(text) ? 'zh' : 'en';
  const voice =
    voices.value.find((item) => item.voiceURI === voiceURI.value) ??
    voices.value.find((item) => item.lang.toLowerCase().startsWith(language)) ??
    voices.value.find((item) => item.default) ??
    voices.value[0];
  // Never let the engine choose a default voice, which may be remote.
  if (!voice?.localService) return fail(t('article.speech.noVoices'));
  try {
    const utterance = new SpeechSynthesisUtterance(text);
    current = utterance;
    utterance.voice = voice;
    utterance.lang = voice.lang;
    utterance.rate = rate.value;
    utterance.onend = () => {
      if (current !== utterance) return;
      current = undefined;
      if (++position < chunks.length) playChunk();
      else seek(sentence.value + 1);
    };
    utterance.onerror = () => {
      if (current === utterance) playbackError();
    };
    window.speechSynthesis.speak(utterance);
  } catch {
    playbackError();
  }
}

function loadVoices() {
  if (!article.value) return;
  try {
    const available = window.speechSynthesis.getVoices().filter((voice) => voice.localService);
    const starting = !voices.value.length;
    if (!available.length && starting) return;
    window.clearTimeout(voiceTimer);
    if (!available.length) return fail(t('article.speech.noVoices'));
    if (voiceURI.value && !available.some((v) => v.voiceURI === voiceURI.value)) {
      voiceURI.value = '';
      if (!starting) playbackError();
    }
    voices.value = available;
    if (starting) playChunk();
  } catch {
    fail(t('article.speech.failed'));
  }
}

function start(root: HTMLElement, translationOnly = false) {
  stop();
  if (!window.speechSynthesis?.getVoices || !window.SpeechSynthesisUtterance)
    return fail(t('article.speech.unsupported'));
  article.value = prepareArticleSpeech(root, translationOnly, seek);
  if (!article.value.sentences.length) return fail(t('article.speech.empty'));
  seek(0);
  // Voice enumeration may finish asynchronously, especially on first use.
  window.speechSynthesis.addEventListener?.('voiceschanged', loadVoices);
  voiceTimer = window.setTimeout(() => fail(t('article.speech.noVoices')), 2500);
  loadVoices();
}

function togglePause() {
  paused.value = !paused.value;
  if (paused.value) window.speechSynthesis.pause();
  else if (current) window.speechSynthesis.resume();
  else playChunk();
}

watch(() => props.articleId, stop, { flush: 'sync' });
onBeforeUnmount(stop);
defineExpose({ start, stop, active: computed(() => !!article.value) });
</script>

<template>
  <div
    v-if="article"
    role="group"
    :aria-label="t('article.speech.controls')"
    class="speech-strip shrink-0"
    @keydown.enter.stop
    @keydown.space.stop
  >
    <div class="speech-controls mx-auto flex max-w-3xl items-center text-xs tabular-nums">
      <button
        v-if="voices.length"
        type="button"
        class="reader-play size-8"
        :aria-label="pauseLabel"
        :title="pauseLabel"
        @click="togglePause"
      >
        <PhPlay v-if="paused" class="ms-0.5" :size="16" weight="fill" aria-hidden="true" />
        <PhPause v-else :size="16" weight="fill" aria-hidden="true" />
      </button>
      <span v-else class="grid size-8 place-items-center text-accent" role="status">
        <PhSpinnerGap :size="18" class="motion-safe:animate-spin" aria-hidden="true" />
        <span class="sr-only">{{ t('common.state.loading') }}</span>
      </span>
      <button
        type="button"
        class="toolbar-button size-8 shrink-0"
        :title="t('article.speech.stop')"
        :aria-label="t('article.speech.stop')"
        @click="stop"
      >
        <PhStop :size="16" weight="fill" aria-hidden="true" />
      </button>
      <div class="speech-position">
        <div class="flex items-center justify-between gap-1 leading-4">
          <span class="speech-label items-center gap-1 font-medium text-[var(--ui-heading)]">
            <PhWaveform
              :size="16"
              weight="bold"
              :class="paused ? 'text-text-secondary' : 'text-accent'"
              aria-hidden="true"
            />
            {{ t('article.speech.body') }}
          </span>
          <span class="text-text-secondary"
            ><strong class="text-[var(--ui-accent-text)]">{{ index + 1 }}</strong> /
            {{ article.sentences.length }}</span
          >
        </div>
        <input
          v-if="article.sentences.length > 1"
          type="range"
          class="reader-slider w-full"
          min="0"
          :max="article.sentences.length - 1"
          :value="index"
          :style="{ '--played': (index / (article.sentences.length - 1)) * 100 + '%' }"
          :aria-label="t('article.speech.position')"
          :aria-valuetext="
            t('article.speech.sentence', { current: index + 1, total: article.sentences.length })
          "
          @input="preview = ($event.target as HTMLInputElement).valueAsNumber"
          @change="finishSeek"
          @blur="preview = undefined"
          @pointercancel="preview = undefined"
          @keydown.stop
        />
      </div>
      <template v-if="voices.length">
        <label class="speech-choice speech-voice" :title="voiceName">
          <PhUserSound :size="17" class="shrink-0 text-[var(--ui-ink)]" aria-hidden="true" />
          <span class="truncate" aria-hidden="true">{{ voiceName }}</span>
          <PhCaretDown :size="12" class="shrink-0" aria-hidden="true" />
          <select v-model="voiceURI" :aria-label="t('article.speech.voice')" @change="changeVoice">
            <option value="">{{ t('article.speech.auto') }}</option>
            <option v-for="voice in voices" :key="voice.voiceURI" :value="voice.voiceURI">
              {{ voice.name }} ({{ voice.lang }})
            </option>
          </select>
        </label>
        <label class="speech-choice font-semibold" :title="t('article.audioPlayer.playbackSpeed')">
          <span aria-hidden="true">{{ rate }}×</span>
          <PhCaretDown :size="12" aria-hidden="true" />
          <select
            v-model.number="rate"
            :aria-label="t('article.audioPlayer.playbackSpeed')"
            @change="playChunk"
          >
            <option v-for="speed in [0.5, 0.75, 1, 1.25, 1.5, 1.75, 2]" :key="speed" :value="speed">
              {{ speed }}×
            </option>
          </select>
        </label>
      </template>
    </div>
  </div>
</template>

<style scoped>
.speech-strip {
  container: speech / inline-size;
  background: linear-gradient(105deg, var(--ui-tint), var(--bg-primary) 80%);
  box-shadow: inset 0 -1px var(--ui-line);
}

.speech-controls {
  padding: 0.5rem clamp(0.5rem, 3cqi, 1.5rem);
  gap: 0.125rem;
  color: var(--ui-muted);
}

.speech-position {
  flex: 1;
  margin-inline: 0.25rem clamp(0.375rem, 3cqi, 1.5rem);
}

.speech-label {
  display: flex;
}

.speech-choice {
  display: flex;
  position: relative;
  align-items: center;
  justify-content: center;
  gap: 0.375rem;
  min-height: 2rem;
  border-radius: var(--ui-radius-control);
  padding-inline: 0.5rem;
  white-space: nowrap;
}

.speech-choice select {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  opacity: 0;
  cursor: pointer;
}

.speech-voice {
  max-width: min(34cqi, 13rem);
}

.speech-choice:is(:hover, :focus-within) {
  background: var(--ui-selected);
  color: var(--ui-accent-text);
}

.speech-choice:has(:focus-visible) {
  outline: 2px solid var(--accent-color);
}

@container speech (max-width: 31rem) {
  .speech-label {
    display: none;
  }
  .speech-choice {
    gap: 0.25rem;
    padding-inline: 0.25rem;
  }
  .speech-voice {
    max-width: 36cqi;
  }
}

@container speech (max-width: 22rem) {
  .speech-voice span {
    display: none;
  }
}
</style>
