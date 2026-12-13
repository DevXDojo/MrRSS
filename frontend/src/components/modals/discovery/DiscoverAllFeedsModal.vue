<script setup lang="ts">
import { computed } from 'vue';
import { watch, onMounted } from 'vue';
import { useI18n } from 'vue-i18n';
import { useDiscoverAllFeeds } from '@/composables/discovery/useDiscoverAllFeeds';
import DiscoveryProgress from './DiscoveryProgress.vue';
import DiscoveryResults from './DiscoveryResults.vue';
import BaseModal from '@/components/common/BaseModal.vue';
import ModalFooter from '@/components/common/ModalFooter.vue';

const { t } = useI18n();

interface Props {
  show: boolean;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  close: [];
}>();

const {
  isDiscovering,
  discoveredFeeds,
  selectedFeeds,
  errorMessage,
  infoMessage,
  progressMessage,
  progressDetail,
  progressCounts,
  isSubscribing,
  hasSelection,
  allSelected,
  startDiscovery,
  toggleFeedSelection,
  selectAll,
  subscribeSelected,
  cleanup,
} = useDiscoverAllFeeds();

function close() {
  cleanup();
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

// Auto-start discovery when component is mounted and shown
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
</script>

<template>
  <BaseModal
    v-if="show"
    size="2xl"
    :z-index="70"
    :loading="isSubscribing"
    :before-close="() => !isSubscribing"
    @close="close"
  >
    <!-- Header -->
    <template #header>
      <div class="min-w-0">
        <h2 class="text-base sm:text-lg font-semibold text-text-primary">
          {{ t('modal.discovery.discoverAllFeeds') }}
        </h2>
        <p class="text-xs sm:text-sm text-text-secondary mt-1">
          {{ t('modal.discovery.discoverAllFeedsDesc') }}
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
      <div v-else-if="errorMessage" role="alert" class="discovery-error space-y-2 text-sm">
        <p>{{ errorMessage }}</p>
        <button
          type="button"
          class="overlay-button overlay-ghost -ms-2"
          @click="startDiscovery(true)"
        >
          {{ t('modal.discovery.rescanAllFeeds') }}
        </button>
      </div>

      <div
        v-else-if="infoMessage"
        class="space-y-2 py-1 text-sm text-[var(--ui-muted)]"
        role="status"
      >
        <p>{{ infoMessage }}</p>
        <button
          type="button"
          class="overlay-button overlay-ghost -ms-2"
          @click="startDiscovery(true)"
        >
          {{ t('modal.discovery.rescanAllFeeds') }}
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
