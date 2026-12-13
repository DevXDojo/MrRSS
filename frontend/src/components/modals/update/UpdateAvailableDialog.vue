<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhDownloadSimple, PhCircleNotch, PhGear } from '@phosphor-icons/vue';
import BaseModal from '@/components/common/BaseModal.vue';
import ModalFooter from '@/components/common/ModalFooter.vue';
import { openInBrowser } from '@/utils/browser';

interface UpdateInfo {
  has_update: boolean;
  current_version: string;
  latest_version: string;
  download_url?: string;
  error?: string;
}

interface Props {
  updateInfo: UpdateInfo;
  downloadingUpdate?: boolean;
  installingUpdate?: boolean;
  downloadProgress?: number;
  downloadProgressKnown?: boolean;
  downloadBytesWritten?: number;
  downloadTotalBytes?: number;
  downloadErrorCode?: string;
}

const props = withDefaults(defineProps<Props>(), {
  downloadingUpdate: false,
  installingUpdate: false,
  downloadProgress: 0,
  downloadProgressKnown: false,
  downloadBytesWritten: 0,
  downloadTotalBytes: 0,
  downloadErrorCode: '',
});

const emit = defineEmits<{
  close: [];
  update: [];
}>();

const { t } = useI18n();
const busy = computed(() => props.downloadingUpdate || props.installingUpdate);

function handleClose() {
  emit('close');
}

function handleUpdate() {
  emit('update');
}

// Computed button text
const updateButtonText = computed(() => {
  if (props.downloadingUpdate) {
    return t('common.action.downloading');
  } else if (props.installingUpdate) {
    return t('setting.update.installingUpdate');
  } else {
    return t('setting.update.updateNow');
  }
});

const normalizedDownloadProgress = computed(() =>
  Math.min(100, Math.max(0, props.downloadProgress))
);

function formatBytes(bytes: number): string {
  if (bytes <= 0) return '0 MB';
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
}

const downloadSizeLabel = computed(() => {
  if (props.downloadProgressKnown && props.downloadTotalBytes > 0) {
    return `${formatBytes(props.downloadBytesWritten)} / ${formatBytes(props.downloadTotalBytes)}`;
  }
  return formatBytes(props.downloadBytesWritten);
});

const downloadErrorMessage = computed(() => {
  switch (props.downloadErrorCode) {
    case 'download_verification_failed':
      return t('setting.update.downloadVerificationFailed');
    case 'download_proxy_error':
      return t('setting.update.downloadProxyError');
    case 'download_timeout':
      return t('setting.update.downloadTimeout');
    case 'download_network_error':
      return t('setting.update.downloadNetworkError');
    case 'download_server_error':
      return t('setting.update.downloadServerError');
    default:
      return t('setting.update.downloadFailedHelp');
  }
});

function openReleasePage() {
  openInBrowser('https://github.com/DevXDojo/MrRSS/releases/latest');
}
</script>

<template>
  <BaseModal
    :title="t('setting.update.updateAvailable')"
    size="md"
    :loading="busy"
    :before-close="() => !busy"
    @close="handleClose"
  >
    <div class="px-4 py-3 sm:px-5 sm:py-4">
      <dl class="grid grid-cols-2 gap-2">
        <div class="min-w-0 py-2">
          <dt class="text-xs text-text-secondary">{{ t('setting.update.currentVersion') }}</dt>
          <dd class="mt-1 wrap-anywhere text-lg font-medium tabular-nums">
            {{ updateInfo.current_version }}
          </dd>
        </div>
        <div class="min-w-0 border-s border-border ps-4 py-2">
          <dt class="text-xs text-text-secondary">{{ t('setting.update.latestVersion') }}</dt>
          <dd
            class="mt-1 wrap-anywhere text-lg font-semibold tabular-nums text-[var(--ui-accent-text)]"
          >
            {{ updateInfo.latest_version }}
          </dd>
        </div>
      </dl>

      <div v-if="props.downloadingUpdate" class="mt-4" data-testid="update-download-progress">
        <div
          class="mb-1 flex items-center justify-between text-xs text-text-secondary tabular-nums"
        >
          <span>{{ t('common.action.downloading') }}</span>
          <span>
            {{
              props.downloadProgressKnown
                ? `${Math.round(normalizedDownloadProgress)}%`
                : downloadSizeLabel
            }}
          </span>
        </div>
        <progress
          class="download-progress block h-2 w-full overflow-hidden rounded-full"
          :value="props.downloadProgressKnown ? normalizedDownloadProgress : undefined"
          max="100"
        ></progress>
        <div
          v-if="props.downloadProgressKnown"
          class="mt-1 text-right text-xs text-text-secondary tabular-nums"
        >
          {{ downloadSizeLabel }}
        </div>
      </div>

      <div
        v-if="props.downloadErrorCode"
        role="alert"
        class="overlay-divider mt-4 border-t pt-3 text-sm text-[var(--overlay-danger)]"
      >
        <p>{{ downloadErrorMessage }}</p>
        <button type="button" class="mt-2 text-accent hover:underline" @click="openReleasePage">
          {{ t('setting.update.downloadManually') }}
        </button>
      </div>
      <p v-if="!updateInfo.download_url" class="text-text-secondary text-xs mt-4">
        {{ t('setting.update.noInstallerAvailable') }}
      </p>
    </div>

    <!-- Footer -->
    <template #footer>
      <ModalFooter
        align="right"
        :secondary-button="{
          label: t('setting.update.notNow'),
          disabled: busy,
          onClick: handleClose,
        }"
      >
        <template #right>
          <button
            v-if="updateInfo.download_url"
            type="button"
            class="overlay-button overlay-primary"
            :disabled="busy"
            @click="handleUpdate"
          >
            <PhCircleNotch v-if="props.downloadingUpdate" :size="20" class="animate-spin" />
            <PhGear v-else-if="props.installingUpdate" :size="20" class="animate-spin" />
            <PhDownloadSimple v-else :size="20" />
            <span>{{ updateButtonText }}</span>
          </button>
          <button
            v-else
            type="button"
            class="overlay-button overlay-primary"
            @click="openReleasePage"
          >
            {{ t('setting.about.viewOnGitHub') }}
          </button>
        </template>
      </ModalFooter>
    </template>
  </BaseModal>
</template>

<style scoped>
@reference "../../../style.css";
.download-progress {
  appearance: none;
  border: 0;
  background: var(--bg-tertiary);
}

.download-progress::-webkit-progress-bar {
  background: var(--bg-tertiary);
}

.download-progress::-webkit-progress-value {
  background: linear-gradient(90deg, var(--accent-color), var(--accent-companion));
}

.download-progress::-moz-progress-bar {
  background: linear-gradient(90deg, var(--accent-color), var(--accent-companion));
}

.download-progress:indeterminate {
  animation: progress-pulse 1.2s ease-in-out infinite;
}

.animate-spin {
  animation: spin 1s linear infinite;
}
@keyframes spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}
@keyframes progress-pulse {
  0%,
  100% {
    opacity: 0.45;
  }
  50% {
    opacity: 1;
  }
}
@media (prefers-reduced-motion: reduce) {
  .download-progress:indeterminate,
  .animate-spin {
    animation: none;
  }
}
</style>
