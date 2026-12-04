<script setup lang="ts">
import { useAppStore } from '@/stores/app';
import { useAdvertisementsStore } from '@/stores/advertisements';
import PartnerAdvertisement from '@/components/common/PartnerAdvertisement.vue';
import '@/components/settings/styles.css';
import { useI18n } from 'vue-i18n';
import { computed, nextTick, ref, onMounted, onBeforeUnmount, useId, useTemplateRef, type Component } from 'vue';
import { System } from '@wailsio/runtime';
import GeneralTab from './settings/general/GeneralTab.vue';
import ReadingDisplayTab from './settings/reading/ReadingDisplayTab.vue';
import FeedsTab from './settings/feeds/FeedsTab.vue';
import ContentTab from './settings/content/ContentTab.vue';
import AITab from './settings/ai/AITab.vue';
import NetworkTab from './settings/network/NetworkTab.vue';
import PluginsTab from './settings/plugins/PluginsTab.vue';
import ShortcutsTab from './settings/shortcuts/ShortcutsTab.vue';
import RulesTab from './settings/rules/RulesTab.vue';
import StatisticsTab from './settings/statistics/StatisticsTab.vue';
import AboutTab from './settings/about/AboutTab.vue';
import DiscoverAllFeedsModal from './discovery/DiscoverAllFeedsModal.vue';
import {
  PhGear,
  PhSlidersHorizontal,
  PhBookOpen,
  PhRss,
  PhTextT,
  PhBrain,
  PhFunnel,
  PhGlobe,
  PhPuzzlePiece,
  PhKeyboard,
  PhChartBar,
  PhInfo,
  PhMagnifyingGlass,
  PhMoon,
  PhTextAa,
  PhTranslate,
  PhX,
} from '@phosphor-icons/vue';
import type { SettingsData, TabName } from '@/types/settings';
import type { ThemePreference } from '@/stores/app';
import { useSettings } from '@/composables/core/useSettings';
import { useAppUpdates } from '@/composables/core/useAppUpdates';
import { useFeedManagement } from '@/composables/feed/useFeedManagement';
import { useModalClose, LARGE_MODAL_Z_INDEX } from '@/composables/ui/useModalClose';
import { useDialogFocus } from '@/composables/ui/useDialogFocus';
import { provideSettingsEditorGuard } from '@/composables/ui/useSettingsEditorGuard';
import { parseShortcutSettings } from '@/composables/ui/shortcutBindings';
import { settingsTabLabels, shortcutSearchLabels } from '@/config/settingsSearch';
import {
  buildSettingsSearchIndex,
  buildSettingsSimilarityRequest,
  findSettings,
  type SettingsSearchResult,
} from '@/utils/settingsSearch';
import { useSettingsUsage } from '@/composables/core/useSettingsUsage';
import { useSettingsSimilarity } from '@/composables/core/useSettingsSimilarity';
import { articleTableColumns, parseArticleTableColumns } from '@/utils/articleTable';
import SettingsSearch from './settings/SettingsSearch.vue';

const store = useAppStore();
const advertisements = useAdvertisementsStore();
const { t } = useI18n();

interface Props {
  initialTab?: TabName;
}

const props = defineProps<Props>();

// Modal close handling; nested modals are placed above this layer automatically.
const { canLeave, editorOpen } = provideSettingsEditorGuard();
const modalRoot = useTemplateRef<HTMLElement>('modalRoot');
const settingsTitleId = useId();
const { zIndex: modalZIndex, isTop } = useModalClose(() => void requestClose(), LARGE_MODAL_Z_INDEX);
useDialogFocus(modalRoot, isTop);

// Use composables
const { settings, fetchSettings, applySettings } = useSettings();
const {
  updateInfo,
  checkingUpdates,
  downloadingUpdate,
  installingUpdate,
  downloadProgress,
  downloadProgressKnown,
  downloadBytesWritten,
  downloadTotalBytes,
  downloadErrorCode,
  checkForUpdates: handleCheckUpdates,
  downloadAndInstallUpdate: handleDownloadInstallUpdate,
} = useAppUpdates();
const {
  handleImportOPML,
  handleExportOPML,
  handleCleanupDatabase,
  handleAddFeed,
  handleEditFeed,
  handleDeleteFeed,
  handleBatchDelete,
  handleBatchMove,
  handleBatchAddTags,
  handleBatchSetImageMode,
  handleBatchUnsetImageMode,
} = useFeedManagement();

const emit = defineEmits<{
  close: [];
}>();

async function requestClose() {
  if (await canLeave()) emit('close');
}

const activeTab = ref<TabName | 'search'>(props.initialTab ?? 'search');
const showDiscoverAllModal = ref(false);
const settingsContentRef = ref<HTMLElement | null>(null);
const settingsNavigationRef = ref<HTMLElement | null>(null);
const searchQuery = ref('');
const navigationHint = ref('');
const fullSearch = ref<InstanceType<typeof SettingsSearch>>();

const tabIcons: Record<TabName, Component> = {
  general: PhSlidersHorizontal,
  reading: PhBookOpen,
  feeds: PhRss,
  content: PhTextT,
  ai: PhBrain,
  rules: PhFunnel,
  network: PhGlobe,
  plugins: PhPuzzlePiece,
  shortcuts: PhKeyboard,
  statistics: PhChartBar,
  about: PhInfo,
};

const tabs = Object.keys(settingsTabLabels) as TabName[];

const index = computed(() =>
  buildSettingsSearchIndex(
    settingsTabLabels,
    (key, language, params = {}) =>
      language ? t(key, params, { locale: language }) : t(key, params),
    System.IsDesktop(),
    parseShortcutSettings(settings.value.shortcuts)
  )
);
const usage = useSettingsUsage(new Set(index.value.map((result) => result.id)));
const selectedSuggestion = ref('');
const textResults = computed(() => {
  const now = Date.now();
  const matches = findSettings(
    index.value,
    searchQuery.value,
    (id) => usage.usageScore(id, now),
    settings.value
  );
  const suggestion = index.value.find((result) => result.id === selectedSuggestion.value);
  return suggestion
    ? [suggestion, ...matches.filter((result) => result.id !== suggestion.id)]
    : matches;
});
const similarityRequest = computed(() =>
  activeTab.value !== 'search' || textResults.value.length
    ? null
    : buildSettingsSimilarityRequest(index.value, searchQuery.value)
);
const { matchId, searching } = useSettingsSimilarity(similarityRequest);
const results = computed(() => {
  if (textResults.value.length || !matchId.value) return textResults.value;
  const match = index.value.find((entry) => entry.id === matchId.value);
  return match ? [match] : [];
});

const beginnerQuestions = {
  'feeds:setting.feed.addFeed': { key: 'setting.search.askAddFeed', icon: PhRss },
  'content:setting.content.translationProvider': {
    key: 'setting.search.askTranslationFailure',
    icon: PhTranslate,
    rankByQuery: true,
  },
  'ai:setting.ai.addProfile': { key: 'setting.search.askAIConfiguration', icon: PhBrain },
  'reading:setting.typography.contentFontSize': {
    key: 'setting.search.askFontSize',
    icon: PhTextAa,
  },
};
const scenarioQuestions: Record<string, { key: string; icon: Component; rankByQuery?: boolean }> = {
  ...beginnerQuestions,
  'general:setting.general.theme': { key: 'setting.search.askTheme', icon: PhMoon },
  'content:setting.content.enableTranslation': {
    key: 'setting.search.askTranslation',
    icon: PhTranslate,
  },
  'reading:setting.reading.rememberArticlePosition': {
    key: 'setting.search.askReadingPosition',
    icon: PhBookOpen,
  },
  'reading:setting.reading.showArticlePreviewImages': {
    key: 'setting.search.askPreviewImages',
    icon: PhBookOpen,
  },
  'general:setting.update.autoUpdateInterval': {
    key: 'setting.search.askRefreshFrequency',
    icon: PhRss,
  },
  'general:setting.database.mediaCacheEnabled': {
    key: 'setting.search.askOfflineImages',
    icon: PhBookOpen,
  },
  'reading:setting.feed.enableFullTextFetch': {
    key: 'setting.search.askFullText',
    icon: PhTextT,
  },
  'network:setting.network.enableProxy': {
    key: 'setting.search.askProxy',
    icon: PhGlobe,
  },
};

const recurringIds = usage.frequentIds(Date.now());
const suggestionGroups = computed(() => {
  const recurring = recurringIds.flatMap((id) => {
    const result = index.value.find((entry) => entry.id === id);
    return result ? [result] : [];
  });
  const personalQuestionIds = recurring
    .filter(({ id }) => scenarioQuestions[id])
    .slice(0, 2)
    .map(({ id }) => id);
  const questionIds = [
    ...new Set([...personalQuestionIds, ...Object.keys(beginnerQuestions)]),
  ].slice(0, 4);
  const questions = questionIds.map((id) => {
    const { key, icon } = scenarioQuestions[id];
    const promptKey =
      key === 'setting.search.askTheme' && settings.value.theme === 'dark'
        ? 'setting.search.askFollowSystem'
        : key;
    return { id, title: t(promptKey), icon };
  });
  const shortcuts = recurring
    .filter(({ id }) => !questionIds.includes(id))
    .slice(0, 2)
    .map(({ id, label, path, tab }) => ({
      id,
      title: label,
      subtitle: index.value.some((entry) => entry.id !== id && entry.label === label)
        ? path
        : t(settingsTabLabels[tab]),
      icon: tabIcons[tab],
    }));

  return [
    { label: t('setting.search.suggestions'), items: questions, kind: 'question' as const },
    ...(shortcuts.length
      ? [{ label: t('setting.search.frequent'), items: shortcuts, kind: 'shortcut' as const }]
      : []),
  ];
});

function setQuery(query: string) {
  selectedSuggestion.value = '';
  searchQuery.value = query;
}

async function useSuggestion(id: string, question?: string) {
  if (question === undefined) {
    const result = index.value.find((entry) => entry.id === id);
    if (result) await selectSearchResult(result);
    return;
  }
  searchQuery.value = question;
  selectedSuggestion.value = scenarioQuestions[id]?.rankByQuery ? '' : id;
  await nextTick();
  fullSearch.value?.focus();
}

let navigation: AbortController | undefined;
let highlighted: HTMLElement | undefined;
let highlightTimeout: ReturnType<typeof setTimeout> | undefined;
let navigationResizeObserver: ResizeObserver | undefined;

function clearNavigation() {
  navigation?.abort();
  highlighted?.removeAttribute('data-settings-search-match');
  highlighted = undefined;
  clearTimeout(highlightTimeout);
  navigationHint.value = '';
}

function revealActiveTab() {
  settingsNavigationRef.value?.querySelector('[aria-current="page"]')?.scrollIntoView?.({
    block: 'nearest',
    inline: 'nearest',
  });
}

async function selectSettingsTab(tab: TabName | 'search', focusSearch = false) {
  if (tab === activeTab.value) {
    if (focusSearch) fullSearch.value?.focus();
    return true;
  }
  if (!(await canLeave())) return false;
  clearNavigation();
  activeTab.value = tab;
  await nextTick();
  revealActiveTab();
  settingsContentRef.value?.scrollTo({ top: 0, behavior: 'instant' });
  if (focusSearch) fullSearch.value?.focus();
  return true;
}

function onSettingsKeydown(event: KeyboardEvent) {
  if (
    event.defaultPrevented ||
    event.isComposing ||
    !isTop() ||
    editorOpen.value ||
    event.ctrlKey === event.metaKey ||
    event.altKey ||
    event.shiftKey ||
    event.key.toLowerCase() !== 'f'
  ) return;
  event.preventDefault();
  if (!event.repeat) void selectSettingsTab('search', true);
}

async function focusTickerSettings() {
  if (!(await selectSettingsTab('general'))) return;
  const target = settingsContentRef.value?.querySelector<HTMLElement>('#desktop-ticker-settings');
  target?.scrollIntoView({ behavior: 'smooth', block: 'start' });
  target?.focus({ preventScroll: true });
}
defineExpose({ focusTickerSettings });

function visibleTarget(id: string) {
  const target = settingsContentRef.value?.querySelector<HTMLElement>(
    '[data-setting-id="' + CSS.escape(id) + '"]'
  );
  return target?.getClientRects().length ? target : undefined;
}

function waitForTarget(id: string, signal: AbortSignal): Promise<HTMLElement | undefined> {
  const content = settingsContentRef.value;
  if (!content || signal.aborted) return Promise.resolve(undefined);

  return new Promise((resolve) => {
    function finish(target?: HTMLElement) {
      observer.disconnect();
      clearTimeout(timeout);
      signal.removeEventListener('abort', abort);
      resolve(target);
    }
    const abort = () => finish();
    const observer = new MutationObserver(() => {
      const target = visibleTarget(id);
      if (target) finish(target);
    });
    const timeout = setTimeout(abort, 1200);

    signal.addEventListener('abort', abort, { once: true });
    observer.observe(content, {
      childList: true,
      subtree: true,
      attributes: true,
      attributeFilter: ['hidden', 'style', 'class'],
    });
  });
}

async function selectSearchResult(result: SettingsSearchResult) {
  clearNavigation();
  const request = new AbortController();
  navigation = request;
  activeTab.value = result.tab;
  await nextTick();
  if (request.signal.aborted) return;
  revealActiveTab();

  let target = result.target ? visibleTarget(result.target) : undefined;
  if (!target && result.target && result.entry.waitForTarget) {
    target = await waitForTarget(result.target, request.signal);
  }
  if (request.signal.aborted) return;

  if (!target && result.entry.id !== 'tab') {
    target = result.fallback.map(visibleTarget).find(Boolean);
    const targetId = target?.dataset.settingId;
    const control = targetId
      ? index.value.find((item) => item.tab === result.tab && item.target === targetId)
      : undefined;
    navigationHint.value = control
      ? t('setting.search.targetControlHint', { setting: result.label, control: control.label })
      : t('setting.search.targetHint', { setting: result.label, path: result.path });
    await nextTick();
  }
  if (request.signal.aborted) return;

  if (!target) {
    settingsContentRef.value?.scrollTo({ top: 0, behavior: 'instant' });
    settingsContentRef.value?.focus({ preventScroll: true });
    return;
  }
  if (!target.matches('button, a[href], [tabindex]')) target.tabIndex = -1;
  const focusTarget = target.matches(':disabled') ? settingsContentRef.value : target;
  focusTarget?.focus({ preventScroll: true });
  target.scrollIntoView({ block: 'center' });
  target.setAttribute('data-settings-search-match', 'true');
  highlighted = target;
  highlightTimeout = setTimeout(() => target.removeAttribute('data-settings-search-match'), 1600);
}

function updateSettings(updated: SettingsData) {
  const previous = settings.value;
  const customDays =
    previous.auto_mark_read_days !== updated.auto_mark_read_days &&
    Boolean(visibleTarget('setting.reading.autoMarkReadCustomDays'));
  const ids = index.value
    .filter(({ tab, entry }) => tab === activeTab.value && entry.setting)
    .filter(({ entry }) => {
      const keys = typeof entry.setting === 'string' ? [entry.setting] : (entry.setting ?? []);
      if (keys.includes('auto_mark_read_days')) {
        const isCustomField = entry.label === 'setting.reading.autoMarkReadCustomDays';
        if (customDays !== isCustomField) return false;
      }
      return keys.some((key) => !Object.is(previous[key], updated[key]));
    })
    .map(({ id }) => id);

  if (previous.shortcuts !== updated.shortcuts) {
    const oldShortcuts = parseShortcutSettings(previous.shortcuts);
    const newShortcuts = parseShortcutSettings(updated.shortcuts);
    const keys = Object.keys(shortcutSearchLabels) as Array<keyof typeof shortcutSearchLabels>;
    for (const key of keys) {
      if (oldShortcuts[key] !== newShortcuts[key]) ids.push('shortcuts:shortcut.' + key);
    }
  }
  if (previous.article_table_columns !== updated.article_table_columns) {
    const oldColumns = parseArticleTableColumns(previous.article_table_columns);
    const newColumns = parseArticleTableColumns(updated.article_table_columns);
    for (const column of articleTableColumns) {
      if (oldColumns.includes(column) !== newColumns.includes(column)) {
        ids.push('reading:tableColumn.' + column);
      }
    }
  }

  settings.value = updated;
  if (ids.length) usage.record(ids);
}

function recordSettingAction(event: MouseEvent) {
  if (activeTab.value === 'search' || !(event.target instanceof Element)) return;
  const action = event.target.closest('button, a[href]');
  const id = action?.closest<HTMLElement>('[data-setting-id]')?.dataset.settingId;
  if (!id) return;

  const result = index.value.find((item) => item.id === activeTab.value + ':' + id);
  if (
    result &&
    !result.entry.setting &&
    !result.entry.groupOnly &&
    !id.startsWith('shortcut.') &&
    !id.startsWith('tableColumn.')
  ) {
    usage.record([result.id]);
  }
}

onBeforeUnmount(() => {
  clearNavigation();
  navigationResizeObserver?.disconnect();
});

onMounted(async () => {
  const rail = settingsNavigationRef.value?.parentElement;
  if (rail && typeof ResizeObserver !== 'undefined') {
    navigationResizeObserver = new ResizeObserver(revealActiveTab);
    navigationResizeObserver.observe(rail);
  }
  if (activeTab.value === 'search' && isTop()) fullSearch.value?.focus();
  try {
    const data = await fetchSettings();
    applySettings(data, (theme: string) => store.setTheme(theme as ThemePreference));
  } catch (e) {
    console.error('Error loading settings:', e);
  }
});

function handleDiscoverAll() {
  showDiscoverAllModal.value = true;
}
</script>

<template>
  <div
    ref="modalRoot"
    class="fixed inset-0 flex items-center justify-center bg-black/50 backdrop-blur-sm"
    :style="{ zIndex: modalZIndex }"
    data-modal-open="true"
    data-settings-modal="true"
    @click.self="requestClose"
    @keydown="onSettingsKeydown"
  >
    <div
      class="settings-window bg-bg-primary w-full min-w-0 max-w-5xl h-full sm:h-[800px] sm:max-h-[90vh] flex flex-col rounded-none sm:rounded-2xl shadow-2xl border border-border overflow-hidden animate-fade-in m-0 sm:mx-4 sm:my-4"
      role="dialog"
      tabindex="-1"
      aria-modal="true"
      :aria-labelledby="settingsTitleId"
      :inert="editorOpen"
    >
      <div
        class="settings-header grid min-h-[3.25rem] grid-cols-[minmax(0,1fr)_auto] sm:grid-cols-[minmax(0,1fr)_minmax(12rem,20rem)_minmax(0,1fr)] items-center gap-2 border-b border-border px-4 py-2 shrink-0"
      >
        <h3 :id="settingsTitleId" class="m-0 flex items-center gap-2 justify-self-start text-base font-semibold">
          <PhGear :size="18" weight="fill" class="text-text-secondary" aria-hidden="true" />
          {{ t('setting.tab.settingsTitle') }}
        </h3>
        <button
          v-if="activeTab !== 'search'"
          type="button"
          class="settings-search flex min-h-8 w-full min-w-0 items-center gap-2 justify-self-center rounded-md border border-border bg-bg-secondary px-2.5 text-left text-sm text-text-secondary transition-colors hover:border-accent focus-visible:border-accent"
          aria-keyshortcuts="Control+F Meta+F"
          @click="selectSettingsTab('search', true)"
        >
          <PhMagnifyingGlass :size="16" class="shrink-0" />
          <span>{{ t('setting.search.placeholder') }}</span>
        </button>
        <button
          type="button"
          class="flex size-8 cursor-pointer items-center justify-center justify-self-end col-start-2 row-start-1 sm:col-start-3 rounded-md text-text-secondary transition-colors hover:bg-bg-tertiary hover:text-text-primary"
          :aria-label="t('common.close')"
          :title="t('common.close')"
          @click="requestClose"
        >
          <PhX :size="18" />
        </button>
      </div>

      <div class="flex flex-col sm:flex-row flex-1 min-h-0 min-w-0 overflow-hidden">
        <!-- Sidebar Navigation -->
        <div
          class="settings-rail w-full shrink-0 overflow-x-auto border-b border-border sm:w-40 sm:overflow-x-hidden sm:overflow-y-auto sm:border-r sm:border-b-0 lg:w-46"
        >
          <nav
            ref="settingsNavigationRef"
            class="flex w-max gap-1 p-2 sm:block sm:w-full sm:space-y-0.5 sm:p-3"
            :aria-label="t('setting.tab.settingsTitle')"
          >
            <button
              type="button"
              :class="['sidebar-tab-btn', activeTab === 'search' && 'active']"
              :aria-current="activeTab === 'search' ? 'page' : undefined"
              @click="selectSettingsTab('search', true)"
            >
              <PhMagnifyingGlass :size="16" />
              <span>{{ t('setting.search.tab') }}</span>
            </button>
            <div
              aria-hidden="true"
              class="mx-1 my-1 w-px shrink-0 bg-border sm:mx-2 sm:my-2 sm:h-px sm:w-auto"
            />
            <button
              v-for="tab in tabs"
              :key="tab"
              type="button"
              :class="['sidebar-tab-btn', activeTab === tab && 'active']"
              :aria-current="activeTab === tab ? 'page' : undefined"
              @click="selectSettingsTab(tab)"
            >
              <component :is="tabIcons[tab]" :size="16" />
              <span>{{ t(settingsTabLabels[tab]) }}</span>
            </button>
          </nav>
        </div>

        <!-- Content Area -->
        <div
          ref="settingsContentRef"
          class="overlay-focus-anchor settings-content min-h-0 min-w-0 flex-1 overflow-x-hidden overflow-y-auto p-3 sm:px-6 sm:py-5 scroll-smooth overscroll-contain"
          :class="{ 'settings-content-glow': activeTab === 'search' || activeTab === 'about' }"
          tabindex="-1"
          data-settings-content
          @click.capture="recordSettingAction"
        >
          <h2 v-if="activeTab !== 'search' && activeTab !== 'statistics' && activeTab !== 'about'" class="settings-page-title">
            {{ t(settingsTabLabels[activeTab]) }}
          </h2>
          <SettingsSearch
            v-show="activeTab === 'search'"
            ref="fullSearch"
            :model-value="searchQuery"
            :results="results"
            :searching="searching"
            :suggestion-groups="suggestionGroups"
            @update:model-value="setQuery"
            @select="selectSearchResult"
            @suggest="useSuggestion"
          />
          <p
            v-if="navigationHint"
            role="status"
            class="sticky top-0 z-10 mb-4 rounded-lg border border-border bg-bg-secondary p-3 text-sm text-text-secondary"
          >
            {{ navigationHint }}
          </p>
          <div
            v-if="activeTab !== 'search' && advertisements.visibleAds.length"
            class="mb-4 space-y-4 sm:mb-6 sm:space-y-6"
          >
            <PartnerAdvertisement v-for="ad in advertisements.visibleAds" :key="ad.id" :ad="ad" />
          </div>
          <GeneralTab
            v-if="activeTab === 'general'"
            :settings="settings"
            @update:settings="updateSettings"
          />

          <ReadingDisplayTab
            v-if="activeTab === 'reading'"
            :settings="settings"
            @update:settings="updateSettings"
          />

          <FeedsTab
            v-if="activeTab === 'feeds'"
            :settings="settings"
            @import-opml="handleImportOPML"
            @export-opml="handleExportOPML"
            @cleanup-database="handleCleanupDatabase"
            @add-feed="handleAddFeed"
            @edit-feed="handleEditFeed"
            @delete-feed="handleDeleteFeed"
            @batch-delete="handleBatchDelete"
            @batch-move="handleBatchMove"
            @batch-add-tags="handleBatchAddTags"
            @batch-set-image-mode="handleBatchSetImageMode"
            @batch-unset-image-mode="handleBatchUnsetImageMode"
            @discover-all="handleDiscoverAll"
            @update:settings="updateSettings"
          />

          <ContentTab
            v-if="activeTab === 'content'"
            :settings="settings"
            @update:settings="updateSettings"
          />

          <AITab v-if="activeTab === 'ai'" :settings="settings" @update:settings="updateSettings" />

          <NetworkTab
            v-if="activeTab === 'network'"
            :settings="settings"
            @update:settings="updateSettings"
          />

          <PluginsTab
            v-if="activeTab === 'plugins'"
            :settings="settings"
            @update:settings="updateSettings"
          />

          <RulesTab
            v-if="activeTab === 'rules'"
            :settings="settings"
            @update:settings="updateSettings"
          />

          <ShortcutsTab
            v-if="activeTab === 'shortcuts'"
            :settings="settings"
            @update:settings="updateSettings"
          />

          <StatisticsTab v-if="activeTab === 'statistics'" />

          <AboutTab
            v-if="activeTab === 'about'"
            :update-info="updateInfo"
            :checking-updates="checkingUpdates"
            :downloading-update="downloadingUpdate"
            :installing-update="installingUpdate"
            :download-progress="downloadProgress"
            :download-progress-known="downloadProgressKnown"
            :download-bytes-written="downloadBytesWritten"
            :download-total-bytes="downloadTotalBytes"
            :download-error-code="downloadErrorCode"
            @check-updates="handleCheckUpdates"
            @download-install-update="handleDownloadInstallUpdate"
          />
        </div>
      </div>
    </div>
  </div>

  <!-- Discover All Feeds Modal (Teleported to body) -->
  <Teleport to="body">
    <DiscoverAllFeedsModal :show="showDiscoverAllModal" @close="showDiscoverAllModal = false" />
  </Teleport>
</template>

<style scoped>
@reference "../../style.css";
.settings-window {
  --settings-canvas: color-mix(in srgb, var(--bg-secondary) 98%, var(--accent-color));
  --settings-rail: color-mix(in srgb, var(--settings-canvas) 66%, var(--bg-tertiary));
  --settings-inset: color-mix(in srgb, var(--settings-canvas) 74%, var(--bg-primary));
  --settings-divider: color-mix(in srgb, var(--border-color) 68%, var(--bg-primary));
  --settings-row-inline: 0.875rem;
  --ui-control-height: 2rem;
  --ui-radius-control: 0.5rem;
  --ui-radius-surface: 0.75rem;
  --setting-field-width: min(10.5rem, 43vw);
  --setting-number-width: min(7.25rem, 43vw);
  --setting-editor-width: 62%;
  --setting-list-row-height: 2.875rem;
  --setting-row-height: 2.75rem;
  --setting-sub-row-height: 2.5rem;
  --setting-row-padding: 0.375rem;
}

.settings-rail {
  background: var(--settings-rail);
}

.settings-page-title {
  @apply mb-4 text-xl font-semibold tracking-tight text-text-primary sm:text-2xl;
}

.settings-window :deep(.select-trigger),
.settings-window :deep(.btn-secondary),
.settings-window :deep(.btn-primary),
.settings-window :deep(.btn-danger),
.settings-window :deep(.input-field:not(textarea)) {
  padding-block: 0.25rem;
}

.settings-window :deep(:is(.setting-item-action:not(.setting-item-action-column), .sub-setting-item-action:not(.setting-item-action-editor)) > :is(.select-container, input.input-field, .ai-profile-selector):not(.setting-numeric-field)) {
  width: var(--setting-field-width);
}

.settings-window :deep(.setting-numeric-field) {
  width: var(--setting-number-width);
}

.settings-window :deep(.ai-profile-selector .select-container) {
  width: 100%;
}

.settings-window :deep(.btn-secondary > svg),
.settings-window :deep(.btn-primary > svg),
.settings-window :deep(.btn-danger > svg) {
  width: 1rem;
  height: 1rem;
  flex-shrink: 0;
}

.sidebar-tab-btn {
  @apply relative flex min-h-9 w-auto cursor-pointer items-center gap-2 rounded-lg bg-transparent px-3 py-1.5 text-sm font-medium whitespace-nowrap text-text-secondary transition-colors sm:w-full;
}

.sidebar-tab-btn:hover {
  background-color: rgba(128, 128, 128, 0.1);
  color: var(--text-primary);
}

.sidebar-tab-btn.active {
  @apply text-accent font-semibold;
  background-color: color-mix(in srgb, var(--accent-color) 11%, var(--settings-rail));
}

.sidebar-tab-btn.active::before {
  content: '';
  position: absolute;
  inset-inline-start: 0;
  inset-block: 0.5rem;
  width: 2px;
  border-radius: 2px;
  background: var(--accent-color);
}

.settings-content {
  container: settings-pane / inline-size;
  overflow-anchor: none;
  scroll-padding-block: 0.75rem;
  background: var(--settings-canvas);
}

.settings-content-glow {
  position: relative;
  isolation: isolate;
  background-image: radial-gradient(
    ellipse at 100% 0%,
    color-mix(in srgb, var(--accent-color) 13%, transparent),
    transparent 62%
  );
}

.settings-content-glow::before {
  content: '';
  position: absolute;
  z-index: -1;
  inset: 0;
  pointer-events: none;
  background: repeating-radial-gradient(
    ellipse at 103% -27%,
    transparent 0 27px,
    color-mix(in srgb, var(--accent-color) 13%, transparent) 28px 29px
  );
  mask-image: radial-gradient(ellipse at 100% 0%, black 5%, transparent 70%);
}

@media (max-width: 639px) {
  .settings-window {
    --setting-field-width: min(10.5rem, 38vw);
    --settings-row-inline: 0.625rem;
  }

  .settings-search {
    grid-column: 1 / -1;
    grid-row: 2;
  }
}

@media (pointer: coarse) {
  .settings-window {
    --ui-control-height: 2.75rem;
    --setting-sub-row-height: 2.75rem;
  }

  .sidebar-tab-btn {
    min-height: 2.75rem;
  }
}

:deep([data-settings-search-match='true']) {
  outline: 2px solid var(--accent-color);
  outline-offset: -2px;
  border-radius: var(--ui-radius-control);
  transition: outline-color 0.2s ease;
}

.btn-primary {
  @apply bg-accent text-white border-none px-5 py-2.5 rounded-lg cursor-pointer font-semibold hover:bg-accent-hover transition-colors;
}

.animate-fade-in {
  animation: modalFadeIn 0.3s cubic-bezier(0.16, 1, 0.3, 1);
}

@keyframes modalFadeIn {
  from {
    transform: translateY(-20px);
    opacity: 0;
  }
  to {
    transform: translateY(0);
    opacity: 1;
  }
}

@media (prefers-reduced-motion: reduce) {
  .animate-fade-in { animation: none; }
  .settings-content { scroll-behavior: auto; }
}
</style>
