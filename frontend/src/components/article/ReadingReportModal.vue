<script setup lang="ts">
import { computed, nextTick, onMounted, ref, useId, useTemplateRef, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhSparkle, PhCopy, PhArrowSquareOut, PhSpinner, PhCaretDown } from '@phosphor-icons/vue';
import BaseModal from '@/components/common/BaseModal.vue';
import BaseSelect from '@/components/common/BaseSelect.vue';
import ModalFooter from '@/components/common/ModalFooter.vue';
import { useAIProfiles } from '@/composables/ai/useAIProfiles';
import { useReadingReport } from '@/composables/ai/useReadingReport';
import { copyToClipboard } from '@/utils/clipboard';
import { openInBrowser } from '@/utils/browser';
import type { Article } from '@/types/models';

const props = defineProps<{ articles: Article[]; initialSelection?: number[] }>();
const emit = defineEmits<{ close: [] }>();
const { t } = useI18n();
// Freeze the selection when opened, so background refresh cannot change a report.
const maxArticles = 20;
const pageSize = 60;
const candidates = [...new Map(props.articles.map((article) => [article.id, article])).values()];
const initial = new Set(props.initialSelection);
const preselected = candidates.filter((article) => initial.has(article.id));
const selected = ref(
  new Set(
    (preselected.length ? preselected.slice(0, maxArticles) : candidates.slice(0, 10)).map(
      (article) => article.id
    )
  )
);
const articleFilter = ref('');
const selectedOnly = ref(false);
const visibleLimit = ref(pageSize);
const previewPending = ref(false);
const focus = ref('');
const profile = ref('0');
const setupExpanded = ref(true);
const setupId = useId();
const resultTitle = useTemplateRef<HTMLElement>('resultTitle');
const { profiles, fetchProfiles } = useAIProfiles();
const { sources, result, previewing, generating, error, preview, generate, cancel } =
  useReadingReport();
watch(result, async (current) => {
  if (!current) return;
  setupExpanded.value = false;
  await nextTick();
  resultTitle.value?.focus();
});
const ids = computed(() =>
  candidates.filter((article) => selected.value.has(article.id)).map((article) => article.id)
);
const filteredCandidates = computed(() => {
  const query = articleFilter.value.trim().toLowerCase();
  return candidates.filter(
    (article) =>
      (!selectedOnly.value || selected.value.has(article.id)) &&
      [article.title, article.translated_title, article.feed_title].some((text) =>
        text?.toLowerCase().includes(query)
      )
  );
});
watch([articleFilter, selectedOnly], () => {
  visibleLimit.value = pageSize;
});

function toggleArticle(id: number, checked: boolean) {
  const next = new Set(selected.value);
  if (checked && next.size < maxArticles) next.add(id);
  if (!checked) next.delete(id);
  selected.value = next;
}
const available = computed(
  () => sources.value.filter((source) => source.kind !== 'missing').length
);
const profileOptions = computed(() => [
  { value: '0', label: t('article.report.summaryProfile') },
  ...profiles.value.map((item) => ({ value: String(item.id), label: item.name })),
]);
watch(
  [ids, focus],
  ([articleIDs, topic], _, onCleanup) => {
    previewPending.value = true;
    const timer = setTimeout(() => {
      void preview(articleIDs, topic.trim());
      previewPending.value = false;
    }, 220);
    onCleanup(() => clearTimeout(timer));
  },
  { immediate: true }
);
onMounted(() => {
  void fetchProfiles();
});

function openSettings() {
  emit('close');
  window.dispatchEvent(new CustomEvent('show-settings', { detail: { tab: 'ai' } }));
}
function sourceByID(id: number) {
  return result.value?.sources.find((source) => source.id === id);
}
function showSource(id: number) {
  const source = sourceByID(id);
  if (source?.url) void openInBrowser(source.url);
}
async function copyReport() {
  if (!result.value) return;
  const { report, sources: used } = result.value;
  const escape = (text: string) => text.replace(/[\\`*_[\]<>#]/g, '\\$&');
  const lines = [`# ${t('article.report.title')}`, '', escape(report.overview), ''];
  for (const topic of report.topics) {
    lines.push(
      `## ${escape(topic.title)}`,
      '',
      escape(topic.summary),
      '',
      ...topic.citations.map(
        (citation) =>
          `> ${escape(citation.quote)} [${citation.source_id}.${citation.passage_id}]${citation.heading ? ` — ${escape(citation.heading)}` : ''}`
      ),
      ''
    );
  }
  if (report.reading_order.length)
    lines.push(
      `## ${t('article.report.readingOrder')}`,
      '',
      ...report.reading_order.map((item) => `- [${item.source_id}] ${escape(item.reason)}`),
      ''
    );
  lines.push(
    `## ${t('article.report.sources')}`,
    '',
    ...used.map(
      (source) =>
        `[${source.id}] ${escape(source.title)} — ${source.url} (${t(`article.report.${source.kind}`)}${source.truncated ? `, ${t('article.report.truncated')}` : ''})`
    )
  );
  if (report.caveats.length)
    lines.push(
      '',
      `## ${t('article.report.caveats')}`,
      '',
      ...report.caveats.map((item) => `- ${escape(item)}`)
    );
  const copied = await copyToClipboard(lines.join('\n'));
  window.showToast(
    t(copied ? 'common.toast.copiedToClipboard' : 'common.errors.failedToCopy'),
    copied ? 'success' : 'error'
  );
}
</script>

<template>
  <BaseModal :title="t('article.report.title')" size="4xl" @close="emit('close')">
    <div class="space-y-5 p-4 sm:p-6 text-text-primary" data-testid="reading-report">
      <button
        v-if="result"
        type="button"
        :aria-controls="setupId"
        :aria-expanded="setupExpanded"
        class="overlay-button overlay-ghost -ms-2"
        @click="setupExpanded = !setupExpanded"
      >
        <PhCaretDown :size="14" :class="{ 'rotate-180': setupExpanded }" aria-hidden="true" />
        {{ t('article.report.configure') }}
      </button>
      <div v-show="setupExpanded" :id="setupId" class="space-y-4">
        <p class="text-sm text-text-secondary">{{ t('article.report.description') }}</p>
        <div
          v-if="candidates.length"
          class="grid items-start gap-4 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
        >
          <fieldset :disabled="generating" class="min-w-0 space-y-2 text-sm">
            <legend class="font-medium">
              {{ t('article.report.selection', { count: ids.length, max: maxArticles }) }}
            </legend>
            <div class="flex items-center gap-2">
              <input
                v-model="articleFilter"
                type="search"
                :aria-label="t('article.report.filterArticles')"
                :placeholder="t('article.report.filterArticles')"
                class="input-field flex-1"
              />
              <button
                type="button"
                :aria-pressed="selectedOnly"
                class="overlay-button overlay-secondary"
                @click="selectedOnly = !selectedOnly"
              >
                {{ t('article.report.selectedOnly') }}
              </button>
            </div>
            <ul
              class="overlay-divider max-h-48 overflow-y-auto rounded-[var(--ui-radius-control)] border"
            >
              <li v-for="article in filteredCandidates.slice(0, visibleLimit)" :key="article.id">
                <label
                  class="flex cursor-pointer items-start gap-2 px-2 py-1 hover:bg-[var(--ui-hover)] has-checked:font-medium has-checked:text-[var(--ui-accent-text)]"
                >
                  <input
                    type="checkbox"
                    :checked="selected.has(article.id)"
                    :disabled="!selected.has(article.id) && ids.length >= maxArticles"
                    class="mt-1 shrink-0 accent-accent"
                    @change="toggleArticle(article.id, ($event.target as HTMLInputElement).checked)"
                  />
                  <span class="min-w-0 break-words">
                    {{ article.title }}
                    <span v-if="article.feed_title" class="block text-xs text-text-secondary">{{
                      article.feed_title
                    }}</span>
                  </span>
                </label>
              </li>
              <li v-if="!filteredCandidates.length" class="px-1 text-text-secondary">
                {{ t('article.report.noMatchingArticles') }}
              </li>
              <li v-if="filteredCandidates.length > visibleLimit">
                <button
                  type="button"
                  class="px-1 py-1 text-accent hover:underline"
                  @click="visibleLimit += pageSize"
                >
                  {{ t('article.report.showMore') }}
                </button>
              </li>
            </ul>
          </fieldset>
          <div class="min-w-0 space-y-3 text-sm">
            <div class="space-y-1.5">
              <span>{{ t('article.report.profile') }}</span>
              <BaseSelect
                v-model="profile"
                :options="profileOptions"
                :disabled="generating"
                width="w-full"
              />
            </div>
            <label class="block space-y-1.5">
              <span>{{ t('article.report.focus') }}</span>
              <textarea
                v-model="focus"
                :disabled="generating"
                maxlength="500"
                rows="3"
                :placeholder="t('article.report.focusPlaceholder')"
                class="input-field block w-full"
                data-testid="report-focus"
              />
            </label>
          </div>
        </div>
        <div class="overlay-divider border-t pt-4">
          <div class="flex items-center justify-between gap-2 text-sm font-medium">
            <span>{{ t('article.report.coverage', { available, total: sources.length }) }}</span>
            <PhSpinner v-if="previewing || previewPending" :size="18" class="animate-spin" />
          </div>
          <p class="mt-1 text-xs text-text-secondary">{{ t('article.report.localOnly') }}</p>
          <ol class="mt-3 max-h-52 space-y-2 overflow-y-auto">
            <li v-for="source in sources" :key="source.id" class="text-sm">
              <details>
                <summary
                  class="cursor-pointer marker:text-accent hover:text-[var(--ui-accent-text)]"
                >
                  <span class="font-medium">[{{ source.id }}] {{ source.title }}</span>
                  <span class="text-xs text-text-secondary"
                    >· {{ t(`article.report.${source.kind}`)
                    }}{{ source.truncated ? ` · ${t('article.report.truncated')}` : '' }}</span
                  >
                </summary>
                <p class="mt-1 pl-4 text-xs text-text-secondary">
                  {{ source.excerpt || t('article.report.noExcerpt') }}
                </p>
              </details>
            </li>
          </ol>
          <p
            v-if="ids.length && !previewing && !previewPending && !available"
            class="mt-2 text-sm text-text-secondary"
          >
            {{ t('article.report.noContent') }}
          </p>
        </div>
      </div>
      <div v-if="error" role="alert" class="overlay-divider border-t pt-3 text-sm">
        {{ error }}
        <button class="ml-2 text-accent hover:underline" @click="openSettings">
          {{ t('article.report.settings') }}
        </button>
        <button
          v-if="!generating && !previewing"
          class="ml-2 text-accent hover:underline"
          @click="preview(ids, focus.trim())"
        >
          {{ t('article.report.retryPreview') }}
        </button>
      </div>
      <p
        v-if="generating"
        role="status"
        class="flex items-center gap-2 text-sm text-text-secondary"
      >
        <PhSparkle weight="duotone" :size="18" class="text-accent" />{{
          t('article.report.generating')
        }}
      </p>
      <section v-if="result" class="report-result space-y-5" data-testid="report-result">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="min-w-0">
            <h4 ref="resultTitle" tabindex="-1" class="overlay-focus-anchor text-xl font-semibold tracking-tight">
              {{ t('article.report.result') }}
            </h4>
            <p class="text-xs text-text-secondary">
              {{
                t('article.report.provenance', {
                  count: result.sources.length,
                  model: result.model,
                })
              }}
            </p>
          </div>
          <button type="button" class="overlay-button overlay-secondary" @click="copyReport">
            <PhCopy :size="16" />{{ t('article.report.copy') }}
          </button>
        </div>
        <p class="whitespace-pre-line leading-relaxed">{{ result.report.overview }}</p>
        <section
          v-for="(topic, index) in result.report.topics"
          :key="index"
          class="overlay-divider border-t pt-4"
        >
          <h5 class="mb-2 font-semibold">{{ topic.title }}</h5>
          <p class="whitespace-pre-line text-sm leading-relaxed">{{ topic.summary }}</p>
          <ul class="mt-3 space-y-2">
            <li
              v-for="citation in topic.citations"
              :key="`${citation.source_id}.${citation.passage_id}:${citation.quote}`"
              class="border-l-2 border-accent/40 pl-3"
            >
              <blockquote class="text-sm text-text-secondary">{{ citation.quote }}</blockquote>
              <button
                type="button"
                :disabled="!sourceByID(citation.source_id)?.url"
                class="inline-flex items-center gap-1 text-left text-xs text-accent enabled:hover:underline"
                @click="showSource(citation.source_id)"
              >
                [{{ citation.source_id }}.{{ citation.passage_id }}]
                {{ sourceByID(citation.source_id)?.title }}
                <PhArrowSquareOut
                  v-if="sourceByID(citation.source_id)?.url"
                  :size="12"
                  class="shrink-0"
                />
              </button>
              <p v-if="citation.heading" class="text-xs text-text-secondary">
                {{ citation.heading }}
              </p>
            </li>
          </ul>
        </section>
        <div v-if="result.report.reading_order.length">
          <h4 class="mb-2 font-semibold">{{ t('article.report.readingOrder') }}</h4>
          <ol class="space-y-2 text-sm">
            <li v-for="item in result.report.reading_order" :key="item.source_id">
              <button
                :disabled="!sourceByID(item.source_id)?.url"
                class="text-accent enabled:cursor-pointer enabled:hover:underline"
                @click="showSource(item.source_id)"
              >
                [{{ item.source_id }}] {{ sourceByID(item.source_id)?.title }}
              </button>
              <p class="mt-1 text-text-secondary">{{ item.reason }}</p>
            </li>
          </ol>
        </div>
        <div v-if="result.report.caveats.length">
          <h4 class="mb-2 font-semibold">{{ t('article.report.caveats') }}</h4>
          <ul class="list-disc space-y-1 pl-5 text-sm text-text-secondary">
            <li v-for="(item, index) in result.report.caveats" :key="index">{{ item }}</li>
          </ul>
        </div>
        <p class="text-xs text-text-secondary">{{ t('article.report.transient') }}</p>
        <details class="text-sm">
          <summary class="cursor-pointer font-medium">{{ t('article.report.sources') }}</summary>
          <ul class="mt-2 space-y-1 text-text-secondary">
            <li v-for="source in result.sources" :key="source.id">
              [{{ source.id }}] {{ source.title }} · {{ t(`article.report.${source.kind}`)
              }}{{ source.truncated ? ` · ${t('article.report.truncated')}` : '' }}
            </li>
          </ul>
        </details>
      </section>
    </div>
    <template #footer>
      <ModalFooter
        :secondary-button="{ label: generating ? t('article.report.stop') : t('common.close') }"
        :primary-button="{
          label: result ? t('article.report.regenerate') : t('article.report.generate'),
          loading: generating,
          disabled: !ids.length || previewing || previewPending || !available,
        }"
        @secondary-click="generating ? cancel() : emit('close')"
        @primary-click="generate(ids, Number(profile), focus)"
      />
    </template>
  </BaseModal>
</template>

<style scoped>
.report-result {
  max-width: 72ch;
  margin-inline: auto;
  overflow-wrap: anywhere;
}
</style>
