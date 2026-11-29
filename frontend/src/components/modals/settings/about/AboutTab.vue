<script setup lang="ts">
import { useI18n } from 'vue-i18n';
import { ref, onMounted, type Ref } from 'vue';
import {
  PhArrowsClockwise,
  PhArrowCircleUp,
  PhCheckCircle,
  PhCircleNotch,
  PhGear,
  PhGithubLogo,
  PhDownloadSimple,
  PhInfo,
} from '@phosphor-icons/vue';
import { SettingGroup } from '@/components/settings';
import { openInBrowser } from '@/utils/browser';

const { t } = useI18n();

interface UpdateInfo {
  has_update: boolean;
  current_version: string;
  latest_version: string;
  download_url?: string;
  error?: string;
}

interface Props {
  updateInfo?: UpdateInfo | null;
  checkingUpdates?: boolean;
  downloadingUpdate?: boolean;
  installingUpdate?: boolean;
  downloadProgress?: number;
  downloadProgressKnown?: boolean;
  downloadBytesWritten?: number;
  downloadTotalBytes?: number;
  downloadErrorCode?: string;
}

withDefaults(defineProps<Props>(), {
  updateInfo: null,
  checkingUpdates: false,
  downloadingUpdate: false,
  installingUpdate: false,
  downloadProgress: 0,
  downloadProgressKnown: false,
  downloadBytesWritten: 0,
  downloadTotalBytes: 0,
  downloadErrorCode: '',
});

const emit = defineEmits<{
  'check-updates': [];
  'download-install-update': [];
}>();

const appVersion: Ref<string> = ref('');
const isLoadingVersion: Ref<boolean> = ref(true);

onMounted(async () => {
  // Fetch current version from API
  try {
    const versionRes = await fetch('/api/version');
    if (versionRes.ok) {
      const versionData = await versionRes.json();
      appVersion.value = versionData.version;
    } else {
      console.error('Failed to fetch version:', versionRes.status, versionRes.statusText);
      appVersion.value = 'Unknown';
    }
  } catch (e) {
    console.error('Error fetching version:', e);
    appVersion.value = 'Unknown';
  } finally {
    isLoadingVersion.value = false;
  }
});

function handleCheckUpdates() {
  emit('check-updates');
}

function handleDownloadInstall() {
  emit('download-install-update');
}

function openGitHubRepo() {
  openInBrowser('https://github.com/DevXDojo/MrRSS');
}

function openGitHubRelease() {
  openInBrowser('https://github.com/DevXDojo/MrRSS/releases/latest');
}

function formatBytes(bytes: number): string {
  if (bytes <= 0) return '0 MB';
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
}
</script>

<template>
  <SettingGroup :icon="PhInfo" :title="t('setting.tab.about')">
    <template #actions>
      <button
        data-setting-id="setting.update.checkForUpdates"
        :disabled="checkingUpdates"
        class="btn btn-secondary text-xs"
        @click="handleCheckUpdates"
      >
        <PhArrowsClockwise
          :size="15"
          :class="{ 'animate-spin': checkingUpdates }"
        />
        {{ checkingUpdates ? t('common.checking') : t('setting.update.checkForUpdates') }}
      </button>
    </template>

    <div class="flex flex-wrap items-center gap-x-2 gap-y-1 px-3 py-1.5">
      <img src="/assets/logo.svg" alt="" class="size-6 shrink-0" />
      <div class="flex min-w-0 flex-wrap items-baseline gap-x-2">
        <span class="text-sm font-semibold">{{ t('appName') }}</span>
        <span data-setting-id="setting.about.version" class="break-words text-xs text-text-secondary">
          {{ t('setting.about.version') }}
          <span v-if="isLoadingVersion" class="animate-pulse">{{ t('common.state.loading') }}</span>
          <span v-else>{{ appVersion }}</span>
        </span>
      </div>
      <button data-setting-id="setting.about.viewOnGitHub"
        type="button"
        class="btn btn-secondary ml-auto text-xs"
        @click="openGitHubRepo"
      >
        <PhGithubLogo :size="16" aria-hidden="true" />
        {{ t('setting.about.viewOnGitHub') }}
      </button>
    </div>

    <div
      v-if="updateInfo && !updateInfo.error"
      class="border-t border-border bg-bg-secondary px-3 py-1.5"
    >
      <div class="flex items-start gap-2">
        <PhArrowCircleUp
          v-if="updateInfo.has_update"
          :size="17"
          class="mt-0.5 shrink-0 text-green-500"
        />
        <PhCheckCircle v-else :size="17" class="mt-0.5 shrink-0 text-accent" />
        <div class="flex-1 min-w-0">
          <div class="flex flex-wrap items-center justify-between gap-x-3 gap-y-1">
            <div class="flex min-w-0 flex-wrap items-baseline gap-x-2">
              <h4 class="text-sm font-medium">
                {{ updateInfo.has_update ? t('setting.update.updateAvailable') : t('setting.update.upToDate') }}
              </h4>
              <span v-if="updateInfo.has_update" class="break-words text-xs text-text-secondary">
                {{ t('setting.update.latestVersion') }}: {{ updateInfo.latest_version }}
              </span>
            </div>

            <button
              v-if="updateInfo.has_update && updateInfo.download_url"
              type="button"
              :disabled="downloadingUpdate || installingUpdate"
              class="btn btn-primary ml-auto text-xs"
              @click="handleDownloadInstall"
            >
              <PhCircleNotch
                v-if="downloadingUpdate"
                :size="18"
                class="animate-spin sm:w-5 sm:h-5"
              />
              <PhGear v-else-if="installingUpdate" :size="18" class="animate-spin sm:w-5 sm:h-5" />
              <PhDownloadSimple v-else :size="18" class="sm:w-5 sm:h-5" />
              <span v-if="downloadingUpdate">{{ t('common.action.downloading') }}</span>
              <span v-else-if="installingUpdate">{{ t('setting.update.installingUpdate') }}</span>
              <span v-else>{{ t('modal.update.downloadUpdate') }}</span>
            </button>
            <button
              v-else-if="updateInfo.has_update"
              type="button"
              class="btn btn-secondary ml-auto text-xs"
              @click="openGitHubRelease"
            >
              {{ t('setting.update.downloadManually') }}
            </button>
          </div>

          <template v-if="updateInfo.has_update && updateInfo.download_url">
            <div v-if="downloadingUpdate" class="mt-2 text-xs text-text-secondary">
              <span v-if="downloadProgressKnown">
                {{ Math.round(downloadProgress) }}% · {{ formatBytes(downloadBytesWritten) }} /
                {{ formatBytes(downloadTotalBytes) }}
              </span>
              <span v-else>{{ formatBytes(downloadBytesWritten) }}</span>
            </div>
            <div
              v-if="downloadErrorCode"
              class="mt-2 rounded-md border border-red-500/30 bg-red-500/10 p-2 text-xs text-text-secondary"
            >
              <p>{{ t('setting.update.downloadFailedHelp') }}</p>
              <button
                type="button"
                class="mt-1 text-accent hover:underline"
                @click="openGitHubRelease"
              >
                {{ t('setting.update.downloadManually') }}
              </button>
            </div>
          </template>
        </div>
      </div>
    </div>

    <!-- Copyright information at the bottom -->
    <div class="border-t border-border px-3 py-1.5">
      <p class="text-text-secondary text-xs">© 2026 MrRSS. All rights reserved.</p>
      <p class="text-text-secondary text-xs">Open source and available under GPL-3.0 License.</p>
    </div>
  </SettingGroup>
</template>

<style scoped>
@reference "../../../../style.css";
.btn {
  @apply flex cursor-pointer items-center gap-1.5 px-2.5 py-1 font-medium transition-colors;
  min-height: var(--ui-control-height);
  border-radius: var(--ui-radius-control);
}
.btn:disabled {
  @apply opacity-50 cursor-not-allowed;
}
.btn-primary {
  @apply bg-accent text-white border-none hover:bg-accent-hover;
}
.btn-secondary {
  @apply bg-bg-tertiary border border-border text-text-primary hover:bg-bg-secondary;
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
</style>
