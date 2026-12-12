<script setup lang="ts">
/* eslint-disable vue/no-v-html */
import { ref, computed, watch, onUnmounted, useId } from 'vue';
import {
  PhTextAlignLeft,
  PhSpinnerGap,
  PhPlay,
  PhWarning,
  PhBrain,
  PhCaretDown,
  PhArrowsClockwise,
  PhCopy,
  PhSpeakerHigh,
} from '@phosphor-icons/vue';
import { useI18n } from 'vue-i18n';
import { openInBrowser } from '@/utils/browser';
import { sanitizeArticleHTML } from '@/utils/articleHtml';
import { speechText } from '@/utils/articleSpeech';

interface Props {
  summaryResult: {
    summary: string;
    html?: string;
    sentence_count: number;
    is_too_short: boolean;
    limit_reached?: boolean;
    used_fallback?: boolean;
    thinking?: string;
    error?: string;
  } | null;
  isLoadingSummary: boolean;
  translatedSummary?: {
    text: string;
    html?: string;
  } | null;
  isTranslatingSummary?: boolean;
  translationEnabled: boolean;
  translationOnlyMode?: boolean;
  summaryProvider?: string;
  summaryTriggerMode?: string;
  isLoadingContent?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  summaryProvider: 'local',
  summaryTriggerMode: 'auto',
  isLoadingContent: false,
  translatedSummary: null,
  isTranslatingSummary: false,
});

const emit = defineEmits<{
  'generate-summary': [];
  'read-aloud': [text: string];
}>();

const { t } = useI18n();
const summaryContentId = useId();
const original = ref<HTMLElement | null>(null);
const translation = ref<HTMLElement | null>(null);

function readSummary() {
  const content = original.value ?? translation.value;
  if (content) emit('read-aloud', speechText(content));
}

const showSummary = ref(true);
const showThinking = ref(false);
const isCopying = ref(false);

// Enhanced loading states
const loadingTime = ref(0);
const loadingStartTime = ref<number | null>(null);

// Track loading time for better UX
watch(
  () => props.isLoadingSummary,
  (isLoading: boolean) => {
    if (isLoading && !loadingStartTime.value) {
      loadingStartTime.value = Date.now();
      loadingTime.value = 0;
    } else if (!isLoading && loadingStartTime.value) {
      loadingStartTime.value = null;
      loadingTime.value = 0;
    }
  }
);

let intervalId: number | null = null;

// Update loading time display
intervalId = window.setInterval(() => {
  if (props.isLoadingSummary && loadingStartTime.value) {
    loadingTime.value = Math.floor((Date.now() - loadingStartTime.value) / 1000);
  }
}, 100);

// Cleanup interval on unmount
onUnmounted(() => {
  if (intervalId) {
    clearInterval(intervalId);
  }
});

// Check if should show manual trigger button
const shouldShowManualTrigger = computed(() => {
  return (
    props.summaryProvider === 'ai' &&
    props.summaryTriggerMode === 'manual' &&
    !props.summaryResult &&
    !props.isLoadingSummary &&
    !props.isLoadingContent
  );
});

const shouldReserveAutoSummary = computed(() => {
  if (props.summaryResult || props.isLoadingSummary || props.isLoadingContent) return false;
  if (props.summaryProvider === 'ai') return props.summaryTriggerMode === 'auto';
  return props.summaryProvider === 'local' || props.summaryProvider === 'rss';
});

const shouldShowSummaryContainer = computed(() => {
  return (
    !!props.summaryResult ||
    props.isLoadingSummary ||
    shouldShowManualTrigger.value ||
    shouldReserveAutoSummary.value
  );
});

const shouldShowTranslatedSummary = computed(() => {
  return Boolean(
    props.translationEnabled &&
    props.translatedSummary?.text &&
    props.translatedSummary.text !== props.summaryResult?.summary
  );
});

// Generate summary on button click
function handleGenerateSummary() {
  if (shouldShowManualTrigger.value) showSummary.value = true;
  emit('generate-summary');
}

// Copy summary to clipboard
async function copySummary() {
  if (!props.summaryResult?.summary) return;

  isCopying.value = true;
  try {
    await navigator.clipboard.writeText(props.summaryResult.summary);
    window.showToast(t('common.toast.copiedToClipboard'), 'success');
  } catch (error) {
    console.error('Failed to copy summary:', error);
    window.showToast(t('common.errors.failedToCopy'), 'error');
  } finally {
    setTimeout(() => {
      isCopying.value = false;
    }, 500);
  }
}

// Handle link clicks in summary to open in default browser
async function handleSummaryLinkClick(event: MouseEvent) {
  const target = event.target as HTMLElement;
  const anchor = target.closest('a');

  if (anchor && anchor.href) {
    event.preventDefault();
    event.stopPropagation();

    await openInBrowser(anchor.href);
  }
}
</script>

<template>
  <!-- Summary Section -->
  <div
    v-if="shouldShowSummaryContainer"
    class="summary-container mb-4 rounded-lg border border-border bg-bg-secondary px-3 py-1.5 sm:px-3.5"
    @keydown.enter.stop
    @keydown.space.stop
  >
    <div class="flex min-h-8 flex-wrap items-center gap-x-2 gap-y-1">
      <h2 class="min-w-0 flex-1 text-sm font-medium text-text-primary">
        <span v-if="shouldShowManualTrigger" class="flex items-center gap-2 py-1.5">
          <PhTextAlignLeft :size="16" class="shrink-0 text-accent" aria-hidden="true" />
          {{ t('article.summary.articleSummary') }}
        </span>
        <button
          v-else
          type="button"
          class="flex min-h-8 w-full items-center gap-2 rounded py-1.5 text-left hover:text-accent"
          :aria-expanded="showSummary"
          :aria-controls="showSummary ? summaryContentId : undefined"
          @click="showSummary = !showSummary"
        >
          <PhTextAlignLeft :size="16" class="shrink-0 text-accent" aria-hidden="true" />
          <span>{{ t('article.summary.articleSummary') }}</span>
          <PhCaretDown
            :size="14"
            class="shrink-0 text-text-secondary transition-transform duration-200 motion-reduce:transition-none"
            :class="{ 'rotate-180': showSummary }"
            aria-hidden="true"
          />
        </button>
      </h2>
      <button
        v-if="shouldShowManualTrigger"
        type="button"
        class="inline-flex min-h-8 items-center gap-1.5 rounded px-2 text-xs font-medium text-accent transition-colors hover:bg-bg-tertiary focus-visible:outline-2 focus-visible:outline-accent"
        @click="handleGenerateSummary"
      >
        <PhPlay :size="14" class="shrink-0" aria-hidden="true" />
        {{ t('setting.content.generateSummary') }}
      </button>
      <div v-else-if="summaryResult" class="flex items-center gap-1">
        <button
          v-if="summaryResult.summary && showSummary && !isLoadingSummary"
          type="button"
          class="rounded p-1.5 text-text-secondary transition-colors hover:bg-bg-tertiary hover:text-text-primary"
          :title="t('article.speech.summary')"
          :aria-label="t('article.speech.summary')"
          @click.stop="readSummary"
        >
          <PhSpeakerHigh :size="18" aria-hidden="true" />
        </button>
        <!-- Copy Button (show when summary exists and expanded) -->
        <button
          v-if="summaryResult?.summary && showSummary"
          class="p-1.5 rounded hover:bg-bg-tertiary text-text-secondary hover:text-text-primary transition-colors"
          :title="t('common.copy')"
          @click.stop="copySummary"
        >
          <PhCopy :size="18" />
        </button>
        <!-- Regenerate Button -->
        <button
          class="p-1.5 rounded hover:bg-bg-tertiary text-text-secondary hover:text-text-primary transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
          :title="t('setting.content.regenerateSummary')"
          :disabled="isLoadingSummary"
          @click.stop="handleGenerateSummary"
        >
          <PhSpinnerGap v-if="isLoadingSummary" :size="18" class="animate-spin" />
          <PhArrowsClockwise v-else :size="18" />
        </button>
      </div>
    </div>

    <!-- Summary Content -->
    <Transition name="summary-content">
      <div
        v-if="showSummary && !shouldShowManualTrigger"
        :id="summaryContentId"
        class="summary-content mt-1 border-t border-border/70 pt-2.5 pb-1.5"
      >
        <!-- Loading State -->
        <div
          v-if="isLoadingSummary || shouldReserveAutoSummary"
          class="flex flex-wrap items-center gap-x-2 gap-y-1 py-1 text-sm text-text-secondary"
          role="status"
        >
          <PhSpinnerGap :size="16" class="animate-spin text-accent" aria-hidden="true" />
          <span>
            {{
              props.summaryProvider === 'ai'
                ? t('setting.content.generatingAISummary')
                : t('setting.content.generatingSummary')
            }}
          </span>
          <span v-if="isLoadingSummary" class="text-xs tabular-nums" aria-hidden="true">
            {{ t('article.summary.generatingSummaryTime', { seconds: loadingTime }) }}
          </span>
        </div>

        <!-- Too Short Warning -->
        <div v-else-if="summaryResult?.is_too_short" class="flex flex-col items-center gap-2 py-4">
          <div class="flex items-center gap-2 text-amber-600 dark:text-amber-400">
            <PhWarning :size="18" />
            <span class="text-sm">{{ t('setting.content.summaryTooShort') }}</span>
          </div>
          <div class="text-xs text-text-secondary">{{ t('article.summary.articleTooShort') }}</div>
        </div>

        <!-- Summary Display -->
        <div v-else-if="summaryResult?.summary" class="summary-display">
          <!-- Thinking Toggle -->
          <button
            v-if="summaryResult.thinking"
            class="flex items-center gap-1.5 px-2 py-1 mb-2 text-xs bg-bg-tertiary/50 text-text-secondary rounded hover:bg-bg-tertiary transition-colors"
            @click.stop="showThinking = !showThinking"
          >
            <PhBrain :size="12" />
            <span>{{
              showThinking ? t('article.chat.hideThinking') : t('article.chat.showThinking')
            }}</span>
          </button>

          <!-- Thinking Section -->
          <Transition name="thinking-section">
            <div
              v-if="summaryResult.thinking && showThinking"
              class="mb-2 p-2 text-xs bg-bg-tertiary/50 rounded"
            >
              {{ summaryResult.thinking }}
            </div>
          </Transition>

          <!-- Summary Content -->
          <div v-if="translationEnabled && (shouldShowTranslatedSummary || isTranslatingSummary)" class="mb-3">
            <div class="mb-1 text-[11px] text-text-secondary">
              {{ t('article.summary.translatedSummary') }}
            </div>
            <div
              v-if="shouldShowTranslatedSummary"
              ref="translation"
              class="prose prose-sm max-w-none text-sm leading-relaxed text-text-primary select-text"
              @click="handleSummaryLinkClick"
              v-html="sanitizeArticleHTML(translatedSummary?.html || translatedSummary?.text)"
            ></div>
            <div v-else class="flex items-center gap-1 text-xs text-text-secondary">
              <PhSpinnerGap :size="12" class="animate-spin" />
              <span>{{ t('article.summary.translatingSummary') }}</span>
            </div>
          </div>

          <div v-if="shouldShowTranslatedSummary && !translationOnlyMode" class="mt-1 text-[11px] text-text-secondary">
            {{ t('article.summary.originalSummary') }}
          </div>
          <div
            v-if="!shouldShowTranslatedSummary || !translationOnlyMode"
            ref="original"
            class="prose prose-sm max-w-none text-sm leading-relaxed text-text-primary select-text"
            @click="handleSummaryLinkClick"
            v-html="sanitizeArticleHTML(summaryResult.html || summaryResult.summary)"
          ></div>
        </div>

        <!-- Error State -->
        <div v-else-if="summaryResult?.error" class="flex flex-col items-center gap-2 py-4">
          <div class="flex items-center gap-2 text-red-500">
            <PhWarning :size="18" />
            <span class="text-sm">{{ t('setting.content.summaryGenerationFailed') }}</span>
          </div>
          <div class="text-xs text-text-secondary text-center max-w-xs break-words">
            {{ summaryResult.error }}
          </div>
        </div>

        <!-- No Summary Available -->
        <div v-else class="py-4 text-sm text-text-secondary text-center">
          {{ t('setting.content.noSummaryAvailable') }}
        </div>
      </div>
    </Transition>
  </div>
</template>

<style scoped>
.summary-container {
  transition:
    background-color 0.2s ease,
    border-color 0.2s ease;
}

/* Content Transitions */
.summary-content-enter-active,
.summary-content-leave-active {
  transition: all 0.2s ease;
  max-height: 1000px;
  opacity: 1;
}

.summary-content-enter-from,
.summary-content-leave-to {
  max-height: 0;
  opacity: 0;
}

/* Thinking section transition */
.thinking-section-enter-active,
.thinking-section-leave-active {
  transition: all 0.2s ease;
  max-height: 500px;
  opacity: 1;
}

.thinking-section-enter-from,
.thinking-section-leave-to {
  max-height: 0;
  opacity: 0;
}

/* Prose Styles */
.prose {
  color: inherit;
}

/* Fix for dark mode: ensure prose inherits text color correctly */
.dark-mode .summary-display .prose {
  color: var(--text-primary);
}

.dark-mode .summary-display .prose p,
.dark-mode .summary-display .prose li,
.dark-mode .summary-display .prose span {
  color: var(--text-primary);
}

.prose.select-text,
.prose.select-text * {
  user-select: text !important;
  -webkit-user-select: text !important;
}

.prose p {
  margin: 0.25rem 0;
  line-height: 1.5;
}

.prose ul {
  list-style-type: disc;
  padding-left: 1.25rem;
  margin: 0.25rem 0;
}

.prose ol {
  list-style-type: decimal;
  padding-left: 1.25rem;
  margin: 0.25rem 0;
}

.prose li {
  margin: 0.125rem 0;
}

.prose code {
  font-family: 'Courier New', Courier, monospace;
  font-size: 0.875em;
  background-color: var(--bg-tertiary);
  padding: 0.125rem 0.25rem;
  border-radius: 0.25rem;
}

.prose a {
  color: var(--accent-color);
  text-decoration: none;
  cursor: pointer;
}

.prose a:hover {
  text-decoration: underline;
}
</style>
