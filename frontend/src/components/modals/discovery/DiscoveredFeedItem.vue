<script setup lang="ts">
import { computed, ref, useId } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhArrowSquareOut, PhRss } from '@phosphor-icons/vue';
import type { DiscoveredFeed } from '@/types/discovery';

const { t } = useI18n();

interface Props {
  feed: DiscoveredFeed;
  isSelected: boolean;
  disabled?: boolean;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  toggle: [];
}>();

const iconFailed = ref(false);
const choiceId = useId();
const homepage = computed(() => {
  try {
    const url = new URL(props.feed.homepage);
    return ['https:', 'http:'].includes(url.protocol) ? url.href : '';
  } catch {
    return '';
  }
});
</script>

<template>
  <li
    class="discovery-row grid grid-cols-[auto_minmax(0,1fr)] items-start gap-2.5 px-2 py-3 sm:gap-3"
  >
    <input
      :id="choiceId"
      type="checkbox"
      :checked="isSelected"
      :disabled="disabled"
      class="mt-1 size-4 accent-accent"
      @change="emit('toggle')"
    />
    <div class="min-w-0">
      <h3 class="text-sm font-semibold">
        <label :for="choiceId" class="flex min-w-0 cursor-pointer items-center gap-2 break-words">
          <img
            v-if="feed.icon_url && !iconFailed"
            :src="feed.icon_url"
            alt=""
            class="size-4 shrink-0"
            @error="iconFailed = true"
          />
          <PhRss v-else :size="16" class="shrink-0 text-[var(--ui-warm)]" aria-hidden="true" />
          <span class="min-w-0">{{ feed.name }}</span>
        </label>
      </h3>
      <a
        v-if="homepage"
        :href="homepage"
        target="_blank"
        rel="noopener noreferrer"
        class="mt-1 inline-flex max-w-full items-center gap-1 text-xs text-accent hover:underline"
      >
        <span class="truncate">{{ feed.homepage }}</span>
        <PhArrowSquareOut :size="12" class="shrink-0" aria-hidden="true" />
      </a>
      <p v-if="feed.matched_feed" class="mt-1 break-words text-xs text-text-secondary">
        {{ t('modal.discovery.similarToFeed', { feed: feed.matched_feed }) }}
      </p>
      <p v-if="feed.from_article" class="mt-1 text-xs text-text-secondary">
        {{ t('modal.discovery.fromRecentArticles') }}
      </p>
      <details v-if="feed.recent_articles?.length" class="mt-2 text-xs text-text-secondary">
        <summary class="cursor-pointer">{{ t('sidebar.feedList.recentArticles') }}</summary>
        <ul class="my-1 ms-3 space-y-1">
          <li v-for="(article, index) in feed.recent_articles" :key="index" class="break-words">
            {{ typeof article === 'string' ? article : article.title }}
            <span v-if="typeof article !== 'string' && article.date"> · {{ article.date }}</span>
          </li>
        </ul>
      </details>
    </div>
  </li>
</template>

<style scoped>
.discovery-row:is(:hover, :focus-within) {
  background: var(--ui-hover);
}

.discovery-row:has(input:checked) {
  background: var(--ui-tint);
}

.discovery-row:has(input:checked) h3 {
  color: var(--ui-accent-text);
}
</style>
