<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhArrowClockwise, PhCaretDown, PhCaretRight } from '@phosphor-icons/vue';
import type { Feed } from '@/types/models';
import { useFeedForm } from '@/composables/feed/useFeedForm';
import { useFeedPreview } from '@/composables/feed/useFeedPreview';
import FeedPreview from './FeedPreview.vue';
import { useSettings } from '@/composables/core/useSettings';
import BaseModal from '@/components/common/BaseModal.vue';
import ModalFooter from '@/components/common/ModalFooter.vue';
import UrlInput from './parts/UrlInput.vue';
import ScriptSelector from './parts/ScriptSelector.vue';
import XPathConfig from './parts/XPathConfig.vue';
import EmailConfig from './parts/EmailConfig.vue';
import CategorySelector from './parts/CategorySelector.vue';
import TagSelector from './parts/TagSelector.vue';
import FeedContentOptions from './parts/FeedContentOptions.vue';
import AdvancedSettings from './parts/AdvancedSettings.vue';
import { useAppStore } from '@/stores/app';

interface Props {
  mode: 'add' | 'edit';
  feed?: Feed;
}

const props = defineProps<Props>();

const { t } = useI18n();
const { settings } = useSettings();
const store = useAppStore();
const isReloading = ref(false);

// Check if RSSHub is enabled
const isRSSHubEnabled = computed(() => {
  return settings.value?.rsshub_enabled === true;
});

// Use the shared feed form composable
const {
  imageGalleryEnabled,
  feedType,
  title,
  url,
  category,
  categorySelection,
  showCustomCategory,
  scriptPath,
  hideFromTimeline,
  isImageMode,
  xpathType,
  xpathItem,
  xpathItemTitle,
  xpathItemContent,
  xpathItemUri,
  xpathItemAuthor,
  xpathItemTimestamp,
  xpathItemTimeFormat,
  xpathItemThumbnail,
  xpathItemCategories,
  xpathItemUid,
  articleViewMode,
  proxyMode,
  proxyType,
  proxyHost,
  proxyPort,
  proxyUsername,
  proxyPassword,
  refreshMode,
  refreshInterval,
  autoExpandContent,
  isSubmitting,
  showAdvancedSettings,
  availableScripts,
  scriptsDir,
  existingCategories,
  isFormValid,
  isUrlInvalid,
  isScriptInvalid,
  isXpathItemInvalid,
  handleCategoryChange,
  buildProxyUrl,
  getRefreshInterval,
  resetForm,
  openScriptsFolder,
  // Email fields
  emailAddress,
  imapServer,
  imapPort,
  emailUsername,
  emailPassword,
  emailFolder,
  selectedTags,
} = useFeedForm(props.feed);

const showPreview = ref(false);
const {
  preview,
  isLoading: isPreviewLoading,
  failed: previewFailed,
  load: loadPreview,
  reset: resetPreview,
} = useFeedPreview();
const canPreview = computed(
  () =>
    props.mode === 'add' && feedType.value === 'url' && !!url.value.trim() && !isUrlInvalid.value
);
const suggestedCategory = ref('');
const categoryRequest = computed(() => {
  if (
    props.mode !== 'add' || category.value || showCustomCategory.value ||
    isSubmitting.value || existingCategories.value.length === 0
  ) return null;

  if (feedType.value === 'url') {
    if (!canPreview.value || url.value.trim() === 'rsshub://') return null;
    return {
      url: url.value.trim(),
      proxy_enabled: proxyMode.value !== 'none',
      proxy_url: proxyMode.value === 'custom' ? buildProxyUrl() : '',
    };
  }
  return title.value.trim().length >= 2 ? { title: title.value.trim() } : null;
});

watch(categoryRequest, (input, _, onCleanup) => {
  suggestedCategory.value = '';
  if (!input) return;
  const request = new AbortController();
  const timer = setTimeout(async () => {
    try {
      const response = await fetch('/api/feeds/suggest-category', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(input),
        signal: request.signal,
      });
      if (!response.ok) return;
      const result: { category: string } = await response.json();
      if (!request.signal.aborted && existingCategories.value.includes(result.category)) {
        suggestedCategory.value = result.category;
      }
    } catch {
      // Classification is optional and must never interrupt subscription setup.
    }
  }, 850);
  onCleanup(() => {
    clearTimeout(timer);
    request.abort();
  });
}, { immediate: true });

watch(
  [url, feedType, proxyMode, proxyType, proxyHost, proxyPort, proxyUsername, proxyPassword],
  () => {
    resetPreview();
    showPreview.value = false;
  }
);

function startPreview() {
  if (!canPreview.value || isSubmitting.value) return;
  showPreview.value = true;
  void loadPreview({
    url: url.value.trim(),
    proxy_enabled: proxyMode.value !== 'none',
    proxy_url: proxyMode.value === 'custom' ? buildProxyUrl() : '',
  });
}
function backFromPreview() {
  resetPreview();
  showPreview.value = false;
}

const emit = defineEmits<{
  close: [];
  added: [feedId?: number];
  updated: [];
}>();

function close() {
  emit('close');
}

async function reloadFeed() {
  if (!props.feed || isReloading.value) return;

  isReloading.value = true;
  try {
    const response = await fetch(`/api/feeds/refresh?id=${props.feed.id}&reset_read=true`, {
      method: 'POST',
    });
    if (!response.ok) throw new Error(`Feed refresh failed: ${response.status}`);
    window.showToast(t('modal.feed.feedRefreshStarted'), 'success');
    store.pollProgress();
  } catch (error) {
    console.error('Failed to reload feed:', error);
    window.showToast(t('modal.feed.feedRefreshFailed'), 'error');
  } finally {
    isReloading.value = false;
  }
}

function insertRSSHubPrefix() {
  url.value = 'rsshub://';
}

async function submit() {
  if (!isFormValid.value) {
    return;
  }
  isSubmitting.value = true;

  try {
    const body: Record<string, string | boolean | number | number[]> = {
      category: category.value,
      title: title.value,
      hide_from_timeline: hideFromTimeline.value,
      is_image_mode: isImageMode.value,
      refresh_interval: getRefreshInterval(),
      tags: selectedTags.value,
    };

    // Handle proxy settings
    if (proxyMode.value === 'custom') {
      body.proxy_enabled = true;
      body.proxy_url = buildProxyUrl();
    } else if (proxyMode.value === 'global') {
      body.proxy_enabled = true;
      body.proxy_url = '';
    } else {
      body.proxy_enabled = false;
      body.proxy_url = '';
    }

    if (feedType.value === 'url') {
      body.url = url.value.trim();
      if (props.mode === 'edit') {
        body.script_path = '';
      }
    } else if (feedType.value === 'script') {
      if (props.mode === 'add') {
        body.script_path = scriptPath.value;
      } else {
        body.url = scriptPath.value ? 'script://' + scriptPath.value : props.feed!.url;
        body.script_path = scriptPath.value;
      }
    } else if (feedType.value === 'xpath') {
      body.url = url.value.trim();
      if (props.mode === 'edit') {
        body.script_path = '';
      }
      body.type = xpathType.value;
      body.xpath_item = xpathItem.value;
      body.xpath_item_title = xpathItemTitle.value;
      body.xpath_item_content = xpathItemContent.value;
      body.xpath_item_uri = xpathItemUri.value;
      body.xpath_item_author = xpathItemAuthor.value;
      body.xpath_item_timestamp = xpathItemTimestamp.value;
      body.xpath_item_time_format = xpathItemTimeFormat.value;
      body.xpath_item_thumbnail = xpathItemThumbnail.value;
      body.xpath_item_categories = xpathItemCategories.value;
      body.xpath_item_uid = xpathItemUid.value;
    } else if (feedType.value === 'email') {
      body.type = 'email';
      body.email_address = emailAddress.value;
      body.email_imap_server = imapServer.value;
      body.email_imap_port = imapPort.value;
      body.email_username = emailUsername.value;
      body.email_password = emailPassword.value;
      body.email_folder = emailFolder.value;
    }

    // Add article view mode
    body.article_view_mode = articleViewMode.value;

    // Add auto expand content mode
    // For XPath feeds: if there's a link xpath but no content xpath, auto-enable full article extraction
    if (feedType.value === 'xpath' && !body.xpath_item_content && body.xpath_item_uri) {
      body.auto_expand_content = 'enabled';
    } else {
      body.auto_expand_content = autoExpandContent.value;
    }

    if (props.mode === 'edit') {
      body.id = props.feed!.id;
    }

    // Note: RSSHub URLs (rsshub://) are now handled through the standard feed endpoints
    // to ensure all advanced settings (hide_from_timeline, is_image_mode, etc.) are properly saved

    const endpoint = props.mode === 'add' ? '/api/feeds/add' : '/api/feeds/update';
    const res = await fetch(endpoint, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    });

    if (res.ok) {
      if (props.mode === 'add') {
        const result = await res.json().catch(() => ({}));
        emit('added', result.feed_id);
        resetForm();
        window.showToast(t('modal.feed.feedAddedSuccess'), 'success');
      } else {
        emit('updated');
        window.showToast(t('modal.feed.feedUpdatedSuccess'), 'success');
      }
      close();
    } else {
      // Read error message from response
      const errorText = await res.text();

      // Check if it's a duplicate URL error (409 Conflict)
      if (res.status === 409 || errorText.includes('already exists')) {
        let existingFeedId: number | undefined;
        try {
          const errorData = JSON.parse(errorText);
          existingFeedId = errorData.existing_feed_id;
        } catch {
          existingFeedId = undefined;
        }

        if (existingFeedId) {
          emit('added', existingFeedId);
          close();
          window.showToast(t('modal.feed.duplicateFeedSelected'), 'info');
        } else {
          window.showToast(t('modal.feed.duplicateFeedURL'), 'error');
        }
        return;
      }

      // Check if it's an XPath error for better display
      if (feedType.value === 'xpath' && errorText.includes('XPath')) {
        // For XPath errors, show a more detailed toast
        const errorKey = props.mode === 'add' ? 'errorAddingFeed' : 'errorUpdatingFeed';
        const title = t(errorKey);
        let formattedMessage = `${title}:\n${errorText}`;

        window.showToast(formattedMessage, 'error', 8000); // Show for 8 seconds for XPath errors
      } else {
        // For other errors, show the standard format
        const errorKey = props.mode === 'add' ? 'errorAddingFeed' : 'errorUpdatingFeed';
        window.showToast(`${t(errorKey)}: ${errorText}`, 'error');
      }
    }
  } catch {
    const errorKey = props.mode === 'add' ? 'errorAddingFeed' : 'errorUpdatingFeed';
    window.showToast(t(errorKey), 'error');
  } finally {
    isSubmitting.value = false;
  }
}

// Computed modal title
const modalTitle = computed(() => {
  if (showPreview.value) return t('modal.feed.previewTitle');
  return props.mode === 'add' ? t('modal.feed.addNewFeed') : t('modal.feed.editFeed');
});

// Computed submit button text
const submitButtonText = computed(() => {
  if (isSubmitting.value) {
    return props.mode === 'add' ? t('modal.feed.adding') : t('common.pagination.saving');
  }
  return props.mode === 'add' ? t('modal.feed.addSubscription') : t('common.action.saveChanges');
});
</script>

<template>
  <BaseModal :title="modalTitle" :size="showPreview ? 'lg' : 'md'" :z-index="70" @close="close">
    <FeedPreview
      v-if="showPreview"
      :preview="preview"
      :loading="isPreviewLoading"
      :failed="previewFailed"
      @retry="startPreview"
    />
    <!-- Form Content -->
    <div v-else class="p-4 sm:p-6 scroll-smooth">
      <div class="mb-3 sm:mb-4">
        <label class="block mb-1 sm:mb-1.5 font-semibold text-xs sm:text-sm text-text-secondary">
          {{ t('common.form.title') }}
        </label>
        <input
          v-model="title"
          type="text"
          :placeholder="mode === 'add' ? t('modal.feed.titlePlaceholder') : ''"
          class="input-field"
        />
      </div>

      <!-- Content switching with different modes -->
      <!-- URL Input (default mode) -->
      <div v-if="feedType === 'url'" key="url-mode" class="mb-3 sm:mb-4">
        <UrlInput v-model="url" :mode="mode" :is-invalid="mode === 'add' && isUrlInvalid" />

        <!-- Mode switching links -->
        <div class="mt-3 text-center">
          <div class="text-xs text-text-tertiary">
            {{ mode === 'add' ? t('common.text.orTry') : t('common.action.switchTo') }}
            <button
              type="button"
              class="text-xs text-accent hover:underline mx-1"
              @click="feedType = 'script'"
            >
              {{ t('setting.customization.script') }}
            </button>
            {{ t('common.text.or') }}
            <button
              type="button"
              class="text-xs text-accent hover:underline mx-1"
              @click="feedType = 'xpath'"
            >
              {{ t('modal.feed.xpath') }}
            </button>
            {{ t('common.text.or') }}
            <button
              type="button"
              class="text-xs text-accent hover:underline mx-1"
              @click="feedType = 'email'"
            >
              {{ t('modal.feed.email') }}
            </button>
            <template v-if="isRSSHubEnabled">
              {{ t('common.text.or') }}
              <button
                type="button"
                class="text-xs text-accent hover:underline mx-1 inline-flex items-center gap-1"
                @click="insertRSSHubPrefix"
              >
                <img src="/assets/plugin_icons/rsshub.svg" class="w-3 h-3" alt="RSSHub" />
                RSSHub
              </button>
            </template>
          </div>
        </div>
      </div>

      <!-- Script Selection (advanced mode) -->
      <div v-else-if="feedType === 'script'" key="script-mode" class="mb-3 sm:mb-4">
        <!-- Back to URL link -->
        <div class="mb-3 text-center">
          <button
            type="button"
            class="text-xs text-accent hover:underline transition-colors"
            @click="feedType = 'url'"
          >
            ← {{ t('article.action.backToUrl') }}
          </button>
        </div>

        <!-- Script Selection Component -->
        <ScriptSelector
          v-model="scriptPath"
          :mode="mode"
          :is-invalid="mode === 'add' && isScriptInvalid"
          :available-scripts="availableScripts"
          :scripts-dir="scriptsDir"
          @open-scripts-folder="openScriptsFolder"
        />

        <!-- Switch to other mode links -->
        <div class="mt-3 text-center">
          <div class="text-xs text-text-tertiary">
            {{ mode === 'add' ? t('common.text.orTry') : t('common.action.switchTo') }}
            <button
              type="button"
              class="text-xs text-accent hover:underline mx-1"
              @click="feedType = 'url'"
            >
              {{ t('modal.feed.rssUrl') }}
            </button>
            {{ t('common.text.or') }}
            <button
              type="button"
              class="text-xs text-accent hover:underline mx-1"
              @click="feedType = 'xpath'"
            >
              {{ t('modal.feed.xpath') }}
            </button>
            {{ t('common.text.or') }}
            <button
              type="button"
              class="text-xs text-accent hover:underline mx-1"
              @click="feedType = 'email'"
            >
              {{ t('modal.feed.email') }}
            </button>
            <template v-if="isRSSHubEnabled">
              {{ t('common.text.or') }}
              <button
                type="button"
                class="text-xs text-accent hover:underline mx-1 inline-flex items-center gap-1"
                @click="insertRSSHubPrefix"
              >
                <img src="/assets/plugin_icons/rsshub.svg" class="w-3 h-3" alt="RSSHub" />
                RSSHub
              </button>
            </template>
          </div>
        </div>
      </div>

      <!-- XPath Configuration (advanced mode) -->
      <div v-else-if="feedType === 'xpath'" key="xpath-mode" class="mb-3 sm:mb-4">
        <!-- Back to URL link -->
        <div class="mb-3 text-center">
          <button
            type="button"
            class="text-xs text-accent hover:underline transition-colors"
            @click="feedType = 'url'"
          >
            ← {{ t('article.action.backToUrl') }}
          </button>
        </div>

        <!-- XPath Configuration Component -->
        <XPathConfig
          :mode="mode"
          :url="url"
          :proxy-enabled="proxyMode !== 'none'"
          :proxy-url="proxyMode === 'custom' ? buildProxyUrl() : ''"
          :xpath-type="xpathType"
          :xpath-item="xpathItem"
          :xpath-item-title="xpathItemTitle"
          :xpath-item-content="xpathItemContent"
          :xpath-item-uri="xpathItemUri"
          :xpath-item-author="xpathItemAuthor"
          :xpath-item-timestamp="xpathItemTimestamp"
          :xpath-item-time-format="xpathItemTimeFormat"
          :xpath-item-thumbnail="xpathItemThumbnail"
          :xpath-item-categories="xpathItemCategories"
          :xpath-item-uid="xpathItemUid"
          :is-xpath-item-invalid="mode === 'add' && isXpathItemInvalid"
          @update:url="url = $event"
          @update:xpath-type="xpathType = $event as 'HTML+XPath' | 'XML+XPath'"
          @update:xpath-item="xpathItem = $event"
          @update:xpath-item-title="xpathItemTitle = $event"
          @update:xpath-item-content="xpathItemContent = $event"
          @update:xpath-item-uri="xpathItemUri = $event"
          @update:xpath-item-author="xpathItemAuthor = $event"
          @update:xpath-item-timestamp="xpathItemTimestamp = $event"
          @update:xpath-item-time-format="xpathItemTimeFormat = $event"
          @update:xpath-item-thumbnail="xpathItemThumbnail = $event"
          @update:xpath-item-categories="xpathItemCategories = $event"
          @update:xpath-item-uid="xpathItemUid = $event"
        />

        <!-- Switch to other mode links -->
        <div class="mt-3 text-center">
          <div class="text-xs text-text-tertiary">
            {{ mode === 'add' ? t('common.text.orTry') : t('common.action.switchTo') }}
            <button
              type="button"
              class="text-xs text-accent hover:underline mx-1"
              @click="feedType = 'url'"
            >
              {{ t('modal.feed.rssUrl') }}
            </button>
            {{ t('common.text.or') }}
            <button
              type="button"
              class="text-xs text-accent hover:underline mx-1"
              @click="feedType = 'script'"
            >
              {{ t('setting.customization.script') }}
            </button>
            {{ t('common.text.or') }}
            <button
              type="button"
              class="text-xs text-accent hover:underline mx-1"
              @click="feedType = 'email'"
            >
              {{ t('modal.feed.email') }}
            </button>
            <template v-if="isRSSHubEnabled">
              {{ t('common.text.or') }}
              <button
                type="button"
                class="text-xs text-accent hover:underline mx-1 inline-flex items-center gap-1"
                @click="insertRSSHubPrefix"
              >
                <img src="/assets/plugin_icons/rsshub.svg" class="w-3 h-3" alt="RSSHub" />
                RSSHub
              </button>
            </template>
          </div>
        </div>
      </div>

      <!-- Email Configuration (newsletter mode) -->
      <div v-else-if="feedType === 'email'" key="email-mode" class="mb-3 sm:mb-4">
        <!-- Back to URL link -->
        <div class="mb-3 text-center">
          <button
            type="button"
            class="text-xs text-accent hover:underline transition-colors"
            @click="feedType = 'url'"
          >
            ← {{ t('article.action.backToUrl') }}
          </button>
        </div>

        <!-- Email Configuration Component -->
        <EmailConfig
          :mode="mode"
          :email-address="emailAddress"
          :imap-server="imapServer"
          :imap-port="imapPort"
          :username="emailUsername"
          :password="emailPassword"
          :folder="emailFolder"
          @update:email-address="emailAddress = $event"
          @update:imap-server="imapServer = $event"
          @update:imap-port="imapPort = $event"
          @update:username="emailUsername = $event"
          @update:password="emailPassword = $event"
          @update:folder="emailFolder = $event"
        />

        <!-- Switch to other mode links -->
        <div class="mt-3 text-center">
          <div class="text-xs text-text-tertiary">
            {{ mode === 'add' ? t('common.text.orTry') : t('common.action.switchTo') }}
            <button
              type="button"
              class="text-xs text-accent hover:underline mx-1"
              @click="feedType = 'url'"
            >
              {{ t('modal.feed.rssUrl') }}
            </button>
            {{ t('common.text.or') }}
            <button
              type="button"
              class="text-xs text-accent hover:underline mx-1"
              @click="feedType = 'xpath'"
            >
              {{ t('modal.feed.xpath') }}
            </button>
            {{ t('common.text.or') }}
            <button
              type="button"
              class="text-xs text-accent hover:underline mx-1"
              @click="feedType = 'script'"
            >
              {{ t('setting.customization.script') }}
            </button>
            <template v-if="isRSSHubEnabled">
              {{ t('common.text.or') }}
              <button
                type="button"
                class="text-xs text-accent hover:underline mx-1 inline-flex items-center gap-1"
                @click="insertRSSHubPrefix"
              >
                <img src="/assets/plugin_icons/rsshub.svg" class="w-3 h-3" alt="RSSHub" />
                RSSHub
              </button>
            </template>
          </div>
        </div>
      </div>

      <CategorySelector
        :category="category"
        :category-selection="categorySelection"
        :show-custom-category="showCustomCategory"
        :existing-categories="existingCategories"
        @update:category="category = $event"
        @update:category-selection="categorySelection = $event"
        @update:show-custom-category="showCustomCategory = $event"
        @handle-category-change="handleCategoryChange"
      />
      <button
        v-if="suggestedCategory && !category"
        type="button"
        class="-mt-2 mb-3 block text-left text-xs text-accent hover:underline"
        data-testid="suggested-feed-category"
        @click="handleCategoryChange(suggestedCategory)"
      >
        {{ t('modal.feed.suggestedCategory', { category: suggestedCategory }) }}
      </button>

      <TagSelector :selected-tags="selectedTags" @update:selected-tags="selectedTags = $event" />

      <!-- Advanced Settings Toggle -->
      <div class="mb-3 sm:mb-4">
        <button
          type="button"
          class="flex items-center gap-1 text-xs sm:text-sm text-accent hover:text-accent-hover transition-colors"
          @click="showAdvancedSettings = !showAdvancedSettings"
        >
          <PhCaretRight
            v-if="!showAdvancedSettings"
            :size="12"
            class="transition-transform duration-200"
          />
          <PhCaretDown v-else :size="12" class="transition-transform duration-200" />
          <span class="hover:underline">
            {{
              showAdvancedSettings
                ? t('setting.reading.hideAdvancedSettings')
                : t('setting.reading.showAdvancedSettings')
            }}
          </span>
        </button>
      </div>

      <!-- Advanced Settings Section (Collapsible) -->
      <FeedContentOptions
        v-if="showAdvancedSettings && mode === 'edit' && feed"
        :feed-id="feed.id"
      />
      <AdvancedSettings
        v-if="showAdvancedSettings"
        :image-gallery-enabled="imageGalleryEnabled"
        :is-image-mode="isImageMode"
        :hide-from-timeline="hideFromTimeline"
        :article-view-mode="articleViewMode"
        :auto-expand-content="autoExpandContent"
        :proxy-mode="proxyMode"
        :proxy-type="proxyType"
        :proxy-host="proxyHost"
        :proxy-port="proxyPort"
        :proxy-username="proxyUsername"
        :proxy-password="proxyPassword"
        :refresh-mode="refreshMode"
        :refresh-interval="refreshInterval"
        @update:is-image-mode="isImageMode = $event"
        @update:hide-from-timeline="hideFromTimeline = $event"
        @update:article-view-mode="articleViewMode = $event"
        @update:auto-expand-content="autoExpandContent = $event"
        @update:proxy-mode="proxyMode = $event"
        @update:proxy-type="proxyType = $event"
        @update:proxy-host="proxyHost = $event"
        @update:proxy-port="proxyPort = $event"
        @update:proxy-username="proxyUsername = $event"
        @update:proxy-password="proxyPassword = $event"
        @update:refresh-mode="refreshMode = $event"
        @update:refresh-interval="refreshInterval = $event"
      />
    </div>

    <!-- Footer -->
    <template #footer>
      <ModalFooter
        align="right"
        class="sm:w-full"
        :secondary-button="{
          label: showPreview ? t('common.back') : t('common.cancel'),
          disabled: isSubmitting,
          onClick: showPreview ? backFromPreview : close,
        }"
        :primary-button="{
          label: submitButtonText,
          disabled: isSubmitting || !isFormValid || isPreviewLoading,
          loading: isSubmitting,
          onClick: submit,
        }"
      >
        <template #left>
          <button
            v-if="mode === 'add' && feedType === 'url' && !showPreview"
            type="button"
            class="text-accent text-sm font-semibold disabled:opacity-50"
            :disabled="!canPreview || isSubmitting"
            @click="startPreview"
          >
            {{ t('modal.feed.previewTitle') }}
          </button>
          <button
            v-if="mode === 'edit' && feed"
            type="button"
            class="sm:mr-auto inline-flex items-center justify-center gap-2 px-4 sm:px-5 py-2 sm:py-2.5 rounded-lg border border-border text-sm sm:text-base font-semibold text-text-primary hover:bg-bg-tertiary transition-colors disabled:opacity-70 disabled:cursor-not-allowed"
            :disabled="isSubmitting || isReloading"
            @click="reloadFeed"
          >
            <PhArrowClockwise :size="18" :class="{ 'animate-spin': isReloading }" />
            {{ isReloading ? t('modal.feed.reloadingFeed') : t('modal.feed.reloadFeed') }}
          </button>
        </template>
      </ModalFooter>
    </template>
  </BaseModal>
</template>

<style scoped>
@reference "../../../style.css";
.input-field {
  @apply w-full p-2 sm:p-2.5 border border-border rounded-md bg-bg-tertiary text-text-primary text-xs sm:text-sm focus:border-accent focus:outline-none transition-colors;
}
</style>
