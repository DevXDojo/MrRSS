<script setup lang="ts">
import { withShortcut } from '@/composables/ui/shortcutBindings';
import { useI18n } from 'vue-i18n';
import { useSettings } from '@/composables/core/useSettings';
import { computed, nextTick, onMounted, onBeforeUnmount, ref, useTemplateRef } from 'vue';
import ArticleToolbarGroup from './ArticleToolbarGroup.vue';
import ArticleToolbarSettings from './ArticleToolbarSettings.vue';
import { parseToolbarLayout, toolbarActions } from '@/utils/articleToolbar';
import SiYuanIcon from '@/components/common/SiYuanIcon.vue';
import { useSiYuanExport } from '@/composables/article/useSiYuanExport';
import {
  PhArrowLeft,
  PhMagnifyingGlass,
  PhShareNetwork,
  PhCaretLeft,
  PhCaretRight,
  PhX,
  PhGlobe,
  PhArticle,
  PhCircle,
  PhStar,
  PhClockCountdown,
  PhArrowSquareOut,
  PhLinkSimple,
  PhTextT,
  PhTranslate,
  PhTextAa,
  PhArticleNyTimes,
  PhArrowClockwise,
  PhSlidersHorizontal,
  PhBookOpenText,
  PhSpinnerGap,
} from '@phosphor-icons/vue';
import type { Article } from '@/types/models';
import { copyArticleLink, copyArticleTitle } from '@/utils/clipboard';

const { t } = useI18n();
const { settings, fetchSettings } = useSettings();
const showToolbarSettings = ref(false);
const toolbar = useTemplateRef<HTMLElement>('toolbar');
const phone = ref(window.innerWidth < 768);
const compact = ref(window.innerWidth < 768);
const observer = new ResizeObserver(([entry]) => {
  phone.value = window.innerWidth < 768;
  compact.value = phone.value || entry.contentRect.width < 500;
});
onBeforeUnmount(() => observer.disconnect());

async function closeToolbarSettings() {
  showToolbarSettings.value = false;
  await nextTick();
  toolbar.value
    ?.querySelector<HTMLButtonElement>('[aria-haspopup="dialog"]')
    ?.focus({ preventScroll: true });
}
const { isExporting: isExportingToSiYuan, exportToSiYuan } = useSiYuanExport();

onMounted(async () => {
  // Observe the pane, as collapsing actions can change the toolbar's own height.
  if (toolbar.value?.parentElement) observer.observe(toolbar.value.parentElement);
  try {
    await fetchSettings();
  } catch (e) {
    console.error('Error loading settings:', e);
  }
});

interface Props {
  article: Article;
  showContent: boolean;
  showTranslations?: boolean;
  translationOnly?: boolean;
  canTranslateEntireArticle?: boolean;
  isTranslatingArticle?: boolean;
  isModal?: boolean;
  hasPrevious?: boolean;
  hasNext?: boolean;
  isLoadingContent?: boolean;
  isReadingModeLoading?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  showTranslations: true,
  translationOnly: false,
  canTranslateEntireArticle: false,
  isTranslatingArticle: false,
  isModal: false,
  isLoadingContent: false,
  isReadingModeLoading: false,
});

const availableActionIds = computed(() => {
  const features = {
    translation: props.showContent && settings.value.translation_enabled,
    obsidian: settings.value.obsidian_enabled,
    notion: settings.value.notion_enabled,
    zotero: settings.value.zotero_enabled,
    siyuan: settings.value.siyuan_enabled,
  };
  return toolbarActions
    .filter(({ id }) => !(id in features) || features[id as keyof typeof features])
    .map(({ id }) => id);
});
const shareData = computed(() => {
  if (typeof navigator.share !== 'function') return undefined;
  try {
    const url = new URL(props.article.url);
    if (!['http:', 'https:'].includes(url.protocol) || url.username || url.password) return undefined;
    return { title: props.article.title, url: url.href };
  } catch {
    return undefined;
  }
});

async function shareArticle() {
  if (!shareData.value) return;
  try {
    await navigator.share(shareData.value);
  } catch (error) {
    if (!(error instanceof DOMException && error.name === 'AbortError')) {
      window.showToast(t('article.toolbar.shareFailed'), 'error');
    }
  }
}

const visibleActions = computed(() =>
  parseToolbarLayout(phone.value ? '' : settings.value.article_toolbar_layout).filter(
    (item) => item.visible && availableActionIds.value.includes(item.id)
  )
);

// The actual reading pane can be narrow even in a wide desktop window.
const actionGroups = computed(() => {
  const actions = visibleActions.value;
  if (!compact.value) return [{ actions, overflow: false }];
  const primary = phone.value ? ['favorite', 'readLater'] : ['readingMode', 'favorite', 'readLater', 'browser'];
  return [
    { actions: actions.filter(({ id }) => primary.includes(id)), overflow: false },
    { actions: actions.filter(({ id }) => !primary.includes(id)), overflow: true },
  ];
});

defineEmits<{
  close: [];
  find: [];
  previous: [];
  next: [];
  toggleContentView: [];
  readingMode: [];
  toggleRead: [];
  toggleFavorite: [];
  toggleReadLater: [];
  openOriginal: [];
  toggleTranslations: [];
  setTranslationOnly: [value: boolean];
  translateEntireArticle: [];
  reloadContent: [];
  exportToObsidian: [];
  exportToNotion: [];
  exportToZotero: [];
}>();

async function copyLink(article: Article) {
  const success = await copyArticleLink(article.url);
  if (success) {
    window.showToast(t('common.toast.copiedToClipboard'), 'success');
  } else {
    window.showToast(t('common.errors.failedToCopy'), 'error');
  }
}

async function copyTitle(article: Article) {
  const success = await copyArticleTitle(article.title);
  if (success) {
    window.showToast(t('common.toast.copiedToClipboard'), 'success');
  } else {
    window.showToast(t('common.errors.failedToCopy'), 'error');
  }
}
</script>

<template>
  <div
    ref="toolbar"
    class="reader-toolbar flex min-h-10 shrink-0 items-center justify-between gap-2 border-b border-[var(--ui-line)] bg-bg-primary px-2 py-2 sm:px-4"
  >
    <!-- Modal mode: X button always visible -->
    <button
      v-if="isModal"
      class="toolbar-button"
      :title="withShortcut(t('common.close'), 'closeArticle')"
      @click="$emit('close')"
    >
      <PhX :size="20" class="sm:w-5 sm:h-5" />
    </button>
    <!-- Normal mode: Back button on mobile -->
    <button
      v-else
      class="toolbar-button md:hidden"
      :aria-label="t('common.back')"
      @click="$emit('close')"
    >
      <PhArrowLeft :size="18" class="sm:w-5 sm:h-5" />
    </button>
    <template v-if="phone && (hasPrevious || hasNext)">
      <button type="button" class="toolbar-button" :aria-label="t('article.navigation.previousArticle')"
        :disabled="!hasPrevious" @click="$emit('previous')">
        <PhCaretLeft :size="21" />
      </button>
      <button type="button" class="toolbar-button" :aria-label="t('article.navigation.nextArticle')"
        :disabled="!hasNext" @click="$emit('next')">
        <PhCaretRight :size="21" />
      </button>
    </template>
    <div
      class="article-tools ml-auto flex flex-wrap items-center justify-end gap-x-0.5 gap-y-1 sm:gap-x-1"
    >
      <ArticleToolbarGroup
        v-for="group in actionGroups"
        :key="Number(group.overflow)"
        :overflow="group.overflow"
      >
        <template v-if="phone && group.overflow">
          <button v-if="shareData" type="button" class="toolbar-button" :title="t('article.toolbar.shareArticle')" @click="shareArticle">
            <PhShareNetwork :size="19" />
          </button>
          <button v-if="showContent" type="button" class="toolbar-button" :title="t('common.findInPage.action')" @click="$emit('find')">
            <PhMagnifyingGlass :size="19" />
          </button>
        </template>
        <template v-for="action in group.actions" :key="action.id">
          <button
            v-if="action.id === 'readingMode'"
            class="toolbar-button disabled:opacity-50 disabled:cursor-not-allowed"
            :title="t('article.action.readingMode')"
            :aria-label="t('article.action.readingMode')"
            :disabled="isLoadingContent || isReadingModeLoading"
            :aria-busy="isReadingModeLoading"
            @click="$emit('readingMode')"
          >
            <PhSpinnerGap
              v-if="isReadingModeLoading"
              :size="18"
              class="animate-spin sm:w-5 sm:h-5"
            />
            <PhBookOpenText v-else :size="18" class="sm:w-5 sm:h-5" />
          </button>
          <button
            v-if="action.id === 'view'"
            class="toolbar-button"
            :title="
              withShortcut(
                showContent ? t('article.action.viewOriginal') : t('article.action.viewContent'),
                'toggleContentView'
              )
            "
            @click="$emit('toggleContentView')"
          >
            <PhGlobe v-if="showContent" :size="18" class="sm:w-5 sm:h-5" />
            <PhArticle v-else weight="duotone" :size="18" class="sm:w-5 sm:h-5" />
          </button>
          <template v-if="action.id === 'translation'">
            <button
              v-if="settings.translation_trigger_mode === 'manual'"
              type="button"
              class="toolbar-button disabled:opacity-50 disabled:cursor-not-allowed"
              :disabled="!canTranslateEntireArticle"
              :title="t('article.translation.translateEntireArticle')"
              :aria-label="t('article.translation.translateEntireArticle')"
              @click="$emit('translateEntireArticle')"
            >
              <PhSpinnerGap
                v-if="isTranslatingArticle"
                :size="18"
                class="animate-spin sm:w-5 sm:h-5"
              />
              <PhArticleNyTimes v-else weight="duotone" :size="18" class="sm:w-5 sm:h-5" />
            </button>
            <button
              type="button"
              class="toolbar-button"
              :aria-pressed="translationOnly"
              :aria-label="t('setting.content.translationOnlyMode')"
              :title="t('setting.content.translationOnlyMode')"
              @click="$emit('setTranslationOnly', !translationOnly)"
            >
              <PhTextAa :size="18" class="sm:w-5 sm:h-5" />
            </button>
            <button
              type="button"
              class="toolbar-button"
              :aria-pressed="showTranslations"
              :aria-label="t('setting.reading.showTranslations')"
              :title="
                showTranslations
                  ? t('setting.reading.hideTranslations')
                  : t('setting.reading.showTranslations')
              "
              @click="$emit('toggleTranslations')"
            >
              <PhTranslate
                :size="18"
                class="sm:w-5 sm:h-5"
                :weight="showTranslations ? 'fill' : 'regular'"
              />
            </button>
          </template>
          <button
            class="toolbar-button"
            :title="
              withShortcut(
                article.is_read ? t('article.action.markAsUnread') : t('article.action.markAsRead'),
                'toggleReadStatus'
              )
            "
            @click="$emit('toggleRead')"
            v-if="action.id === 'read'"
          >
            <PhCircle
              :size="18"
              class="sm:w-5 sm:h-5"
              :class="{ 'text-accent': !article.is_read }"
              :weight="article.is_read ? 'regular' : 'fill'"
            />
          </button>
          <button
            :class="[
              'toolbar-button',
              article.is_favorite
                ? 'text-yellow-500 hover:text-yellow-600'
                : 'hover:text-yellow-500',
            ]"
            :title="
              withShortcut(
                article.is_favorite
                  ? t('article.action.removeFromFavorite')
                  : t('article.toolbar.addToFavorite'),
                'toggleFavoriteStatus'
              )
            "
            @click="$emit('toggleFavorite')"
            v-if="action.id === 'favorite'"
          >
            <PhStar
              :size="18"
              class="sm:w-5 sm:h-5"
              :weight="article.is_favorite ? 'fill' : 'regular'"
            />
          </button>
          <button
            :class="[
              'toolbar-button',
              article.is_read_later ? 'text-blue-500 hover:text-blue-600' : 'hover:text-blue-500',
            ]"
            :title="
              withShortcut(
                article.is_read_later
                  ? t('article.action.removeFromReadLater')
                  : t('article.toolbar.addToReadLater'),
                'toggleReadLaterStatus'
              )
            "
            @click="$emit('toggleReadLater')"
            v-if="action.id === 'readLater'"
          >
            <PhClockCountdown
              :size="18"
              class="sm:w-5 sm:h-5"
              :weight="article.is_read_later ? 'fill' : 'regular'"
            />
          </button>
          <button
            class="toolbar-button"
            :title="withShortcut(t('article.action.openInBrowser'), 'openInBrowser')"
            @click="$emit('openOriginal')"
            v-if="action.id === 'browser'"
          >
            <PhArrowSquareOut :size="18" class="sm:w-5 sm:h-5" />
          </button>
          <button
            class="toolbar-button"
            :title="t('common.contextMenu.copyTitle')"
            :disabled="!article.title"
            :aria-label="t('common.contextMenu.copyTitle')"
            @click="copyTitle(article)"
            v-if="action.id === 'copyTitle'"
          >
            <PhTextT :size="18" class="sm:w-5 sm:h-5" />
          </button>
          <button
            class="toolbar-button"
            :title="t('common.contextMenu.copyLink')"
            :disabled="!article.url"
            :aria-label="t('common.contextMenu.copyLink')"
            @click="copyLink(article)"
            v-if="action.id === 'copyLink'"
          >
            <PhLinkSimple :size="18" class="sm:w-5 sm:h-5" />
          </button>
          <button
            class="toolbar-button"
            :title="t('article.action.reloadContent')"
            @click="$emit('reloadContent')"
            v-if="action.id === 'reload'"
          >
            <PhArrowClockwise :size="18" class="sm:w-5 sm:h-5" />
          </button>
          <button
            v-if="action.id === 'obsidian'"
            class="toolbar-button"
            :title="t('setting.plugins.obsidian.exportTo')"
            @click="$emit('exportToObsidian')"
          >
            <img
              src="/assets/plugin_icons/obsidian.svg"
              class="w-[18px] h-[18px] sm:w-5 sm:h-5"
              alt="Obsidian"
            />
          </button>
          <button
            v-if="action.id === 'notion'"
            class="toolbar-button"
            :title="t('setting.plugins.notion.exportTo')"
            @click="$emit('exportToNotion')"
          >
            <img
              src="/assets/plugin_icons/notion.svg"
              class="w-[18px] h-[18px] sm:w-5 sm:h-5"
              alt="Notion"
            />
          </button>
          <button
            v-if="action.id === 'zotero'"
            class="toolbar-button"
            :title="t('setting.plugins.zotero.exportTo')"
            @click="$emit('exportToZotero')"
          >
            <img
              src="/assets/plugin_icons/zotero.png"
              class="w-[18px] h-[18px] sm:w-5 sm:h-5"
              alt="Zotero"
            />
          </button>
          <button
            v-if="action.id === 'siyuan'"
            class="toolbar-button disabled:opacity-50 disabled:cursor-wait"
            :title="t('setting.plugins.siyuan.exportTo')"
            :disabled="isExportingToSiYuan"
            :aria-busy="isExportingToSiYuan"
            @click="exportToSiYuan(article.id)"
          >
            <SiYuanIcon class="w-[18px] h-[18px] sm:w-5 sm:h-5" />
          </button>
        </template>
        <button
          v-if="!phone && group === actionGroups.at(-1)"
          class="toolbar-button sm:ms-2 text-text-secondary"
          aria-haspopup="dialog"
          :aria-expanded="showToolbarSettings"
          :title="t('article.toolbar.customize')"
          :aria-label="t('article.toolbar.customize')"
          @click="showToolbarSettings = true"
        >
          <PhSlidersHorizontal weight="duotone" :size="18" class="sm:w-5 sm:h-5" />
        </button>
      </ArticleToolbarGroup>
    </div>
  </div>
  <Teleport to="body">
    <ArticleToolbarSettings
      v-if="showToolbarSettings"
      :available-actions="availableActionIds"
      :show-content="showContent"
      @close="closeToolbarSettings"
    />
  </Teleport>
</template>

<style scoped>
@media (width < 768px), (pointer: coarse) {
  .reader-toolbar {
    padding: 0.375rem;
  }

  .reader-toolbar .toolbar-button {
    width: 44px;
    height: 44px;
  }
}

@media (width < 768px) {
  .reader-toolbar {
    order: 1;
    padding: 0.25rem max(0.5rem, env(safe-area-inset-right)) calc(0.25rem + env(safe-area-inset-bottom)) max(0.5rem, env(safe-area-inset-left));
    border: 0;
    border-top: 1px solid var(--ui-line);
    gap: 0;
    justify-content: space-around;
  }
  .article-tools { display: contents; }
  .reader-toolbar .toolbar-button {
    margin: 0;
    flex: 1;
    max-width: 5rem;
  }
  .reader-toolbar .toolbar-button :deep(svg) {
    width: 1.3125rem;
    height: 1.3125rem;
  }
  .reader-toolbar .toolbar-button:disabled { opacity: 0.3; }
}
</style>
