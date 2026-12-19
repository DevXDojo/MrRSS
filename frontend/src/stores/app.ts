import { defineStore } from 'pinia';
import { useI18n } from 'vue-i18n';
import { ref, computed, type Ref } from 'vue';
import type {
  Article,
  Feed,
  Tag,
  UnreadCounts,
  RefreshProgress,
  FeedProgressResponse,
  ReaderSyncStatus,
} from '@/types/models';
import type { FilterCondition } from '@/types/filter';
import { useSettings } from '@/composables/core/useSettings';
import { mobileControls } from '@/composables/ui/useReaderLayout';
import { parseArticleGroupBy, type ArticleGroupBy } from '@/utils/articleGrouping';
import { clearArticleContentCache } from '@/utils/articleContentCache';
import { updateRequestHeaders } from '@/utils/updateAuthorization';

export function preserveSelectedArticle<T extends { id: number }>(
  freshArticles: T[],
  previousArticles: T[],
  currentArticleId: number | null
): T[] {
  if (!currentArticleId || freshArticles.some((article) => article.id === currentArticleId)) {
    return freshArticles;
  }
  const previousIndex = previousArticles.findIndex((article) => article.id === currentArticleId);
  if (previousIndex < 0) return freshArticles;
  const selectedArticle = previousArticles[previousIndex];
  const freshPositions = new Map(freshArticles.map((article, index) => [article.id, index]));
  // A newly read article may disappear from an unread-only response. Keep it
  // beside its surviving neighbours instead of moving the open row to the end.
  let insertionIndex = freshArticles.length;
  const nextNeighbour = previousArticles
    .slice(previousIndex + 1)
    .find((article) => freshPositions.has(article.id));
  if (nextNeighbour) insertionIndex = freshPositions.get(nextNeighbour.id)!;
  else {
    const previousNeighbour = previousArticles
      .slice(0, previousIndex)
      .reverse()
      .find((article) => freshPositions.has(article.id));
    if (previousNeighbour) insertionIndex = freshPositions.get(previousNeighbour.id)! + 1;
  }
  return [
    ...freshArticles.slice(0, insertionIndex),
    selectedArticle,
    ...freshArticles.slice(insertionIndex),
  ];
}

export type Filter = 'all' | 'unread' | 'favorites' | 'readLater' | 'imageGallery' | '';
export type ThemePreference = 'light' | 'dark' | 'auto';
export type Theme = 'light' | 'dark';
export type ArticleSortOrder = 'newest' | 'oldest';

const MAX_TIMER_DELAY_MS = 2_147_483_647;
const MINUTE_MS = 60_000;

interface AutoRefreshScheduler {
  start: (minutes: number) => void;
  stop: () => void;
}

export function getAutoRefreshInterval(refreshMode: string, minutes: number): number {
  return refreshMode === 'fixed' ? minutes : 0;
}

export function createAutoRefreshScheduler(
  onRefresh: () => void | Promise<void>,
  canRefresh: () => boolean = () => true,
  now: () => number = Date.now
): AutoRefreshScheduler {
  let timer: ReturnType<typeof setTimeout> | null = null;
  let intervalMs = 0;
  let nextRefreshAt = 0;
  let generation = 0;

  const clearTimer = () => {
    if (timer !== null) {
      clearTimeout(timer);
      timer = null;
    }
  };

  const schedule = (currentGeneration: number) => {
    if (currentGeneration !== generation || intervalMs <= 0) {
      return;
    }

    const remaining = Math.max(0, nextRefreshAt - now());
    timer = setTimeout(
      () => {
        timer = null;
        if (currentGeneration !== generation || intervalMs <= 0) {
          return;
        }

        const currentTime = now();
        if (currentTime < nextRefreshAt) {
          schedule(currentGeneration);
          return;
        }

        // Advance directly to the next future deadline. If the computer slept
        // across several intervals, this triggers one catch-up refresh instead
        // of replaying every missed interval.
        const missedIntervals = Math.floor((currentTime - nextRefreshAt) / intervalMs);
        nextRefreshAt += (missedIntervals + 1) * intervalMs;
        schedule(currentGeneration);

        if (canRefresh()) {
          void onRefresh();
        }
      },
      Math.min(remaining, MAX_TIMER_DELAY_MS)
    );
  };

  const stop = () => {
    generation += 1;
    intervalMs = 0;
    nextRefreshAt = 0;
    clearTimer();
  };

  return {
    start(minutes: number) {
      stop();

      const requestedInterval = minutes * MINUTE_MS;
      if (!Number.isFinite(requestedInterval) || requestedInterval <= 0) {
        return;
      }

      intervalMs = requestedInterval;
      nextRefreshAt = now() + intervalMs;
      schedule(generation);
    },
    stop,
  };
}

// Temporary selection state for feed drawer selections
export interface TempSelection {
  feedId: number | null;
  category: string | null;
}

export interface AppState {
  articles: Ref<Article[]>;
  feeds: Ref<Feed[]>;
  feedsLoading: Ref<boolean>;
  feedsLoadError: Ref<string | null>;
  unreadCounts: Ref<UnreadCounts>;
  currentFilter: Ref<Filter>;
  currentFeedId: Ref<number | null>;
  currentCategory: Ref<string | null>;
  currentArticleId: Ref<number | null>;
  tempSelection: Ref<TempSelection>;
  isLoading: Ref<boolean>;
  page: Ref<number>;
  hasMore: Ref<boolean>;
  searchQuery: Ref<string>;
  themePreference: Ref<ThemePreference>;
  theme: Ref<Theme>;
  refreshProgress: Ref<RefreshProgress>;
  showOnlyUnread: Ref<boolean>;
  articleSortOrder: Ref<ArticleSortOrder>;
  articleGroupBy: Ref<ArticleGroupBy>;
  activeFilters: Ref<FilterCondition[]>;
  filteredArticlesFromServer: Ref<Article[]>;
  articleNavigationContext: Ref<Article[] | null>;
  isFilterLoading: Ref<boolean>;
}

export interface AppActions {
  setFilter: (filter: Filter) => void;
  setFeed: (feedId: number) => void;
  selectFeedInArticleList: (feedId: number, articleId?: number) => void;
  setCategory: (category: string) => void;
  fetchArticles: (append?: boolean, preserveExisting?: boolean | 'navigation') => Promise<void>;
  loadMore: () => Promise<void>;
  fetchFeeds: () => Promise<void>;
  fetchUnreadCounts: () => Promise<void>;
  markAllAsRead: (feedId?: number, category?: string) => Promise<boolean>;
  updateArticleSummary: (articleId: number, summary: string) => void;
  toggleTheme: () => void;
  setTheme: (preference: ThemePreference) => void;
  applyTheme: () => void;
  initTheme: () => void;
  refreshFeeds: () => Promise<void>;
  pollProgress: () => void;
  checkForAppUpdates: () => Promise<void>;
  startAutoRefresh: (minutes: number) => void;
  toggleShowOnlyUnread: () => void;
  setArticleSortOrder: (order: ArticleSortOrder) => void;
  setArticleGroupBy: (groupBy: ArticleGroupBy) => void;
  setActiveFilters: (filters: FilterCondition[]) => void;
  setArticleNavigationContext: (articles: Article[] | null) => void;
}

export const useAppStore = defineStore('app', () => {
  // Get settings composable once at store initialization
  const { settings: settingsRef } = useSettings();
  const { t } = useI18n();

  // State
  const articles = ref<Article[]>([]);
  const feeds = ref<Feed[]>([]);
  const feedsLoading = ref(false);
  const feedsLoadError = ref<string | null>(null);
  // Feed map for O(1) lookups - computed from feeds array
  const feedMap = computed(() => {
    const map = new Map<number, Feed>();
    feeds.value.forEach((feed) => map.set(feed.id, feed));
    return map;
  });
  const tags = ref<Tag[]>([]);
  // Tag map for O(1) lookups - computed from tags array
  const tagMap = computed(() => {
    const map = new Map<number, Tag>();
    tags.value.forEach((tag) => map.set(tag.id, tag));
    return map;
  });
  const unreadCounts = ref<UnreadCounts>({
    total: 0,
    feedCounts: {},
  });
  const currentFilter = ref<Filter>('all');
  const currentFeedId = ref<number | null>(null);
  const currentCategory = ref<string | null>(null);
  const currentArticleId = ref<number | null>(null);
  const tempSelection = ref<TempSelection>({ feedId: null, category: null });
  const isLoading = ref<boolean>(false);
  const page = ref<number>(1);
  const hasMore = ref<boolean>(true);
  const searchQuery = ref<string>('');
  const themePreference = ref<ThemePreference>(
    (localStorage.getItem('themePreference') as ThemePreference) || 'auto'
  );
  const theme = ref<Theme>('light');
  const showOnlyUnread = ref<boolean>(localStorage.getItem('showOnlyUnread') === 'true');
  const savedArticleSortOrder = localStorage.getItem('articleSortOrder');
  const articleSortOrder = ref<ArticleSortOrder>(
    savedArticleSortOrder === 'oldest' ? 'oldest' : 'newest'
  );
  const activeFilters = ref<FilterCondition[]>([]);
  const articleGroupBy = ref<ArticleGroupBy>(
    parseArticleGroupBy(localStorage.getItem('articleGroupBy'))
  );
  const filteredArticlesFromServer = ref<Article[]>([]);
  // Keep article navigation in the order of the current search results or grouped list.
  // Keeping this in the store lets ArticleDetail resolve and navigate articles
  // which are not part of the currently paginated timeline.
  const articleNavigationContext = ref<Article[] | null>(null);
  const navigableArticles = computed<Article[]>(
    () => articleNavigationContext.value ?? articles.value
  );
  const isFilterLoading = ref(false);

  // Article view mode preferences (persisted across component mounts)
  const articleViewModePreferences = ref<Map<number, 'original' | 'rendered'>>(new Map());

  // Refresh progress
  const refreshProgress = ref<RefreshProgress>({ isRunning: false });
  let latestFeedsRequestId = 0;
  let latestArticlesRequestId = 0;
  let activeFeedsRequests = 0;

  // Actions - Article Management
  async function setFilter(filter: Filter): Promise<void> {
    currentFilter.value = filter;
    currentFeedId.value = null;
    currentCategory.value = null;
    tempSelection.value = { feedId: null, category: null };
    // Refresh filter counts to ensure sidebar shows correct feeds
    await fetchFilterCounts();
    // Clear and reset will be handled by fetchArticles
    fetchArticles();
  }

  function setFeed(feedId: number): void {
    // Keep image gallery navigation inside the gallery, but don't force regular article views into it.
    const feed = feeds.value.find((f) => f.id === feedId);
    if (feed?.is_image_mode && currentFilter.value === 'imageGallery') {
      currentFeedId.value = feedId;
      currentCategory.value = null;
      tempSelection.value = { feedId, category: null };
      // Clear and reset will be handled by fetchArticles
    } else {
      currentFeedId.value = feedId;
      currentCategory.value = null;
      tempSelection.value = { feedId, category: null };
      fetchArticles();
    }
  }

  function selectFeedInArticleList(feedId: number, articleId?: number): void {
    const selected = navigableArticles.value.find((article) => article.id === articleId);
    currentFilter.value = 'all';
    currentFeedId.value = feedId;
    currentCategory.value = null;
    tempSelection.value = { feedId, category: null };
    activeFilters.value = [];
    isFilterLoading.value = false;
    filteredArticlesFromServer.value = [];
    articleNavigationContext.value = null;
    searchQuery.value = '';
    showOnlyUnread.value = false;
    localStorage.setItem('showOnlyUnread', 'false');
    articles.value = articles.value.filter((article) => article.feed_id === feedId);
    if (selected && !articles.value.some((article) => article.id === selected.id)) {
      articles.value.push(selected);
    }
    if (articleId !== undefined) {
      currentArticleId.value = articleId;
    }
    window.dispatchEvent(new CustomEvent('article-feed-selected'));
    void fetchFilterCounts();
    void fetchArticles(false, 'navigation');
  }

  function setCategory(category: string): void {
    // Check if this category contains only image mode feeds
    const categoryFeeds = feeds.value.filter((f) => {
      // Handle uncategorized category (empty string)
      if (category === '') {
        return !f.category || f.category === '';
      }

      // Handle nested categories by checking if the feed's category starts with the selected path
      // For example, if category is "Tech", it should match "Tech", "Tech/AI", "Tech/AI/ML", etc.
      const feedCategory = f.category || '';
      return feedCategory === category || feedCategory.startsWith(category + '/');
    });

    const allImageMode = categoryFeeds.length > 0 && categoryFeeds.every((f) => f.is_image_mode);

    // Keep image-only categories in the gallery only when the user is already browsing it.
    if (allImageMode && currentFilter.value === 'imageGallery') {
      currentFeedId.value = null;
      currentCategory.value = category;
      tempSelection.value = { feedId: null, category };
      // Don't call fetchArticles here - ImageGalleryView will handle fetching
    } else {
      currentFeedId.value = null;
      currentCategory.value = category;
      tempSelection.value = { feedId: null, category };
      fetchArticles();
    }
  }

  async function fetchArticles(
    append: boolean = false,
    preserveExisting: boolean | 'navigation' = false
  ): Promise<void> {
    if (isLoading.value && (append || preserveExisting === true)) return;

    const requestId = ++latestArticlesRequestId;
    const previousArticles = articles.value;

    // If not appending, reset to page 1 and clear articles
    if (!append) {
      page.value = 1;
      if (!preserveExisting) {
        articles.value = [];
      }
      hasMore.value = true;
    }

    isLoading.value = true;
    const limit = 50;

    let url = `/api/articles?page=${page.value}&limit=${limit}`;
    url += `&sort_order=${articleSortOrder.value}`;
    url += `&group_by=${articleGroupBy.value}`;
    if (settingsRef.value.layout_mode === 'card') url += '&include_original_summary=true';
    if (currentFilter.value) url += `&filter=${currentFilter.value}`;
    if (
      showOnlyUnread.value &&
      currentFilter.value !== 'unread' &&
      currentFilter.value !== 'favorites'
    )
      url += '&only_unread=true';
    if (currentFeedId.value) url += `&feed_id=${currentFeedId.value}`;
    if (currentCategory.value !== null)
      url += `&category=${encodeURIComponent(currentCategory.value)}`;

    try {
      const res = await fetch(url);
      if (!res.ok) throw new Error(`Failed to fetch articles: HTTP ${res.status}`);
      const data: Article[] = (await res.json()) || [];
      if (!Array.isArray(data)) throw new Error('Invalid article response');
      if (requestId !== latestArticlesRequestId) return;

      if (data.length < limit) {
        hasMore.value = false;
      }

      if (append) {
        // A selected article retained during refresh may reappear on this page.
        // Use the fresh copy at its proper position instead of rendering it twice.
        const pageIds = new Set(data.map((article) => article.id));
        articles.value = [...articles.value.filter((article) => !pageIds.has(article.id)), ...data];
      } else {
        articles.value = preserveExisting
          ? preserveSelectedArticle(data, previousArticles, currentArticleId.value)
          : data;
      }
    } catch {
      // Error handled silently
    } finally {
      if (requestId === latestArticlesRequestId) isLoading.value = false;
    }
  }

  async function loadMore(): Promise<void> {
    if (hasMore.value && !isLoading.value) {
      page.value++;
      await fetchArticles(true);
    }
  }

  function setArticleSortOrder(order: ArticleSortOrder): void {
    articleSortOrder.value = order;
    localStorage.setItem('articleSortOrder', order);
  }

  function setArticleGroupBy(groupBy: ArticleGroupBy): void {
    articleGroupBy.value = groupBy;
    localStorage.setItem('articleGroupBy', groupBy);
  }

  async function fetchFeeds(): Promise<void> {
    const requestId = ++latestFeedsRequestId;
    activeFeedsRequests++;
    feedsLoading.value = true;
    feedsLoadError.value = null;

    try {
      const res = await fetch('/api/feeds');

      if (!res.ok) {
        throw new Error(`Failed to fetch feeds: HTTP ${res.status}`);
      }

      const text = await res.text();

      let data;
      try {
        data = JSON.parse(text) || [];
      } catch (e) {
        console.error('[App Store] JSON parse error:', e);
        console.error('[App Store] Response text (first 500 chars):', text.substring(0, 500));
        throw e;
      }

      if (!Array.isArray(data)) {
        throw new Error('Failed to fetch feeds: response is not an array');
      }

      // Only the newest refresh may replace the feed list.
      if (requestId !== latestFeedsRequestId) return;

      feeds.value = data;
      feedsLoadError.value = null;

      // Fetch unread counts and filter counts after fetching feeds
      await fetchUnreadCounts();
      await fetchFilterCounts();
      // Fetch tags after fetching feeds
      await fetchTags();
    } catch (e) {
      console.error('[App Store] Fetch feeds error:', e);
      if (requestId === latestFeedsRequestId) {
        feedsLoadError.value = e instanceof Error ? e.message : String(e);
      }
      // Keep the last successful list visible when a refresh fails.
    } finally {
      activeFeedsRequests--;
      feedsLoading.value = activeFeedsRequests > 0;
    }
  }

  async function fetchTags(): Promise<void> {
    try {
      const res = await fetch('/api/tags');
      const data = await res.json();
      tags.value = data || [];
    } catch (e) {
      console.error('[App Store] Fetch tags error:', e);
      tags.value = [];
    }
  }

  async function fetchUnreadCounts(): Promise<void> {
    try {
      const res = await fetch('/api/articles/unread-counts');
      const data = await res.json();
      unreadCounts.value = {
        total: data.total || 0,
        feedCounts: data.feed_counts || {},
      };
    } catch {
      unreadCounts.value = { total: 0, feedCounts: {} };
    }
  }

  // Filter-specific counts for sidebar filtering
  const filterCounts = ref<Record<string, Record<number | string, number>>>({
    unread: {},
    favorites: {},
    favorites_unread: {},
    read_later: {},
    read_later_unread: {},
    images: {},
    images_unread: {},
  });

  async function fetchFilterCounts(): Promise<void> {
    try {
      const res = await fetch('/api/articles/filter-counts');
      const data = await res.json();
      filterCounts.value = {
        unread: data.unread || {},
        favorites: data.favorites || {},
        favorites_unread: data.favorites_unread || {},
        read_later: data.read_later || {},
        read_later_unread: data.read_later_unread || {},
        images: data.images || {},
        images_unread: data.images_unread || {},
      };
    } catch (e) {
      console.error('[App Store] Fetch filter counts error:', e);
      filterCounts.value = {
        unread: {},
        favorites: {},
        favorites_unread: {},
        read_later: {},
        read_later_unread: {},
        images: {},
        images_unread: {},
      };
    }
  }

  async function markAllAsRead(feedId?: number, category?: string): Promise<boolean> {
    // Update the visible rows before waiting for persistence or remote sync.
    // Retain object identity so a failed request cannot restore stale rows
    // after the user has navigated to another list.
    const changed = new Set<Article>();
    articles.value.forEach((article) => {
      if (article.is_read) return;
      if (feedId !== undefined && article.feed_id !== feedId) return;
      if (category !== undefined) {
        const path = feedMap.value.get(article.feed_id)?.category || '';
        if (path !== category && !(category && path.startsWith(category + '/'))) return;
      }
      changed.add(article);
      article.is_read = true;
    });
    try {
      const params = new URLSearchParams();
      if (feedId !== undefined) params.append('feed_id', String(feedId));
      if (category !== undefined) params.append('category', category);

      const url = params.toString()
        ? `/api/articles/mark-all-read?${params.toString()}`
        : '/api/articles/mark-all-read';
      const response = await fetch(url, { method: 'POST' });
      if (!response.ok) throw new Error(`HTTP ${response.status}`);
      await Promise.all([fetchUnreadCounts(), fetchFilterCounts()]);
      return true;
    } catch {
      articles.value.forEach((article) => {
        if (changed.has(article)) article.is_read = false;
      });
      return false;
    }
  }

  // Update article summary in store
  function updateArticleSummary(articleId: number, summary: string): void {
    const articleIndex = articles.value.findIndex((a) => a.id === articleId);
    if (articleIndex !== -1) {
      articles.value[articleIndex] = {
        ...articles.value[articleIndex],
        summary,
      };
    }
  }

  // Theme Management
  function toggleTheme(): void {
    // Cycle through: light -> dark -> auto -> light
    if (themePreference.value === 'light') {
      themePreference.value = 'dark';
    } else if (themePreference.value === 'dark') {
      themePreference.value = 'auto';
    } else {
      themePreference.value = 'light';
    }
    localStorage.setItem('themePreference', themePreference.value);
    applyTheme();
  }

  function setTheme(preference: ThemePreference): void {
    themePreference.value = preference;
    localStorage.setItem('themePreference', preference);
    applyTheme();
  }

  function applyTheme(): void {
    let actualTheme: Theme = themePreference.value as Theme;

    // If auto, detect system preference
    if (themePreference.value === 'auto') {
      actualTheme = window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
    }

    theme.value = actualTheme;

    // Apply to both html and body for consistency
    const htmlElement = document.documentElement;
    if (actualTheme === 'dark') {
      htmlElement.classList.add('dark-mode');
      document.body.classList.add('dark-mode');
    } else {
      htmlElement.classList.remove('dark-mode');
      document.body.classList.remove('dark-mode');
    }
  }

  function initTheme(): void {
    // Listen for system theme changes
    const mediaQuery = window.matchMedia('(prefers-color-scheme: dark)');
    mediaQuery.addEventListener('change', () => {
      if (themePreference.value === 'auto') {
        applyTheme();
      }
    });

    // Apply initial theme
    applyTheme();
  }

  async function refreshSelectedFeeds(): Promise<boolean> {
    let feedIds: number[] = [];

    if (currentFeedId.value) {
      feedIds = [currentFeedId.value];
    } else if (currentCategory.value !== null) {
      feedIds = feeds.value
        .filter((feed) => {
          const feedCategory = feed.category || '';
          if (currentCategory.value === '') {
            return feedCategory === '';
          }
          return (
            feedCategory === currentCategory.value ||
            feedCategory.startsWith(`${currentCategory.value}/`)
          );
        })
        .map((feed) => feed.id);
    }

    const hasScopedSelection = currentFeedId.value !== null || currentCategory.value !== null;
    if (feedIds.length === 0) {
      if (hasScopedSelection) {
        return true;
      }
      return false;
    }

    refreshProgress.value.isRunning = true;
    try {
      await Promise.all(
        feedIds.map(async (id) => {
          const res = await fetch(`/api/feeds/refresh?id=${id}`, { method: 'POST' });
          if (!res.ok) {
            throw new Error(`Feed refresh API returned ${res.status}: ${res.statusText}`);
          }
        })
      );
      await fetchProgressOnce();
      pollProgress();
      return true;
    } catch (e) {
      console.error('Error refreshing selected feeds:', e);
      refreshProgress.value.isRunning = false;
      return true;
    }
  }

  // Auto Refresh
  async function refreshFeeds(syncReaders = true): Promise<void> {
    if (syncReaders) {
      // Manual refresh includes readers even when a source/category is selected.
      await startFreshRSSStatusPolling();
      for (const provider of ['freshrss', 'miniflux'] as const) {
        if (!settingsRef.value[`${provider}_enabled`]) continue;
        try {
          const syncRes = await fetch(`/api/${provider}/sync`, { method: 'POST' });
          if (!syncRes.ok && syncRes.status !== 409) {
            throw new Error(`${provider} sync API returned ${syncRes.status}`);
          }
        } catch (e) {
          console.error(`${provider} sync failed:`, e);
          window.showToast?.(t('setting.freshrss.syncFailed'), 'error');
        }
      }
    }
    if (await refreshSelectedFeeds()) {
      return;
    }

    refreshProgress.value.isRunning = true;
    try {
      // First, trigger standard refresh
      const refreshRes = await fetch('/api/refresh', { method: 'POST' });
      if (!refreshRes.ok) {
        throw new Error(`Refresh API returned ${refreshRes.status}: ${refreshRes.statusText}`);
      }
      // Verify the response is valid JSON by consuming it
      try {
        await refreshRes.json();
      } catch (e) {
        console.error('Invalid JSON response from /api/refresh:', e);
        throw new Error(`Invalid JSON response from refresh API: ${e}`, { cause: e });
      }

      // Wait a moment to check if refresh is actually running
      await new Promise((resolve) => setTimeout(resolve, 200));

      // Check progress to see if there are actually any tasks
      const progressRes = await fetch('/api/progress');
      if (!progressRes.ok) {
        throw new Error(`Progress API returned ${progressRes.status}: ${progressRes.statusText}`);
      }
      const progressData = await progressRes.json();

      // If no tasks are running, mark as completed immediately
      if (!progressData.is_running) {
        refreshProgress.value.isRunning = false;

        // Still refresh feeds and articles to get any updates from FreshRSS sync
        fetchFeeds();
        fetchArticles(false, true);
        fetchUnreadCounts();

        // Notify components that settings have been updated
        window.dispatchEvent(new CustomEvent('settings-updated'));
        return;
      }

      // If tasks are running, proceed with normal progress polling
      await fetchProgressOnce();
      pollProgress();
    } catch (e) {
      console.error('Error refreshing feeds:', e);
      refreshProgress.value.isRunning = false;
    }
  }

  async function fetchProgressOnce(): Promise<void> {
    try {
      // Wait a bit for the backend to start processing
      await new Promise((resolve) => setTimeout(resolve, 100));

      const res = await fetch('/api/progress');
      if (!res.ok) {
        throw new Error(`Progress API returned ${res.status}: ${res.statusText}`);
      }
      const data = await res.json();
      console.log('Initial progress update:', data);
      refreshProgress.value = {
        ...refreshProgress.value,
        isRunning: data.is_running,
        errors: data.errors,
        pool_task_count: data.pool_task_count,
        article_click_count: data.article_click_count,
        queue_task_count: data.queue_task_count,
      };
      console.log('Initial refreshProgress:', refreshProgress.value);
    } catch (e) {
      console.error('Error fetching initial progress:', e);
    }
  }

  let progressTimer: ReturnType<typeof setTimeout> | null = null;
  let progressController: AbortController | null = null;
  let lastArticleRevision: number | null = null;
  let displayedArticleRevision: number | null = null;

  function stopProgressPolling(): void {
    progressController?.abort();
    progressController = null;
    if (progressTimer) clearTimeout(progressTimer);
    progressTimer = null;
  }

  function pollProgress(): void {
    if (progressController) return;
    const controller = new AbortController();
    progressController = controller;
    const poll = async () => {
      let active = false;
      try {
        const res = await fetch('/api/progress', { signal: controller.signal });
        if (!res.ok) throw new Error(`Progress API returned ${res.status}`);
        const data: FeedProgressResponse = await res.json();
        if (controller.signal.aborted) return;
        const wasRunning = refreshProgress.value.isRunning;
        const previousTasks =
          (refreshProgress.value.pool_task_count ?? 0) +
          (refreshProgress.value.queue_task_count ?? 0);
        active = data.is_running === true;
        refreshProgress.value = {
          ...refreshProgress.value,
          isRunning: active,
          errors: data.errors,
          pool_task_count: data.pool_task_count ?? 0,
          article_click_count: data.article_click_count ?? 0,
          queue_task_count: data.queue_task_count ?? 0,
        };
        if (active) await fetchTaskDetails();
        const revision = typeof data.article_revision === 'number' ? data.article_revision : null;
        if (lastArticleRevision === null) displayedArticleRevision = revision;
        const changed = revision !== null && revision !== displayedArticleRevision;
        lastArticleRevision = revision;
        const completed = wasRunning && !active;
        if (completed || (changed && !active)) {
          // Publish the finished batch once, as before background polling was added.
          // Replacing the viewport for each saved feed starts translations of rows
          // that the next batch immediately replaces, interrupting ongoing reading.
          displayedArticleRevision = revision;
          await Promise.all([fetchFeeds(), fetchArticles(false, true)]);
          if (!controller.signal.aborted) {
            if (!active) clearArticleContentCache();
            window.dispatchEvent(
              new CustomEvent('article-content-updated', { detail: { recoveryOnly: active } })
            );
            if (completed) window.dispatchEvent(new CustomEvent('settings-updated'));
          }
          if (wasRunning && !active) void checkForAppUpdates();
        } else if (
          active &&
          (data.pool_task_count ?? 0) + (data.queue_task_count ?? 0) < previousTasks
        ) {
          // Completed feeds can update sidebar counts/errors without replacing
          // the article viewport or restarting its automatic translations.
          await fetchFeeds();
        }
      } catch {
        // A temporary failure must not stop observing future background refreshes.
      } finally {
        if (!controller.signal.aborted) progressTimer = setTimeout(poll, active ? 500 : 5000);
      }
    };
    void poll();
  }

  // Track each reader separately so the first completed sync refreshes the UI too.
  let freshrssPollInterval: ReturnType<typeof setInterval> | null = null;
  let readerPollController: AbortController | null = null;
  const lastReaderSyncStates = new Map<string, { time: string | null; isSyncing: boolean }>();
  async function startFreshRSSStatusPolling(): Promise<void> {
    stopFreshRSSStatusPolling();
    const controller = new AbortController();
    readerPollController = controller;
    const lastTimes = lastReaderSyncStates;
    let polling = false;
    try {
      const res = await fetch('/api/settings', { signal: controller.signal });
      if (!res.ok) return;
      const data = await res.json();
      const providers = (['freshrss', 'miniflux'] as const).filter(
        (p) => data[`${p}_enabled`] === 'true'
      );
      if (!providers.length || controller.signal.aborted) return;
      const poll = async () => {
        if (polling || controller.signal.aborted) return;
        polling = true;
        try {
          let changed = false;
          for (const provider of providers) {
            const status = await fetch(`/api/${provider}/status`, { signal: controller.signal });
            if (!status.ok) continue;
            const data: ReaderSyncStatus = await status.json();
            const time: string | null = data.last_sync_time;
            const isSyncing = data.is_syncing === true;
            const previous = lastTimes.get(provider);
            if (previous && (previous.time !== time || (previous.isSyncing && !isSyncing))) {
              changed = true;
            }
            lastTimes.set(provider, { time, isSyncing });
          }
          if (changed && !controller.signal.aborted)
            await Promise.all([fetchFeeds(), fetchArticles(false, true)]);
        } catch {
          /* Retry on the next interval, unless stopped. */
        } finally {
          polling = false;
        }
      };
      await poll();
      if (!controller.signal.aborted) freshrssPollInterval = setInterval(poll, 5000);
    } catch {
      /* Settings may be unavailable while shutting down. */
    }
  }
  function stopFreshRSSStatusPolling(): void {
    readerPollController?.abort();
    readerPollController = null;
    if (freshrssPollInterval) clearInterval(freshrssPollInterval);
    freshrssPollInterval = null;
  }

  async function checkForAppUpdates(): Promise<void> {
    if (mobileControls.value) return;
    try {
      const res = await fetch('/api/check-updates');
      if (res.ok) {
        const data = await res.json();

        // Only proceed if there's an update available and a download URL
        if (data.has_update && data.download_url) {
          // Check if auto-update is enabled before downloading
          const { settings } = useSettings();

          const autoUpdate = 'auto_update' in settings.value && settings.value.auto_update === true;
          if (autoUpdate) {
            console.log('[DEBUG] Auto-downloading update...');
            // Auto download and install in background
            autoDownloadAndInstall(data.download_url, data.asset_name);
          } else {
            console.log('[DEBUG] Auto-update disabled, showing notification only');
            // Just show notification that update is available
            if (window.showToast) {
              window.showToast(`Update available: v${data.latest_version}`, 'info', 5000);
            }
          }
        }
      }
    } catch {
      console.error('Auto-update check failed');
      // Silently fail - don't disrupt user experience
    }
  }

  async function autoDownloadAndInstall(downloadUrl: string, assetName?: string): Promise<void> {
    try {
      const headers = await updateRequestHeaders();
      // Download the update in background
      const downloadRes = await fetch('/api/download-update', {
        method: 'POST',
        headers,
        body: JSON.stringify({
          download_url: downloadUrl,
          asset_name: assetName,
        }),
      });

      if (!downloadRes.ok) {
        console.error('Auto-download failed');
        return;
      }

      const downloadData = await downloadRes.json();
      if (!downloadData.success || !downloadData.file_path) {
        console.error('Auto-download failed: Invalid response');
        return;
      }

      // Wait a moment to ensure file is fully written
      await new Promise((resolve) => setTimeout(resolve, 500));

      // Install the update
      const installRes = await fetch('/api/install-update', {
        method: 'POST',
        headers,
        body: JSON.stringify({
          file_path: downloadData.file_path,
        }),
      });

      if (!installRes.ok) {
        console.error('Auto-install failed');
        return;
      }

      const installData = await installRes.json();
      if (installData.success && window.showToast) {
        window.showToast('Update installed. Restart to apply.', 'success');
      }
    } catch {
      console.error('Auto-update failed');
      // Silently fail - don't disrupt user experience
    }
  }

  const autoRefreshScheduler = createAutoRefreshScheduler(
    () => refreshFeeds(false),
    () => !refreshProgress.value.isRunning
  );

  function startAutoRefresh(minutes: number): void {
    autoRefreshScheduler.start(minutes);
  }

  function toggleShowOnlyUnread(): void {
    showOnlyUnread.value = !showOnlyUnread.value;
    localStorage.setItem('showOnlyUnread', String(showOnlyUnread.value));
    if (currentFilter.value !== 'imageGallery') {
      void fetchArticles(false);
    }
  }

  function setActiveFilters(filters: FilterCondition[]): void {
    activeFilters.value = filters;
  }

  function setFilteredArticlesFromServer(articles: Article[]): void {
    filteredArticlesFromServer.value = articles;
  }

  function setArticleNavigationContext(articles: Article[] | null): void {
    articleNavigationContext.value = articles;
  }

  function setIsFilterLoading(loading: boolean): void {
    isFilterLoading.value = loading;
  }

  async function fetchTaskDetails(): Promise<void> {
    try {
      const res = await fetch('/api/progress/task-details');
      if (res.ok) {
        const data = await res.json();
        refreshProgress.value = {
          ...refreshProgress.value,
          pool_tasks: data.pool_tasks,
          queue_tasks: data.queue_tasks,
        };
      }
    } catch (e) {
      console.error('Error fetching task details:', e);
    }
  }

  return {
    // State
    articles,
    feeds,
    feedsLoading,
    feedsLoadError,
    feedMap,
    tags,
    tagMap,
    unreadCounts,
    filterCounts,
    currentFilter,
    currentFeedId,
    currentCategory,
    currentArticleId,
    tempSelection,
    isLoading,
    page,
    hasMore,
    searchQuery,
    themePreference,
    theme,
    refreshProgress,
    showOnlyUnread,
    articleSortOrder,
    articleGroupBy,
    activeFilters,
    filteredArticlesFromServer,
    articleNavigationContext,
    navigableArticles,
    isFilterLoading,
    articleViewModePreferences,

    // Actions
    setFilter,
    setFeed,
    selectFeedInArticleList,
    setCategory,
    fetchArticles,
    loadMore,
    fetchFeeds,
    fetchTags,
    fetchUnreadCounts,
    fetchFilterCounts,
    markAllAsRead,
    updateArticleSummary,
    toggleTheme,
    setTheme,
    applyTheme,
    initTheme,
    refreshFeeds,
    pollProgress,
    stopProgressPolling,
    startFreshRSSStatusPolling,
    stopFreshRSSStatusPolling,
    checkForAppUpdates,
    startAutoRefresh,
    toggleShowOnlyUnread,
    setArticleSortOrder,
    setArticleGroupBy,
    setActiveFilters,
    setFilteredArticlesFromServer,
    setArticleNavigationContext,
    setIsFilterLoading,
    fetchTaskDetails,
  };
});
