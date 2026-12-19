<script setup lang="ts">
import { computed, nextTick, ref, useId, useTemplateRef, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import {
  PhArrowClockwise,
  PhCaretDown,
  PhCode,
  PhEnvelopeSimple,
  PhEye,
  PhRss,
  PhSlidersHorizontal,
  PhTreeStructure,
} from '@phosphor-icons/vue';
import type { Feed } from '@/types/models';
import { useFeedForm } from '@/composables/feed/useFeedForm';
import { useDiscardGuard } from '@/composables/ui/useSettingsEditorGuard';
import { useFeedPreview } from '@/composables/feed/useFeedPreview';
import FeedPreview from './FeedPreview.vue';
import { useSettings } from '@/composables/core/useSettings';
import BaseModal from '@/components/common/BaseModal.vue';
import OverlayTabs from '@/components/common/OverlayTabs.vue';
import ModalFooter from '@/components/common/ModalFooter.vue';
import UrlInput from './parts/UrlInput.vue';
import ScriptSelector from './parts/ScriptSelector.vue';
import XPathConfig from './parts/XPathConfig.vue';
import EmailConfig from './parts/EmailConfig.vue';
import CategorySelector from './parts/CategorySelector.vue';
import TagSelector from './parts/TagSelector.vue';
import FeedContentOptions from './parts/FeedContentOptions.vue';
import AdvancedSettings from './parts/AdvancedSettings.vue';
import FeedOptionsPanel from './parts/FeedOptionsPanel.vue';
import { mobileControls } from '@/composables/ui/useReaderLayout';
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

const sourceId = useId();
const sourceTypes = computed(() => [
  { id: 'url' as const, icon: PhRss, label: t('modal.feed.sourceRSS') },
  { id: 'script' as const, icon: PhCode, label: t('modal.feed.sourceScript') },
  { id: 'xpath' as const, icon: PhTreeStructure, label: 'XPath' },
  { id: 'email' as const, icon: PhEnvelopeSimple, label: t('modal.feed.sourceEmail') },
]);
const previewTrigger = useTemplateRef<HTMLButtonElement>('previewTrigger');
const previewHeading = useTemplateRef<HTMLElement>('previewHeading');
const urlField = useTemplateRef<InstanceType<typeof UrlInput>>('urlField');
const submitError = ref('');
const saveErrorKey = computed(() =>
  props.mode === 'add' ? 'common.errors.addingFeed' : 'common.errors.savingSettings'
);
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
    props.mode !== 'add' ||
    category.value ||
    showCustomCategory.value ||
    isSubmitting.value ||
    existingCategories.value.length === 0
  )
    return null;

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

watch(
  categoryRequest,
  (input, _, onCleanup) => {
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
  },
  { immediate: true }
);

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
  void nextTick(() => previewHeading.value?.focus());
  void loadPreview({
    url: url.value.trim(),
    proxy_enabled: proxyMode.value !== 'none',
    proxy_url: proxyMode.value === 'custom' ? buildProxyUrl() : '',
  });
}
function backFromPreview() {
  resetPreview();
  showPreview.value = false;
  void nextTick(() => previewTrigger.value?.focus());
}

// A change of source tab alone is navigation. Keep edits in inactive tabs
// protected as well, including a partially filled custom proxy.
const fields = [
  title, url, category, scriptPath, hideFromTimeline, isImageMode, xpathType, xpathItem,
  xpathItemTitle, xpathItemContent, xpathItemUri, xpathItemAuthor, xpathItemTimestamp,
  xpathItemTimeFormat, xpathItemThumbnail, xpathItemCategories, xpathItemUid,
  articleViewMode, proxyMode, proxyType, proxyHost, proxyPort, proxyUsername, proxyPassword,
  refreshMode, refreshInterval, autoExpandContent, emailAddress, imapServer, imapPort,
  emailUsername, emailPassword, emailFolder,
];
const initialValues = fields.map((field) => field.value);
const initialTags = [...selectedTags.value];
const { canLeave, dismiss } = useDiscardGuard(
  () => window.innerWidth < 768 && (
    fields.some((field, i) => field.value !== initialValues[i]) ||
    initialTags.length !== selectedTags.value.length ||
    initialTags.some((tag) => !selectedTags.value.includes(tag))
  ),
  () => isSubmitting.value,
  close
);

function canClose() {
  if (isSubmitting.value) return false;
  if (!showPreview.value) return canLeave();
  backFromPreview();
  return false;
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
    const confirmed = await window.showConfirm({
      title: t('modal.feed.reloadFeed'),
      message: t('modal.feed.reloadFeedConfirm', { name: props.feed.title }),
      confirmText: t('modal.feed.reloadFeed'),
      isDanger: true,
    });
    if (!confirmed) return;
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
  if (!url.value.startsWith('rsshub://')) url.value = 'rsshub://';
  void nextTick(() => urlField.value?.focus());
}

async function submit() {
  if (isSubmitting.value || !isFormValid.value) {
    return;
  }
  isSubmitting.value = true;
  submitError.value = '';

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
          submitError.value = t('modal.feed.duplicateFeedURL');
        }
        return;
      }

      submitError.value = [t(saveErrorKey.value), errorText].filter(Boolean).join(' — ');
    }
  } catch {
    submitError.value = t(saveErrorKey.value);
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
  <BaseModal
    :title="modalTitle"
    :size="showPreview || feedType === 'xpath' || feedType === 'email' ? '2xl' : 'xl'"
    :z-index="70"
    :loading="isSubmitting"
    :closable="!showPreview"
    :before-close="canClose"
    @close="close"
  >
    <template #header>
      <h3 ref="previewHeading" tabindex="-1" class="overlay-focus-anchor feed-form-title">
        {{ modalTitle }}
      </h3>
    </template>
    <FeedPreview
      v-if="showPreview"
      :preview="preview"
      :loading="isPreviewLoading"
      :failed="previewFailed"
      @retry="startPreview"
    />
    <fieldset v-else :disabled="isSubmitting" class="feed-form min-w-0">
      <OverlayTabs
        v-model="feedType"
        :items="sourceTypes"
        :id-prefix="sourceId"
        :label="t('modal.feed.sourceType')"
        :disabled="isSubmitting"
      />
      <div
        :id="sourceId + '-panel-' + feedType"
        role="tabpanel"
        :aria-labelledby="sourceId + '-tab-' + feedType"
        class="feed-source-panel"
      >
        <template v-if="feedType === 'url'">
          <div class="feed-url-row">
            <UrlInput ref="urlField" v-model="url" :mode="mode" :is-invalid="isUrlInvalid" />
            <button
              v-if="mode === 'add'"
              ref="previewTrigger"
              type="button"
              class="overlay-button overlay-secondary"
              :disabled="!canPreview || isSubmitting"
              @click="startPreview"
            >
              <PhEye :size="17" aria-hidden="true" />
              {{ t('modal.feed.previewTitle') }}
            </button>
          </div>
          <button
            v-if="isRSSHubEnabled"
            type="button"
            class="source-link"
            @click="insertRSSHubPrefix"
          >
            <img src="/assets/plugin_icons/rsshub.svg" class="size-3" alt="" />
            {{ t('modal.feed.useRSSHub') }}
          </button>
        </template>
        <ScriptSelector
          v-else-if="feedType === 'script'"
          v-model="scriptPath"
          :mode="mode"
          :is-invalid="mode === 'add' && isScriptInvalid"
          :available-scripts="availableScripts"
          :scripts-dir="scriptsDir"
          @open-scripts-folder="openScriptsFolder"
        />
        <XPathConfig
          v-else-if="feedType === 'xpath'"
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
        <EmailConfig
          v-else-if="feedType === 'email'"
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
      </div>

      <label class="feed-title-field block">
        <span class="mb-1 block text-sm font-medium">
          {{ t('common.form.title') }}
        </span>
        <input
          v-model="title"
          type="text"
          :placeholder="mode === 'add' ? t('modal.feed.titlePlaceholder') : ''"
          class="input-field w-full"
        />
      </label>

      <section class="feed-organization" :aria-label="t('modal.feed.organization')">
        <h4 class="mb-2.5 text-sm font-semibold">{{ t('modal.feed.organization') }}</h4>
        <div class="feed-taxonomy">
          <div class="min-w-0">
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
          </div>
          <TagSelector :selected-tags="selectedTags" @update:selected-tags="selectedTags = $event" />
        </div>
      </section>

      <!-- Advanced Settings Toggle -->
      <div class="feed-advanced-toggle">
        <button
          type="button"
          class="overlay-button overlay-secondary"
          :aria-expanded="showAdvancedSettings"
          :class="{ 'w-full': mobileControls }"
          :aria-haspopup="mobileControls ? 'dialog' : undefined"
          @click="showAdvancedSettings = !showAdvancedSettings"
        >
          <PhSlidersHorizontal
            :size="18"
            :weight="showAdvancedSettings ? 'fill' : 'regular'"
            aria-hidden="true"
          />
          <span>
            {{
              mobileControls ? t('modal.feed.advanced') : showAdvancedSettings
                ? t('setting.reading.hideAdvancedSettings')
                : t('setting.reading.showAdvancedSettings')
            }}
          </span>
          <PhCaretDown
            :size="15"
            class="ms-auto motion-safe:transition-transform"
            :class="{ '-rotate-90': mobileControls, 'rotate-180': !mobileControls && showAdvancedSettings }"
            aria-hidden="true"
          />
        </button>
      </div>

      <FeedOptionsPanel v-if="showAdvancedSettings" @close="showAdvancedSettings = false">
        <FeedContentOptions
          v-if="mode === 'edit' && feed"
          :feed-id="feed.id"
        />
        <AdvancedSettings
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
      </FeedOptionsPanel>
    </fieldset>

    <!-- Footer -->
    <template #footer>
      <p
        v-if="submitError"
        role="alert"
        class="mb-2 max-h-24 overflow-auto break-words text-sm text-[var(--overlay-danger)]"
      >
        {{ submitError }}
      </p>
      <ModalFooter
        align="right"
        class="sm:w-full"
        :secondary-button="{
          label: showPreview ? t('common.back') : t('common.cancel'),
          disabled: isSubmitting,
          onClick: showPreview ? backFromPreview : dismiss,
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
            v-if="mode === 'edit' && feed"
            type="button"
            class="overlay-button overlay-ghost me-auto"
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
.feed-form-title {
  color: var(--ui-heading);
  font-size: 1.125rem;
  font-weight: 600;
}

.feed-form {
  container-type: inline-size;
  padding: 1rem clamp(0.875rem, 3vw, 1.5rem) 1.25rem;
}

.feed-source-panel {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 0.625rem;
  padding: 0.875rem;
  background: var(--overlay-inset);
}

.feed-url-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: end;
  gap: 0.625rem;
}

.feed-url-row > :only-child {
  grid-column: 1 / -1;
}

.feed-title-field {
  margin-block: 1rem;
}

.feed-organization {
  border-top: 1px solid var(--overlay-line);
  padding-top: 0.875rem;
}

.feed-taxonomy {
  display: grid;
  gap: 0 1rem;
}

.feed-advanced-toggle {
  padding-block-start: 0.875rem;
  border-top: 1px solid var(--overlay-line);
}

@container (min-width: 26rem) {
  .feed-taxonomy {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@container (max-width: 25rem) {
  .feed-url-row {
    grid-template-columns: minmax(0, 1fr);
  }

  .feed-form :deep(.overlay-tabs) {
    gap: 0;
  }
  .feed-form :deep(.overlay-tab) {
    flex: 1 1 0;
    flex-direction: column;
    font-size: 0.8125rem;
  }
}

.source-link {
  justify-self: start;
  display: inline-flex;
  gap: 0.375rem;
  align-items: center;
  min-height: 2rem;
  color: var(--accent-color);
  font-size: 0.8125rem;
  font-weight: 550;
}

@media (width < 768px) {
  .feed-form { padding-top: 0.25rem; }
  .source-link { min-height: 44px; }
  .feed-source-panel :deep(button[aria-pressed]) { min-height: 44px; flex: 1 1 25%; }
}

.source-link:not(:disabled):hover {
  text-decoration: underline;
}
.source-link:disabled {
  color: var(--text-secondary);
  opacity: 0.55;
}
</style>
