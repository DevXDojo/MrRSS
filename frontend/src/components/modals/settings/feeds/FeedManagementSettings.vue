<script setup lang="ts">
import { useTouchHold } from '@/composables/ui/useTouchHold';
import { useModalClose } from '@/composables/ui/useModalClose';
import { mobileControls } from '@/composables/ui/useReaderLayout';
import BaseModal from '@/components/common/BaseModal.vue';
import ReaderProviderIcon from '@/components/common/ReaderProviderIcon.vue';
import { computed, ref, watch, type Ref } from 'vue';
import { useI18n } from 'vue-i18n';
import {
  PhArrowClockwise,
  PhCheckCircle,
  PhCode,
  PhDotsThree,
  PhEyeSlash,
  PhFolder,
  PhImage,
  PhMagnifyingGlass,
  PhPencil,
  PhPlus,
  PhRss,
  PhSortAscending,
  PhTag,
  PhTrash,
  PhWarningCircle,
  PhX,
} from '@phosphor-icons/vue';
import type { Feed } from '@/types/models';
import type { SelectOption } from '@/types/select';
import { useAppStore } from '@/stores/app';
import CategoryPicker from '../../feed/parts/CategoryPicker.vue';
import { formatRelativeTime } from '@/utils/date';
import BaseSelect from '@/components/common/BaseSelect.vue';
import FeedIcon from '@/components/common/FeedIcon.vue';
import { ButtonControl, SettingGroup } from '@/components/settings';
import BatchActionsDropdown from './BatchActionsDropdown.vue';
import TagPicker from '../tags/TagPicker.vue';

const store = useAppStore();
const { t, locale } = useI18n();

const emit = defineEmits<{
  'add-feed': [];
  'edit-feed': [feed: Feed];
  'delete-feed': [id: number];
  'manage-tags': [];
}>();

type SortField =
  'original' | 'name' | 'category' | 'latest_article' | 'articles_per_month' | 'update_status';
type SortDirection = 'asc' | 'desc';

const selectedFeeds: Ref<number[]> = ref([]);
const searchQuery = ref('');
const sortField = ref<SortField>('original');
const sortDirection = ref<SortDirection>('asc');
const batchPicker = ref<'tags' | 'move' | null>(null);
const savingBatch = ref(false);

const sortOptions = computed<SelectOption[]>(() => [
  { value: 'original', label: t('modal.feed.originalOrder') },
  { value: 'name', label: t('sidebar.sort.byName') },
  { value: 'category', label: t('sidebar.sort.byCategory') },
  { value: 'latest_article', label: t('sidebar.sort.byLatestArticle') },
  { value: 'articles_per_month', label: t('sidebar.sort.byArticlesPerMonth') },
  { value: 'update_status', label: t('sidebar.sort.byUpdateStatus') },
]);

const filteredFeeds = computed(() => {
  const query = searchQuery.value.trim().toLocaleLowerCase();
  if (!query) return [...store.feeds];

  return store.feeds.filter((feed) =>
    [feed.title, feed.url, feed.category, feed.website_url, feed.email_address, feed.script_path]
      .filter(Boolean)
      .some((value) => String(value).toLocaleLowerCase().includes(query))
  );
});

const sortedFeeds = computed(() => {
  const feeds = filteredFeeds.value.map((feed, index) => ({ feed, index }));
  if (sortField.value === 'original') return feeds.map(({ feed }) => feed);

  feeds.sort((left, right) => {
    const a = left.feed;
    const b = right.feed;
    let comparison = 0;

    switch (sortField.value) {
      case 'name':
        comparison = a.title.localeCompare(b.title, undefined, { sensitivity: 'base' });
        break;
      case 'category':
        comparison = (a.category || '').localeCompare(b.category || '', undefined, {
          sensitivity: 'base',
        });
        break;
      case 'latest_article':
        comparison = getTimestamp(a.latest_article_time) - getTimestamp(b.latest_article_time);
        break;
      case 'articles_per_month':
        comparison = (a.articles_per_month || 0) - (b.articles_per_month || 0);
        break;
      case 'update_status':
        comparison = (a.last_update_status || '').localeCompare(b.last_update_status || '');
        break;
    }

    if (comparison === 0) comparison = left.index - right.index;
    return sortDirection.value === 'asc' ? comparison : -comparison;
  });

  return feeds.map(({ feed }) => feed);
});

const selectableSortedFeeds = computed(() =>
  sortedFeeds.value.filter((feed) => !feed.is_freshrss_source)
);
const totalFeeds = computed(() => store.feeds.length);
const selectedCount = computed(() => selectedFeeds.value.length);
const isInitialLoading = computed(() => store.feedsLoading && store.feeds.length === 0);
const hasBlockingError = computed(() => !!store.feedsLoadError && store.feeds.length === 0);
const isAllSelected = computed(
  () =>
    selectableSortedFeeds.value.length > 0 &&
    selectableSortedFeeds.value.every((feed) => selectedFeeds.value.includes(feed.id))
);

watch(
  () => selectableSortedFeeds.value.map((feed) => feed.id),
  (visibleIds) => {
    const visibleIdSet = new Set(visibleIds);
    selectedFeeds.value = selectedFeeds.value.filter((id) => visibleIdSet.has(id));
  }
);

function getTimestamp(value?: string): number {
  if (!value) return 0;
  const timestamp = new Date(value).getTime();
  return Number.isNaN(timestamp) ? 0 : timestamp;
}

function getFriendlyErrorMessage(error: string): string {
  if (!error) return '';
  if (/timeout/i.test(error)) return t('modal.feed.errorTimeout');
  if (/connection/i.test(error)) return t('modal.feed.errorConnection');
  if (/dns/i.test(error)) return t('modal.feed.errorDNS');
  if (/certificate|ssl|tls/i.test(error)) return t('modal.feed.errorCertificate');
  if (error.includes('404')) return t('modal.feed.errorNotFound');
  if (/401|403/.test(error)) return t('modal.feed.errorUnauthorized');
  if (/500|502|503/.test(error)) return t('modal.feed.errorServer');
  if (/xml|parse|invalid/i.test(error)) return t('modal.feed.errorInvalidFormat');
  return error;
}

function getFeedSource(feed: Feed): string {
  if (feed.type === 'email') return feed.email_address || t('modal.feed.email');
  if (feed.script_path) return feed.script_path;
  return feed.url || feed.website_url || '';
}

function getFeedSourceTitle(feed: Feed): string {
  const parts = [getFeedSource(feed)];
  if (feed.category) parts.push(feed.category);
  return parts.filter(Boolean).join(' · ');
}

function isXPathFeed(feed: Feed): boolean {
  return feed.type === 'HTML+XPath' || feed.type === 'XML+XPath';
}

function isRSSHubFeed(feed: Feed): boolean {
  return feed.url.startsWith('rsshub://');
}

function handleSortField(value: string | number) {
  sortField.value = value as SortField;
}

function toggleSortDirection() {
  if (sortField.value === 'original') return;
  sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc';
}

function toggleSelectAll(event: Event) {
  const target = event.target as HTMLInputElement;
  selectedFeeds.value = target.checked ? selectableSortedFeeds.value.map((feed) => feed.id) : [];
}

const details = ref<Feed>();
const hold = useTouchHold('[data-feed-id]', (row) => {
  const feed = sortedFeeds.value.find((candidate) => candidate.id === Number(row.dataset.feedId));
  if (!feed || feed.is_freshrss_source) return false;
  if (!selectedCount.value) selectedFeeds.value = [feed.id];
  else handleFeedClick(feed);
  return true;
});
useModalClose(() => { selectedFeeds.value = []; }, undefined, () => mobileControls.value && !!selectedCount.value);

function showFeedAction(action: 'edit' | 'delete') {
  const feed = details.value;
  details.value = undefined;
  if (!feed || feed.is_freshrss_source) return;
  if (action === 'edit') emit('edit-feed', feed);
  else emit('delete-feed', feed.id);
}

function handleFeedClick(feed: Feed) {
  if (feed.is_freshrss_source) return;
  if (selectedCount.value && mobileControls.value) {
    selectedFeeds.value = selectedFeeds.value.includes(feed.id)
      ? selectedFeeds.value.filter((id) => id !== feed.id)
      : [...selectedFeeds.value, feed.id];
    return;
  }
  emit('edit-feed', feed);
}

type BatchChange =
  | { action: 'move'; category: string }
  | { action: 'add-tags'; tags: number[] }
  | { action: 'delete' | 'image' | 'list' };

const categories = computed(() => [...new Set(store.feeds
  .filter(feed => !feed.is_freshrss_source && feed.category && !/ \(FreshRSS(?: \d+)?\)$/.test(feed.category))
  .map(feed => feed.category))].sort((a, b) => a.localeCompare(b)));

async function runBatch(change: BatchChange) {
  if (savingBatch.value || !selectedCount.value) return;
  const ids = [...selectedFeeds.value];
  const { action } = change;
  const messages = {
    delete: 'deleteMultipleFeeds', image: 'setImageMode', list: 'unsetImageMode',
  };
  const success = {
    delete: 'feedsDeletedSuccess', image: 'imageModeSetSuccess', list: 'imageModeUnsetSuccess',
    move: 'feedsMovedSuccess', 'add-tags': 'tagsAddedSuccess',
  };
  savingBatch.value = true;
  try {
    if (action !== 'move' && action !== 'add-tags') {
      const confirmed = await window.showConfirm({
        title: t(`modal.feed.${messages[action]}Title`),
        message: t(`modal.feed.${messages[action]}Message`, { count: ids.length }),
        confirmText: t(action === 'delete' ? 'common.delete' : 'common.action.confirm'),
        cancelText: t('common.cancel'),
        isDanger: action === 'delete',
      });
      if (!confirmed) return;
    }
    const res = await fetch('/api/feeds/batch', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ids, ...change }),
    });
    if (!res.ok) throw new Error(String(res.status));
    batchPicker.value = null;
    const applied = new Set(ids);
    selectedFeeds.value = selectedFeeds.value.filter(id => !applied.has(id));
    await store.fetchFeeds();
    window.showToast(t(`modal.feed.${success[action]}`), 'success');
  } catch {
    window.showToast(t('modal.feed.batchFailed'), 'error');
  } finally {
    savingBatch.value = false;
  }
}
</script>

<template>
  <SettingGroup primary @hide="selectedFeeds = []" data-setting-id="modal.feed.manageFeeds" :title="t('modal.feed.manageFeeds')">
    <template #actions>
      <ButtonControl
        data-setting-id="setting.feed.addFeed"
        :label="t('setting.feed.addFeed')"
        :icon="PhPlus"
        type="primary"
        class="text-xs"
        @click="emit('add-feed')"
      />
      <ButtonControl
        data-setting-id="modal.tag.manageTags"
        :label="t('modal.tag.manageTags')"
        :icon="PhTag"
        type="secondary"
        class="text-xs"
        @click="emit('manage-tags')"
      />
    </template>

    <div
      class="feed-management"
      @pointerdown="hold.pointerdown"
      @pointermove="hold.pointermove"
      @pointerup="hold.pointerup"
      @pointercancel="hold.pointercancel"
      @contextmenu.capture="hold.intercept"
      @click.capture="hold.intercept"
    >
      <div
        class="feed-management-toolbar flex flex-wrap items-center justify-between gap-2 border-b border-border px-3 py-2"
        :class="{ 'feed-management-toolbar-selected': selectedCount > 0 }"
      >
        <label
          class="flex cursor-pointer select-none items-center gap-2 text-sm text-text-secondary"
        >
          <input
            type="checkbox"
            :checked="isAllSelected"
            :disabled="savingBatch || !selectableSortedFeeds.length"
            class="h-4 w-4 cursor-pointer rounded border-border text-accent focus:ring-2 focus:ring-accent"
            data-testid="feed-select-all"
            @change="toggleSelectAll"
          />
          <span>{{ t('common.search.selectAll') }}</span>
          <span class="text-xs" :class="selectedCount ? 'font-medium text-accent' : 'text-text-secondary'">
            {{
              t('common.search.totalAndSelected', { total: totalFeeds, selected: selectedCount })
            }}
          </span>
        </label>

        <div class="feed-tools flex w-full min-w-0 flex-wrap items-center gap-1 sm:ml-auto sm:w-auto">
          <button
            v-if="selectedCount"
            type="button"
            class="overlay-button overlay-secondary md:hidden"
            @click="selectedFeeds = []"
          >
            {{ t('common.cancel') }}
          </button>
          <ButtonControl
            data-setting-id="common.action.deleteSelected"
            :label="t('common.action.deleteSelected')"
            :icon="PhTrash"
            :disabled="savingBatch || selectedFeeds.length === 0"
            type="danger"
            class="text-xs"
            @click="runBatch({ action: 'delete' })"
          />
          <BatchActionsDropdown
            data-setting-id="batchFeedActions"
            :disabled="savingBatch || selectedFeeds.length === 0"
            @move="batchPicker = 'move'"
            @add-tags="batchPicker = 'tags'"
            @set-image-mode="runBatch({ action: 'image' })"
            @unset-image-mode="runBatch({ action: 'list' })"
          />
          <div class="feed-sort flex shrink-0 items-center gap-1">
            <BaseSelect
              :model-value="sortField"
              :options="sortOptions"
              size="xs"
              width="w-32 sm:w-36"
              data-testid="feed-sort-select"
              @update:model-value="handleSortField"
            />
            <button
              type="button"
              class="setting-icon-action"
              :class="{ 'rotate-180': sortDirection === 'desc' }"
              :disabled="sortField === 'original'"
              :title="
                sortDirection === 'asc'
                  ? t('modal.feed.sortAscending')
                  : t('modal.feed.sortDescending')
              "
              data-testid="feed-sort-direction"
              @click="toggleSortDirection"
            >
              <PhSortAscending :size="18" />
            </button>
          </div>
          <div class="feed-search relative min-w-32 flex-1 sm:w-40 sm:flex-none">
            <PhMagnifyingGlass
              :size="15"
              class="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-text-tertiary"
            />
            <input
              v-model="searchQuery"
              type="search"
              :placeholder="t('common.search.searchFeeds')"
              class="input-field w-full px-8"
              data-testid="feed-search"
            />
            <button
              v-if="searchQuery"
              type="button"
              class="absolute right-1.5 top-1/2 flex -translate-y-1/2 items-center rounded p-0.5 text-text-tertiary hover:bg-bg-tertiary hover:text-text-primary"
              :title="t('common.action.clear')"
              @click="searchQuery = ''"
            >
              <PhX :size="14" />
            </button>
          </div>
        </div>
      </div>

      <div
        v-if="store.feedsLoadError && store.feeds.length > 0"
        class="flex items-center justify-between gap-3 border-b border-border bg-yellow-50 px-3 py-2 text-xs text-yellow-800 dark:bg-yellow-950/30 dark:text-yellow-300"
        data-testid="feed-load-warning"
      >
        <span class="min-w-0 truncate" :title="store.feedsLoadError">
          {{ t('modal.feed.loadFailedKeepingData') }}
        </span>
        <button
          type="button"
          class="shrink-0 rounded px-2 py-1 font-medium hover:bg-yellow-100 dark:hover:bg-yellow-900/40"
          @click="store.fetchFeeds()"
        >
          {{ t('modal.feed.retry') }}
        </button>
      </div>

      <div class="feed-management-scroll max-h-[32rem] overflow-auto scroll-smooth motion-reduce:scroll-auto" data-testid="feed-list">
        <template v-if="isInitialLoading">
          <div class="feed-table">
            <div
              v-for="index in 6"
              :key="index"
              class="feed-table-row feed-entry border-b border-border/70 last:border-0"
              data-testid="feed-list-loading"
            >
              <div class="h-4 w-4 animate-pulse rounded bg-bg-tertiary" />
              <div class="size-6 animate-pulse rounded-md bg-bg-tertiary" />
              <div class="min-w-0 space-y-2">
                <div class="h-3.5 w-2/5 animate-pulse rounded bg-bg-tertiary" />
                <div class="h-3 w-3/5 animate-pulse rounded bg-bg-tertiary" />
              </div>
              <div
                v-for="column in 5"
                :key="column"
                class="h-3 animate-pulse rounded bg-bg-tertiary"
              />
            </div>
          </div>
        </template>

        <div
          v-else-if="hasBlockingError"
          class="flex flex-wrap items-center gap-x-2 gap-y-1 px-3 py-2"
          data-testid="feed-load-error"
        >
          <span
            class="flex size-7 shrink-0 items-center justify-center text-yellow-600 dark:text-yellow-300"
          >
            <PhWarningCircle :size="16" />
          </span>
          <div class="min-w-28 flex-1">
            <p class="text-sm font-medium text-text-primary">{{ t('modal.feed.loadFailed') }}</p>
            <p
              class="mt-1 max-w-sm text-xs text-text-secondary"
              :title="store.feedsLoadError || ''"
            >
              {{ t('modal.feed.loadFailedDesc') }}
            </p>
          </div>
          <button
            type="button"
            class="btn-secondary ml-auto text-xs"
            @click="store.fetchFeeds()"
          >
            <PhArrowClockwise :size="16" />
            {{ t('modal.feed.retry') }}
          </button>
        </div>

        <template v-else-if="sortedFeeds.length > 0">
          <div class="feed-table" data-testid="feed-list-grid">
            <div
              class="feed-table-row feed-table-header sticky top-0 z-10 border-b border-border py-2 text-xs font-semibold text-text-secondary"
              data-testid="feed-column-headers"
            >
              <span aria-hidden="true" />
              <span aria-hidden="true" />
              <span data-testid="feed-column-name">{{ t('modal.feed.feedName') }}</span>
              <span data-testid="feed-column-category">{{ t('common.form.category') }}</span>
              <span class="text-center" data-testid="feed-column-latest">{{
                t('sidebar.sort.latest')
              }}</span>
              <span class="text-center" data-testid="feed-column-frequency">{{
                t('sidebar.sort.frequency')
              }}</span>
              <span class="text-center" data-testid="feed-column-status">{{
                t('common.form.status')
              }}</span>
              <span class="text-center" data-testid="feed-column-actions">{{
                t('modal.rule.actions')
              }}</span>
            </div>

            <div
              v-for="feed in sortedFeeds"
              :key="feed.id"
              :data-feed-id="feed.id"
              :data-selected="selectedFeeds.includes(feed.id) || undefined"
              :class="[
                'feed-table-row feed-entry group border-b border-border/70 transition-colors last:border-0',
                feed.is_freshrss_source
                  ? 'cursor-default bg-info/5'
                  : 'cursor-pointer bg-bg-primary hover:bg-[var(--ui-hover)]',
              ]"
              data-testid="feed-row"
              @click="handleFeedClick(feed)"
            >
              <input
                v-model="selectedFeeds"
                type="checkbox"
                :value="feed.id"
                :disabled="feed.is_freshrss_source"
                :aria-label="feed.title"
                class="feed-entry-check h-4 w-4 cursor-pointer rounded border-border text-accent focus:ring-2 focus:ring-accent disabled:cursor-not-allowed disabled:opacity-40"
                @click.stop
              />

              <div
                class="feed-entry-avatar flex size-6 items-center justify-center overflow-hidden text-text-tertiary"
              >
                <FeedIcon :feed="feed" lazy class="h-full w-full" />
              </div>

              <div class="feed-entry-name min-w-0">
                <div class="flex min-w-0 items-center gap-1.5">
                  <span
                    class="min-w-0 truncate text-sm font-medium text-text-primary group-hover:text-accent"
                    :title="feed.title"
                    data-testid="feed-title"
                  >
                    {{ feed.title }}
                  </span>
                  <ReaderProviderIcon
                    v-if="feed.is_freshrss_source"
                    :provider="feed.sync_provider"
                    class="h-4 w-4 shrink-0"
                    :title="t('setting.freshrss.syncedFeed')"
                  />
                  <img
                    v-if="isRSSHubFeed(feed)"
                    src="/assets/plugin_icons/rsshub.svg"
                    class="h-4 w-4 shrink-0"
                    :title="t('setting.rsshub.feed')"
                    alt="RSSHub"
                  />
                  <PhCode
                    v-if="feed.script_path || isXPathFeed(feed)"
                    :size="15"
                    class="shrink-0 text-accent"
                    :title="feed.type || t('setting.customization.script')"
                  />
                  <PhImage
                    v-if="feed.is_image_mode"
                    :size="15"
                    class="shrink-0 text-accent"
                    :title="t('setting.feed.imageMode')"
                  />
                  <PhEyeSlash
                    v-if="feed.hide_from_timeline"
                    :size="15"
                    class="shrink-0 text-text-secondary"
                    :title="t('setting.reading.hideFromTimeline')"
                  />
                  <span
                    v-for="tag in (feed.tags || []).slice(0, 2)"
                    :key="tag.id"
                    class="feed-tag hidden max-w-20 shrink-0 truncate ps-1 py-0.5 text-[11px] xl:inline"
                    :style="{ '--tag-color': tag.color }"
                    :title="tag.name"
                  >
                    {{ tag.name }}
                  </span>
                </div>
                <div
                  class="truncate text-xs text-text-secondary"
                  :title="getFeedSourceTitle(feed)"
                  data-testid="feed-source"
                >
                  {{ getFeedSource(feed) }}
                </div>
              </div>

              <div
                class="flex min-w-0 items-center gap-1 truncate text-xs text-text-secondary"
                :title="feed.category || '-'"
                data-testid="feed-category"
              >
                <PhFolder v-if="feed.category" :size="13" class="shrink-0" />
                <span class="truncate">{{ feed.category || '-' }}</span>
              </div>

              <div
                class="truncate text-center text-xs text-text-secondary"
                :title="feed.latest_article_time || '-'"
                data-testid="feed-latest"
              >
                <span class="feed-field-label">{{ t('sidebar.sort.latest') }}</span>{{
                  feed.latest_article_time
                    ? formatRelativeTime(feed.latest_article_time, locale, t)
                    : '-'
                }}
              </div>

              <div
                class="truncate text-center text-xs text-text-secondary"
                :title="String(feed.articles_per_month ?? 0)"
                data-testid="feed-frequency"
              >
                <span class="feed-field-label">{{ t('sidebar.sort.frequency') }}</span>{{ feed.articles_per_month ?? 0 }}
              </div>

              <div
                class="flex items-center justify-center"
                :title="
                  feed.last_update_status === 'failed'
                    ? getFriendlyErrorMessage(feed.last_error || '')
                    : feed.last_update_status === 'success'
                      ? t('setting.update.updateSuccess')
                      : ''
                "
                data-testid="feed-status"
              >
                <PhCheckCircle
                  v-if="feed.last_update_status === 'success'"
                  :size="18"
                  class="text-green-500"
                  :title="t('setting.update.updateSuccess')"
                />
                <PhWarningCircle
                  v-else-if="feed.last_update_status === 'failed'"
                  :size="18"
                  class="text-yellow-500"
                  :title="getFriendlyErrorMessage(feed.last_error || '')"
                />
                <span v-else class="h-1.5 w-1.5 rounded-full bg-text-tertiary/50" />
              </div>

              <p
                v-if="feed.last_update_status === 'failed'"
                class="col-span-full wrap-anywhere text-xs text-[var(--overlay-danger)] md:hidden"
              >
                {{ getFriendlyErrorMessage(feed.last_error || '') }}
              </p>
              <button v-if="!selectedCount" class="feed-detail-button setting-icon-action md:hidden"
                type="button" :aria-label="t('article.list.more') + ' · ' + feed.title"
                @click.stop="details = feed">
                <PhDotsThree weight="bold" :size="20" />
              </button>
              <div class="flex items-center justify-end gap-0.5" data-testid="feed-actions">
                <button
                  type="button"
                  class="setting-icon-action"
                  :aria-label="t('common.edit')"
                  :title="
                    feed.is_freshrss_source ? t('setting.freshrss.feedLocked') : t('common.edit')
                  "
                  :disabled="feed.is_freshrss_source"
                  data-testid="feed-edit"
                  @click.stop="emit('edit-feed', feed)"
                >
                  <PhPencil :size="16" />
                </button>
                <button
                  type="button"
                  class="setting-icon-action setting-icon-action-danger"
                  :aria-label="t('common.delete')"
                  :title="
                    feed.is_freshrss_source ? t('setting.freshrss.feedLocked') : t('common.delete')
                  "
                  :disabled="feed.is_freshrss_source"
                  data-testid="feed-delete"
                  @click.stop="emit('delete-feed', feed.id)"
                >
                  <PhTrash :size="16" />
                </button>
              </div>
            </div>
          </div>
        </template>

        <div
          v-else
          class="flex min-h-10 items-center gap-2 px-3 py-2 text-text-secondary"
          data-testid="feed-empty-state"
          role="status"
        >
          <PhRss :size="16" aria-hidden="true" />
          <p class="text-sm">
            {{ searchQuery ? t('common.search.noSearchResults') : t('modal.feed.noFeeds') }}
          </p>
        </div>
      </div>
    </div>
  </SettingGroup>

  <Teleport to="body">
    <BaseModal v-if="details" :title="details.title" size="md" close-on-click-outside @close="details = undefined">
      <div class="px-4 py-3 text-sm text-text-secondary">
        <p class="wrap-anywhere">{{ getFeedSourceTitle(details) }}</p>
        <p class="mt-3">{{ t('sidebar.sort.latest') }} · {{ details.latest_article_time ? formatRelativeTime(details.latest_article_time, locale, t) : '—' }}</p>
        <p>{{ t('sidebar.sort.frequency') }} · {{ details.articles_per_month ?? 0 }}</p>
        <p v-if="details.is_freshrss_source" class="mt-3">{{ t('setting.freshrss.feedLocked') }}</p>
        <div v-else class="mt-4 flex gap-2">
          <button class="overlay-button overlay-secondary flex-1" @click="showFeedAction('edit')">
            <PhPencil :size="17" /> {{ t('common.edit') }}
          </button>
          <button class="overlay-button overlay-ghost flex-1 text-[var(--overlay-danger)]" @click="showFeedAction('delete')">
            <PhTrash :size="17" /> {{ t('common.delete') }}
          </button>
        </div>
      </div>
    </BaseModal>
    <CategoryPicker
      v-if="batchPicker === 'move'"
      :categories="categories"
      :count="selectedCount"
      :saving="savingBatch"
      @close="batchPicker = null"
      @select="runBatch({ action: 'move', category: $event })"
    />
    <TagPicker
      v-if="batchPicker === 'tags'"
      :saving="savingBatch"
      :count="selectedCount"
      @close="batchPicker = null"
      @confirm="runBatch({ action: 'add-tags', tags: $event })"
    />
  </Teleport>
</template>

<style scoped>
.feed-management {
  overflow: clip;
}

.feed-management-scroll {
  container-type: inline-size;
}

.feed-management-toolbar-selected {
  background: color-mix(in srgb, var(--accent-color) 8%, var(--bg-primary));
}

.feed-table-row {
  display: grid;
  grid-template-columns: 16px 24px minmax(110px, 1fr) clamp(60px, 14cqi, 130px) 80px 42px 36px 64px;
  align-items: center;
  column-gap: 6px;
  padding-inline: 12px;
}

.feed-table-header {
  background: var(--bg-primary);
  font-weight: 600;
}

.feed-entry {
  min-height: var(--setting-list-row-height);
  padding-block: 0.125rem;
}

.feed-entry:is(:hover, :focus-within) {
  background-color: var(--ui-hover);
}

.feed-entry[data-selected] {
  background-color: var(--ui-selected);
}

.feed-tag {
  color: var(--text-primary);
}

.feed-tag::before {
  content: '';
  display: inline-block;
  width: 0.45rem;
  height: 0.45rem;
  border-radius: 50%;
  margin-inline-end: 0.25rem;
  background: var(--tag-color);
}

.feed-field-label {
  display: none;
}

@container (max-width: 36rem) {
  .feed-table-header {
    display: none;
  }

  .feed-table-row {
    grid-template-columns: 16px 24px minmax(0, 1fr) minmax(0, 1fr) auto;
    column-gap: 0.5rem;
  }

  .feed-entry {
    padding-block: 0.625rem;
    row-gap: 0.4375rem;
  }

  .feed-entry-check,
  .feed-entry-avatar {
    grid-row: 1;
  }

  .feed-entry-name {
    grid-area: 1 / 3 / 2 / 5;
  }

  [data-testid='feed-actions'] {
    grid-area: 1 / 5;
  }

  [data-testid='feed-category'] {
    grid-area: 2 / 3 / 3 / 5;
  }

  [data-testid='feed-status'] {
    grid-area: 2 / 5;
    justify-content: flex-end;
    padding-inline-end: 0.625rem;
  }

  [data-testid='feed-latest'],
  [data-testid='feed-frequency'] {
    grid-row: 3;
    text-align: start;
  }

  [data-testid='feed-latest'] {
    grid-column: 3 / 5;
  }

  [data-testid='feed-frequency'] {
    grid-column: 5;
    text-align: end;
  }

  .feed-field-label {
    display: block;
    font-size: 0.6875rem;
    color: var(--text-secondary);
  }
}

@media (width >= 768px) {
  .feed-detail-button { display: none; }
}

@media (width < 768px) {
  .feed-management-scroll { max-height: none; overflow: visible; }
  .feed-management-toolbar {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    padding: 0.625rem 0.75rem 0.25rem;
    gap: 0.25rem;
  }
  .feed-tools {
    display: contents;
    grid-template-columns: minmax(0, 1fr) auto;
    width: 100%;
    margin: 0;
  }
  .feed-tools .feed-search {
    width: 100%;
    grid-column: 1 / -1;
    grid-row: 1;
  }
  .feed-sort { grid-area: 2 / 2; max-width: 10rem; }
  .feed-sort :deep(.select-trigger) {
    border: 0;
    background: transparent;
    box-shadow: none;
    padding: 0;
    color: var(--ui-accent-text);
  }
  .feed-sort :deep(.select-text) { text-align: end; font-size: 0.8125rem; }
  .feed-search input { background: var(--overlay-inset); border-color: transparent; box-shadow: none; }
  .feed-management-toolbar:not(.feed-management-toolbar-selected) label { grid-area: 2 / 1; }
  .feed-management-toolbar:not(.feed-management-toolbar-selected) label span:last-child { display: none; }
  .feed-management-toolbar-selected { grid-template-columns: 1fr; }
  .feed-management-toolbar-selected label { grid-column: 1 / -1; }
  .feed-sort .select-container { flex: 1; min-width: 0; }
  .feed-management-toolbar label { min-height: 44px; flex-wrap: wrap; }
  .feed-management-toolbar input[type=checkbox], .feed-entry-check {
    width: 21px;
    height: 21px;
  }
  .feed-management-toolbar:not(.feed-management-toolbar-selected) .feed-tools > :deep(button),
  .feed-management-toolbar-selected :is(.feed-sort, .feed-search) { display: none; }
  .feed-management-toolbar-selected {
    position: sticky;
    top: -0.875rem;
    z-index: 2;
  }
  .feed-management-toolbar-selected .feed-tools {
    display: flex;
    justify-content: space-between;
  }
  .feed-management-toolbar-selected .feed-tools > :deep(button) { padding-inline: 0.5rem; }
  .feed-table-header, [data-testid='feed-actions'], [data-testid='feed-latest'], [data-testid='feed-frequency'] { display: none; }
  .feed-entry {
    grid-template-columns: 24px minmax(0, 1fr) auto auto;
    gap: 0.125rem 0.625rem;
    padding: 0.875rem 0.5rem 0.875rem 0.875rem;
  }
  .feed-entry input.feed-entry-check { display: none; grid-area: 1 / 1; }
  .feed-entry-avatar { grid-area: 1 / 1; }
  .feed-management-toolbar-selected ~ .feed-management-scroll .feed-entry-avatar { display: none; }
  .feed-management-toolbar-selected ~ .feed-management-scroll .feed-entry input.feed-entry-check { display: flex; }
  .feed-entry-name { grid-area: 1 / 2; }
  .feed-entry-name [data-testid="feed-title"] { white-space: normal; overflow-wrap: anywhere; font-size: 0.9375rem; }
  [data-testid='feed-category'] { grid-area: 2 / 2; }
  [data-testid='feed-category']:not(:has(svg)) { display: none; }
  [data-testid='feed-status'] { grid-area: 1 / 3; padding: 0; }
  [data-testid='feed-status']:has(span) { display: none; }
  .feed-detail-button { grid-area: 1 / 4 / 3; }
}
</style>
