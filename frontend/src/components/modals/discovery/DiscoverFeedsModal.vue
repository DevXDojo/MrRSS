<script setup lang="ts">
import { computed } from 'vue';
import { watch, onMounted, onUnmounted } from 'vue';
import { useI18n } from 'vue-i18n';
import type { Feed } from '@/types/models';
import DiscoveryResults from './DiscoveryResults.vue';
import DiscoveryProgress from './DiscoveryProgress.vue';
import BaseModal from '@/components/common/BaseModal.vue';
import ModalFooter from '@/components/common/ModalFooter.vue';
import { useFeedDiscovery } from '@/composables/discovery/useFeedDiscovery';
import { useFeedSubscription } from '@/composables/discovery/useFeedSubscription';

const { t } = useI18n();

interface Props {
  feed: Feed;
  show: boolean;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  close: [];
}>();

// Use discovery composable
const {
  isDiscovering,
  discoveredFeeds,
  errorMessage,
  progressMessage,
  progressDetail,
  progressCounts,
  startDiscovery,
  cleanup: cleanupDiscovery,
} = useFeedDiscovery(props.feed);

// Use subscription composable
const {
  selectedFeeds,
  isSubscribing,
  hasSelection,
  allSelected,
  toggleFeedSelection,
  selectAll,
  subscribeSelected,
} = useFeedSubscription(props.feed, discoveredFeeds);

function close() {
  // Clear polling interval if active
  cleanupDiscovery();
  emit('close');
}

// Computed subscribe button text
const subscribeButtonText = computed(() => {
  if (isSubscribing.value) {
    return t('modal.feed.subscribing');
  }
  return t('modal.feed.subscribeSelected');
});

// Computed subscribe button label with count
const subscribeButtonLabel = computed(() => {
  const baseText = subscribeButtonText.value;
  if (hasSelection.value && !isSubscribing.value) {
    return `${baseText} (${selectedFeeds.value.size})`;
  }
  return baseText;
});

// Auto-start discovery when component is mounted
onMounted(() => {
  if (props.show) {
    startDiscovery();
  }
});

// Watch for modal opening and trigger discovery (for when modal is reused)
watch(
  () => props.show,
  (newShow, oldShow) => {
    if (newShow && !oldShow) {
      startDiscovery();
    }
  }
);

// Cleanup on unmount
onUnmounted(() => {
  cleanupDiscovery();
});
</script>

<template>
  <BaseModal
    v-if="show"
    size="2xl"
    :loading="isSubscribing"
    :before-close="() => !isSubscribing"
    @close="close"
  >
    <template #header>
      <div>
        <h2 class="text-base font-semibold sm:text-lg">{{ t('modal.discovery.discoverFeeds') }}</h2>
        <p class="mt-1 wrap-anywhere text-sm font-medium text-[var(--ui-accent-text)]">
          {{ feed.title }}
        </p>
      </div>
    </template>

    <!-- Content -->
    <div class="px-4 py-3 sm:px-5 sm:py-4">
      <!-- Loading State -->
      <DiscoveryProgress
        v-if="isDiscovering"
        :progress-message="progressMessage"
        :progress-detail="progressDetail"
        :progress-counts="progressCounts"
      />

      <!-- Error State -->
      <div v-else-if="errorMessage" role="status" class="discovery-error space-y-2 text-sm">
        <p>{{ errorMessage }}</p>
        <button type="button" class="overlay-button overlay-ghost -ms-2" @click="startDiscovery">
          {{ t('modal.discovery.startDiscovery') }}
        </button>
      </div>

      <!-- Results -->
      <DiscoveryResults
        v-else-if="discoveredFeeds.length > 0"
        :discovered-feeds="discoveredFeeds"
        :selected-feeds="selectedFeeds"
        :all-selected="allSelected"
        :busy="isSubscribing"
        @toggle-feed-selection="toggleFeedSelection"
        @select-all="selectAll"
      />
    </div>

    <!-- Footer -->
    <template #footer>
      <ModalFooter
        align="right"
        :secondary-button="{
          label: isDiscovering ? t('common.cancel') : t('common.close'),
          disabled: isSubscribing,
          onClick: close,
        }"
        :primary-button="
          discoveredFeeds.length && !isDiscovering
            ? {
                label: subscribeButtonLabel,
                disabled: !hasSelection || isSubscribing,
                loading: isSubscribing,
                onClick: subscribeSelected,
              }
            : undefined
        "
      />
    </template>
  </BaseModal>
</template>
