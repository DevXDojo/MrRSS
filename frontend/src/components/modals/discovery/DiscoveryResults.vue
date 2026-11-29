<script setup lang="ts">
import { useI18n } from 'vue-i18n';
import type { DiscoveredFeed } from '@/types/discovery';
import DiscoveredFeedItem from './DiscoveredFeedItem.vue';

const { t } = useI18n();

interface Props {
  discoveredFeeds: DiscoveredFeed[];
  selectedFeeds: Set<number>;
  allSelected: boolean;
  busy?: boolean;
}

defineProps<Props>();

const emit = defineEmits<{
  toggleFeedSelection: [index: number];
  selectAll: [];
}>();

function toggleFeedSelection(index: number) {
  emit('toggleFeedSelection', index);
}

function selectAll() {
  emit('selectAll');
}
</script>

<template>
  <div class="overlay-divider flex flex-wrap items-center justify-between gap-x-2 border-b pb-2">
    <p class="text-sm font-medium text-text-primary">
      {{ t('modal.discovery.foundFeeds', { count: discoveredFeeds.length }) }}
    </p>
    <button type="button" class="overlay-button overlay-ghost" :disabled="busy" @click="selectAll">
      {{ allSelected ? t('common.action.deselectAll') : t('common.search.selectAll') }}
    </button>
  </div>

  <ul class="divide-y divide-[var(--overlay-line)]">
    <DiscoveredFeedItem
      v-for="(feed, index) in discoveredFeeds"
      :key="feed.rss_feed"
      :feed="feed"
      :is-selected="selectedFeeds.has(index)"
      :disabled="busy"
      @toggle="toggleFeedSelection(index)"
    />
  </ul>
</template>
