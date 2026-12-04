<script setup lang="ts">
import { withShortcut } from '@/composables/ui/shortcutBindings';
import { useI18n } from 'vue-i18n';
import { useSettings } from '@/composables/core/useSettings';
import { computed, nextTick, onMounted, ref, useTemplateRef } from 'vue';
import ArticleToolbarSettings from './ArticleToolbarSettings.vue';
import { parseToolbarLayout, toolbarActions } from '@/utils/articleToolbar';
import SiYuanIcon from '@/components/common/SiYuanIcon.vue';
import { useSiYuanExport } from '@/composables/article/useSiYuanExport';
import {
  PhArrowLeft,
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
const toolbarSettingsButton = useTemplateRef<HTMLButtonElement>('toolbarSettingsButton');

async function closeToolbarSettings() {
  showToolbarSettings.value = false;
  await nextTick();
  toolbarSettingsButton.value?.focus({ preventScroll: true });
}
const { isExporting: isExportingToSiYuan, exportToSiYuan } = useSiYuanExport();

onMounted(async () => {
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
const visibleActions = computed(() =>
  parseToolbarLayout(settings.value.article_toolbar_layout)
    .filter((item) => item.visible && availableActionIds.value.includes(item.id))
);

defineEmits<{
  close: [];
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
    class="flex min-h-10 shrink-0 items-center justify-between gap-2 border-b border-border bg-bg-primary px-2 py-1.5 sm:px-4 sm:py-2"
  >
    <!-- Modal mode: X button always visible -->
    <button
      v-if="isModal"
      class="flex items-center gap-1.5 sm:gap-2 text-text-secondary hover:text-text-primary text-sm sm:text-base"
      :title="withShortcut(t('common.close'), 'closeArticle')"
      @click="$emit('close')"
    >
      <PhX :size="20" class="sm:w-5 sm:h-5" />
    </button>
    <!-- Normal mode: Back button on mobile -->
    <button
      v-else
      class="md:hidden flex items-center gap-1.5 sm:gap-2 text-text-secondary hover:text-text-primary text-sm sm:text-base"
      @click="$emit('close')"
    >
      <PhArrowLeft :size="18" class="sm:w-5 sm:h-5" />
      <span class="hidden xs:inline">{{ t('common.back') }}</span>
    </button>
    <div class="ml-auto flex flex-wrap justify-end gap-x-0.5 gap-y-1 sm:gap-x-2">
      <template v-for="action in visibleActions" :key="action.id">
        <button
          v-if="action.id === 'readingMode'"
          class="action-btn disabled:opacity-50 disabled:cursor-not-allowed"
          :title="t('article.action.readingMode')"
          :aria-label="t('article.action.readingMode')"
          :disabled="isLoadingContent || isReadingModeLoading"
          :aria-busy="isReadingModeLoading"
          @click="$emit('readingMode')"
        >
          <PhSpinnerGap v-if="isReadingModeLoading" :size="18" class="animate-spin sm:w-5 sm:h-5" />
          <PhBookOpenText v-else :size="18" class="sm:w-5 sm:h-5" />
        </button>
        <button
          v-if="action.id === 'view'"
          class="action-btn"
          :title="
            withShortcut(
              showContent ? t('article.action.viewOriginal') : t('article.action.viewContent'),
              'toggleContentView'
            )
          "
          @click="$emit('toggleContentView')"
        >
          <PhGlobe v-if="showContent" :size="18" class="sm:w-5 sm:h-5" />
          <PhArticle v-else :size="18" class="sm:w-5 sm:h-5" />
        </button>
        <template v-if="action.id === 'translation'">
          <button
            v-if="settings.translation_trigger_mode === 'manual'"
            type="button"
            class="action-btn disabled:opacity-50 disabled:cursor-not-allowed"
            :disabled="!canTranslateEntireArticle"
            :title="t('article.translation.translateEntireArticle')"
            :aria-label="t('article.translation.translateEntireArticle')"
            @click="$emit('translateEntireArticle')"
          >
            <PhSpinnerGap v-if="isTranslatingArticle" :size="18" class="animate-spin sm:w-5 sm:h-5" />
            <PhArticleNyTimes v-else :size="18" class="sm:w-5 sm:h-5" />
          </button>
          <button
            type="button"
            class="action-btn"
            :class="{ 'text-accent': translationOnly }"
            :aria-pressed="translationOnly"
            :aria-label="t('setting.content.translationOnlyMode')"
            :title="t('setting.content.translationOnlyMode')"
            @click="$emit('setTranslationOnly', !translationOnly)"
          >
            <PhTextAa :size="18" class="sm:w-5 sm:h-5" />
          </button>
          <button
            type="button"
            class="action-btn"
            :aria-pressed="showTranslations"
            :aria-label="t('setting.reading.showTranslations')"
            :title="
              showTranslations
                ? t('setting.reading.hideTranslations')
                : t('setting.reading.showTranslations')
            "
            @click="$emit('toggleTranslations')"
          >
            <PhTranslate :size="18" class="sm:w-5 sm:h-5" :weight="showTranslations ? 'fill' : 'regular'" />
          </button>
        </template>
        <button
          class="action-btn"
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
            'action-btn',
            article.is_favorite ? 'text-yellow-500 hover:text-yellow-600' : 'hover:text-yellow-500',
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
            'action-btn',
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
          class="action-btn"
          :title="withShortcut(t('article.action.openInBrowser'), 'openInBrowser')"
          @click="$emit('openOriginal')"
          v-if="action.id === 'browser'"
        >
          <PhArrowSquareOut :size="18" class="sm:w-5 sm:h-5" />
        </button>
        <button
          class="action-btn"
          :title="t('common.contextMenu.copyTitle')"
          :disabled="!article.title"
          :aria-label="t('common.contextMenu.copyTitle')"
          @click="copyTitle(article)"
          v-if="action.id === 'copyTitle'"
        >
          <PhTextT :size="18" class="sm:w-5 sm:h-5" />
        </button>
        <button
          class="action-btn"
          :title="t('common.contextMenu.copyLink')"
          :disabled="!article.url"
          :aria-label="t('common.contextMenu.copyLink')"
          @click="copyLink(article)"
          v-if="action.id === 'copyLink'"
        >
          <PhLinkSimple :size="18" class="sm:w-5 sm:h-5" />
        </button>
        <button
          class="action-btn"
          :title="t('article.action.reloadContent')"
          @click="$emit('reloadContent')"
          v-if="action.id === 'reload'"
        >
          <PhArrowClockwise :size="18" class="sm:w-5 sm:h-5" />
        </button>
        <button
          v-if="action.id === 'obsidian'"
          class="action-btn"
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
          class="action-btn"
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
          class="action-btn"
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
          class="action-btn disabled:opacity-50 disabled:cursor-wait"
          :title="t('setting.plugins.siyuan.exportTo')"
          :disabled="isExportingToSiYuan"
          :aria-busy="isExportingToSiYuan"
          @click="exportToSiYuan(article.id)"
        >
          <SiYuanIcon class="w-[18px] h-[18px] sm:w-5 sm:h-5" />
        </button>
      </template>
      <button
        ref="toolbarSettingsButton"
        class="action-btn"
        aria-haspopup="dialog"
        :title="t('article.toolbar.customize')"
        :aria-label="t('article.toolbar.customize')"
        @click="showToolbarSettings = true"
      >
        <PhSlidersHorizontal :size="18" class="sm:w-5 sm:h-5" />
      </button>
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
@reference "../../style.css";
.action-btn {
  @apply text-lg sm:text-xl cursor-pointer text-text-secondary p-1 sm:p-1.5 rounded-md transition-colors hover:bg-bg-tertiary hover:text-text-primary;
}
</style>
