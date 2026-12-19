<script setup lang="ts">
import { useI18n } from 'vue-i18n';
import {
  PhArrowClockwise,
  PhCheckCircle,
  PhCircle,
  PhList,
  PhSortAscending,
  PhSortDescending,
  PhTextT,
  PhTextTSlash,
} from '@phosphor-icons/vue';
import type { MediaTypeFilter } from '../types';
import type { ArticleSortOrder } from '@/stores/app';

interface Props {
  isSidebarOpen?: boolean;
  title: string;
  isRefreshing: boolean;
  showTextOverlay: boolean;
  showOnlyUnread: boolean;
  mediaType: MediaTypeFilter;
  sortOrder: ArticleSortOrder;
}

defineProps<Props>();

const emit = defineEmits<{
  toggleSidebar: [];
  refresh: [];
  toggleTextOverlay: [];
  toggleShowOnlyUnread: [];
  updateMediaType: [mediaType: MediaTypeFilter];
  markAllRead: [];
  toggleSortOrder: [];
}>();

const { t } = useI18n();
</script>

<template>
  <div
    class="gallery-header flex-shrink-0 bg-bg-primary border-b border-border px-3 py-2 sm:px-4 sm:py-2.5 flex flex-wrap items-center gap-2"
  >
    <!-- Sidebar toggle button (mobile only) -->
    <button
      class="toolbar-button md:hidden"
      :aria-expanded="isSidebarOpen"
      :title="t('shortcut.toggle.sidebar')"
      @click="emit('toggleSidebar')"
    >
      <PhList :size="24" />
    </button>

    <!-- Title -->
    <div class="gallery-title flex min-w-0 items-center gap-2 flex-auto">
      <h1
        class="text-base sm:text-lg font-bold truncate text-[var(--ui-heading)] line-height-fixed-32"
      >
        {{ title }}
      </h1>
    </div>

    <div class="gallery-actions ms-auto flex max-w-full flex-wrap items-center justify-end gap-1">
      <div
        class="ui-segments gallery-filters"
        role="group"
        :aria-label="t('article.imageGallery.mediaFilter')"
      >
        <button
          v-for="filter in ['all', 'images', 'videos'] as MediaTypeFilter[]"
          :key="filter"
          type="button"
          class="ui-segment"
          :aria-pressed="mediaType === filter"
          @click="emit('updateMediaType', filter)"
        >
          {{ t(`article.imageGallery.filter.${filter}`) }}
        </button>
      </div>

      <!-- Publication date sort order -->
      <button
        class="toolbar-button gallery-sort"
        :title="
          sortOrder === 'newest'
            ? t('article.action.sortOldestFirst')
            : t('article.action.sortNewestFirst')
        "
        @click="emit('toggleSortOrder')"
      >
        <PhSortDescending v-if="sortOrder === 'newest'" :size="20" />
        <PhSortAscending v-else :size="20" />
      </button>

      <!-- Show only unread toggle button -->
      <button
        class="toolbar-button gallery-unread"
        :aria-pressed="showOnlyUnread"
        :title="
          showOnlyUnread
            ? t('setting.reading.showAllArticles')
            : t('setting.reading.showOnlyUnread')
        "
        @click="emit('toggleShowOnlyUnread')"
      >
        <PhCircle :size="20" :weight="showOnlyUnread ? 'fill' : 'regular'" />
      </button>

      <!-- Toggle text overlay button -->
      <button
        class="toolbar-button"
        :aria-pressed="showTextOverlay"
        :title="showTextOverlay ? t('setting.reading.hideText') : t('setting.reading.showText')"
        @click="emit('toggleTextOverlay')"
      >
        <PhTextTSlash v-if="showTextOverlay" :size="20" />
        <PhTextT v-else :size="20" />
      </button>

      <button
        class="toolbar-button"
        :title="t('article.imageGallery.markAllRead')"
        @click="emit('markAllRead')"
      >
        <PhCheckCircle :size="20" />
      </button>

      <button
        class="toolbar-button"
        :title="t('article.action.refresh')"
        :disabled="isRefreshing"
        @click="emit('refresh')"
      >
        <PhArrowClockwise :size="20" :class="isRefreshing ? 'animate-spin' : ''" />
      </button>
    </div>
  </div>
</template>

<style scoped>
.gallery-filters {
  --ui-control-height: 1.625rem;
}

.gallery-filters button {
  padding-inline: 0.375rem;
  font-size: 0.8125rem;
  min-width: 3.25rem;
}

@media (width < 768px), (pointer: coarse) {
  .gallery-header .toolbar-button {
    width: 44px;
    height: 44px;
  }

  .gallery-filters {
    --ui-control-height: 2.75rem;
  }
}

@media (width < 768px) {
  .gallery-header {
    padding: 0.375rem;
    gap: 0.25rem;
  }

  .gallery-actions {
    display: contents;
  }

  .gallery-title {
    flex: 1 1 0;
  }

  .gallery-sort,
  .gallery-unread {
    order: 2;
  }

  .gallery-filters {
    order: 1;
    width: calc(100% - 96px);
  }

  .gallery-filters button {
    flex: 1;
    min-width: 0;
  }
}
</style>
