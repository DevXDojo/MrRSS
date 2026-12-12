<script setup lang="ts">
import { onBeforeUnmount, ref, shallowRef, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhPause, PhPlay, PhStop, PhSpinnerGap } from '@phosphor-icons/vue';
import { speechChunks } from '@/utils/articleSpeech';

const props = defineProps<{ articleId: number }>();
const { t } = useI18n();
const source = ref<'body' | 'summary'>();
const voices = shallowRef<SpeechSynthesisVoice[]>([]);
const voiceURI = ref('');
const rate = ref(1);
const paused = ref(false);
let chunks: string[] = [];
let position = 0;
let current: SpeechSynthesisUtterance | undefined;
let voiceTimer: number | undefined;

function cancelCurrent() {
  if (!current && !paused.value) return;
  // Some engines dispatch error or end synchronously on cancellation.
  current = undefined;
  window.speechSynthesis.cancel();
  if (window.speechSynthesis.paused) window.speechSynthesis.resume();
}

function stop() {
  window.clearTimeout(voiceTimer);
  window.speechSynthesis?.removeEventListener?.('voiceschanged', loadVoices);
  cancelCurrent();
  source.value = undefined;
  paused.value = false;
  voices.value = [];
  chunks = [];
}

function fail(message: string) {
  stop();
  window.showToast(message, 'error');
}

function playChunk() {
  cancelCurrent();
  if (position >= chunks.length) return stop();
  if (paused.value) return;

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
      position++;
      playChunk();
    };
    utterance.onerror = () => {
      if (current === utterance) fail(t('article.speech.failed'));
    };
    window.speechSynthesis.speak(utterance);
  } catch {
    fail(t('article.speech.failed'));
  }
}

function loadVoices() {
  if (!source.value) return;
  try {
    const available = window.speechSynthesis.getVoices().filter((voice) => voice.localService);
    const starting = !voices.value.length;
    if (!available.length && starting) return;
    window.clearTimeout(voiceTimer);
    if (!available.length) return fail(t('article.speech.noVoices'));
    if (voiceURI.value && !available.some((v) => v.voiceURI === voiceURI.value)) {
      voiceURI.value = '';
      if (!starting) return fail(t('article.speech.noVoices'));
    }
    voices.value = available;
    if (starting) playChunk();
  } catch {
    fail(t('article.speech.failed'));
  }
}

function start(kind: 'body' | 'summary', text: string) {
  stop();
  if (!text.trim()) return fail(t('article.speech.empty'));
  if (!window.speechSynthesis?.getVoices || !window.SpeechSynthesisUtterance)
    return fail(t('article.speech.unsupported'));
  source.value = kind;
  chunks = speechChunks(text);
  position = 0;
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
defineExpose({ start });
</script>

<template>
  <div
    v-if="source"
    role="group"
    :aria-label="t('article.speech.controls')"
    class="flex shrink-0 flex-wrap items-center justify-center gap-2 border-b border-border bg-bg-secondary px-3 py-1.5 text-xs text-text-primary"
    @keydown.enter.stop
    @keydown.space.stop
  >
    <span class="font-medium" role="status">
      {{ source === 'summary' ? t('article.speech.summary') : t('article.speech.body') }}
    </span>
    <template v-if="voices.length">
      <button
        type="button"
        class="inline-flex min-h-7 items-center gap-1 rounded-md px-2 text-accent hover:bg-bg-tertiary"
        @click="togglePause"
      >
        <PhPlay v-if="paused" :size="15" weight="fill" aria-hidden="true" />
        <PhPause v-else :size="15" weight="fill" aria-hidden="true" />
        {{ paused ? t('article.speech.resume') : t('article.audioPlayer.pause') }}
      </button>
      <select
        v-model="voiceURI"
        class="h-7 min-w-0 max-w-44 rounded-md border border-border bg-bg-primary px-1"
        :aria-label="t('article.speech.voice')"
        @change="playChunk"
      >
        <option value="">{{ t('article.speech.auto') }}</option>
        <option v-for="voice in voices" :key="voice.voiceURI" :value="voice.voiceURI">
          {{ voice.name }} ({{ voice.lang }})
        </option>
      </select>
      <select
        v-model.number="rate"
        class="h-7 rounded-md border border-border bg-bg-primary px-1 tabular-nums"
        :aria-label="t('article.audioPlayer.playbackSpeed')"
        @change="playChunk"
      >
        <option v-for="speed in [0.5, 0.75, 1, 1.25, 1.5, 1.75, 2]" :key="speed" :value="speed">
          {{ speed }}×
        </option>
      </select>
    </template>
    <PhSpinnerGap v-else :size="16" class="motion-safe:animate-spin" aria-hidden="true" />
    <button
      type="button"
      class="inline-flex min-h-7 items-center gap-1 rounded-md px-2 text-text-secondary hover:bg-bg-tertiary hover:text-text-primary"
      @click="stop"
    >
      <PhStop :size="14" weight="fill" aria-hidden="true" />
      {{ t('article.speech.stop') }}
    </button>
  </div>
</template>
