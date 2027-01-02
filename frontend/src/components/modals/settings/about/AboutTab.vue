<script setup lang="ts">
import { mobileControls } from '@/composables/ui/useReaderLayout';
import { useI18n } from 'vue-i18n';
import { ref, onMounted, onBeforeUnmount } from 'vue';
import {
  PhArrowUpRight,
  PhArrowsClockwise,
  PhArrowCircleUp,
  PhCheckCircle,
  PhCircleNotch,
  PhGear,
  PhGithubLogo,
  PhDownloadSimple,
} from '@phosphor-icons/vue';
import { openInBrowser } from '@/utils/browser';

const { t } = useI18n();
const issuesUrl = 'https://github.com/DevXDojo/MrRSS/issues';
const sponsorUrl = 'https://ko-fi.com/ch3nyang';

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

const appVersion = ref('');
const isLoadingVersion = ref(true);
const versionRequest = new AbortController();

onMounted(async () => {
  try {
    const response = await fetch('/api/version', { signal: versionRequest.signal });
    if (!response.ok) throw new Error(`Failed to fetch version: ${response.status}`);
    const versionData: { version: string } = await response.json();
    appVersion.value = versionData.version;
  } catch (e) {
    if (!versionRequest.signal.aborted) console.error('Error fetching version:', e);
  } finally {
    if (!versionRequest.signal.aborted) isLoadingVersion.value = false;
  }
});

onBeforeUnmount(() => versionRequest.abort());

function openGitHubRelease() {
  openInBrowser('https://github.com/DevXDojo/MrRSS/releases/latest');
}

function formatBytes(bytes: number): string {
  if (bytes <= 0) return '0 MB';
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
}
</script>

<template>
  <section class="about-page" :aria-label="t('setting.tab.about')">
    <div class="about-hero">
      <header class="about-identity">
        <h2>{{ t('appName') }}</h2>
        <p class="about-description">{{ t('setting.about.description') }}</p>
        <p class="about-version" data-setting-id="setting.about.version">
          {{ t('setting.about.version') }}
          <span>{{
            isLoadingVersion
              ? t('common.state.loading')
              : appVersion || t('setting.about.versionUnknown')
          }}</span>
        </p>
        <div class="about-actions">
          <button
            type="button"
            v-if="!mobileControls"
            class="about-action overlay-button overlay-primary"
            data-setting-id="setting.update.checkForUpdates"
            :disabled="checkingUpdates || downloadingUpdate || installingUpdate"
            @click="emit('check-updates')"
          >
            <PhArrowsClockwise
              :size="16"
              :class="{ 'motion-safe:animate-spin': checkingUpdates }"
              aria-hidden="true"
            />
            {{ checkingUpdates ? t('common.checking') : t('setting.update.checkForUpdates') }}
          </button>
          <a
            :href="issuesUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="about-action"
            data-setting-id="setting.about.reportIssue"
            @click.left.exact.prevent="openInBrowser(issuesUrl)"
          >
            <PhGithubLogo :size="16" aria-hidden="true" />
            {{ t('setting.about.reportIssue') }}
            <PhArrowUpRight :size="12" aria-hidden="true" />
          </a>
          <a
            :href="sponsorUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="about-action"
            data-setting-id="setting.about.sponsorProject"
            @click.left.exact.prevent="openInBrowser(sponsorUrl)"
          >
            <img
              class="about-sponsor-icon"
              src="/assets/ko-fi-cup.png"
              alt=""
              width="18"
              height="15"
            />
            {{ t('setting.about.sponsorProject') }}
            <PhArrowUpRight :size="12" aria-hidden="true" />
          </a>
        </div>

        <div aria-live="polite">
          <p v-if="!mobileControls && updateInfo && !checkingUpdates" class="about-update-status">
            <template v-if="updateInfo.error">
              {{ t('common.errors.errorCheckingUpdates') }}
            </template>
            <template v-else-if="updateInfo.has_update">
              <PhArrowCircleUp :size="16" aria-hidden="true" />
              {{ t('setting.update.updateAvailable') }} · {{ updateInfo.latest_version }}
            </template>
            <template v-else>
              <PhCheckCircle :size="16" aria-hidden="true" />
              {{ t('setting.update.upToDate') }}
            </template>
          </p>
        </div>
        <template v-if="!mobileControls && updateInfo?.has_update && !updateInfo.error && !checkingUpdates">
          <button
            v-if="updateInfo.download_url"
            type="button"
            class="about-action overlay-button overlay-primary"
            :disabled="downloadingUpdate || installingUpdate"
            @click="emit('download-install-update')"
          >
            <PhCircleNotch
              v-if="downloadingUpdate"
              :size="16"
              class="motion-safe:animate-spin"
              aria-hidden="true"
            />
            <PhGear
              v-else-if="installingUpdate"
              :size="16"
              class="motion-safe:animate-spin"
              aria-hidden="true"
            />
            <PhDownloadSimple v-else :size="16" aria-hidden="true" />
            <span v-if="downloadingUpdate">{{ t('common.action.downloading') }}</span>
            <span v-else-if="installingUpdate">{{ t('setting.update.installingUpdate') }}</span>
            <span v-else>{{ t('modal.update.downloadUpdate') }}</span>
          </button>
          <div v-if="downloadingUpdate" class="about-download-progress">
            <span v-if="downloadProgressKnown">
              {{ Math.round(downloadProgress) }}% · {{ formatBytes(downloadBytesWritten) }} /
              {{ formatBytes(downloadTotalBytes) }}
            </span>
            <span v-else>{{ formatBytes(downloadBytesWritten) }}</span>
          </div>
          <p v-if="downloadErrorCode" class="about-download-progress" role="alert">
            {{ t('setting.update.downloadFailedHelp') }}
          </p>
          <button
            v-if="!updateInfo.download_url || downloadErrorCode"
            type="button"
            class="about-action"
            @click="openGitHubRelease"
          >
            {{ t('setting.update.downloadManually') }}
            <PhArrowUpRight :size="12" aria-hidden="true" />
          </button>
        </template>
      </header>
      <div class="about-orbit" aria-hidden="true">
        <img class="about-portrait" src="/assets/logo-circle.png" alt="" width="175" height="175" />
      </div>
    </div>

    <footer class="about-footer">
      <p>{{ t('setting.about.copyright', { year: new Date().getFullYear() }) }}</p>
      <p>{{ t('setting.about.license') }}</p>
    </footer>
  </section>
</template>

<style scoped>
.about-page {
  max-width: 49rem;
}

.about-hero {
  display: grid;
  grid-template-columns: minmax(0, 1.55fr) minmax(6rem, 0.85fr);
  align-items: start;
  gap: clamp(0.75rem, 5cqi, 2.5rem);
  padding-block: clamp(1.25rem, 6cqi, 3.25rem) 2.25rem;
}

.about-identity h2 {
  color: var(--text-primary);
  font-size: clamp(2.375rem, 8cqi, 4.5rem);
  font-weight: 700;
  line-height: 1.03;
  letter-spacing: -0.055em;
}

.about-identity h2::after {
  content: '';
  display: inline-block;
  height: 0.15em;
  width: 0.15em;
  border-radius: 50%;
  background: var(--accent-color);
  margin-inline-start: 0.04em;
}

.about-description {
  margin-block-start: 0.75rem;
  color: var(--text-primary);
  font-size: 0.9375rem;
  line-height: 1.5;
}

.about-version {
  margin-block-start: 0.5rem;
  color: var(--text-secondary);
  font-size: 0.8125rem;
  font-variant-numeric: tabular-nums;
}

.about-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.375rem 1rem;
  margin-block-start: 0.75rem;
}

.about-action {
  display: inline-flex;
  align-items: center;
  gap: 0.375rem;
  min-height: var(--ui-control-height);
  color: var(--text-primary);
  font-size: 0.8125rem;
  font-weight: 550;
  text-align: start;
}

.about-action svg,
.about-sponsor-icon,
.about-update-status svg {
  flex: none;
}

.about-sponsor-icon {
  object-fit: contain;
}

.about-action:not(.overlay-primary) {
  color: var(--ui-accent-text);
}

.about-action.overlay-primary {
  color: white;
}

.about-action:not(.overlay-primary, :disabled):hover {
  text-decoration: underline;
  text-underline-offset: 0.2em;
}

.about-action:disabled {
  opacity: 0.65;
}

.about-update-status,
.about-download-progress {
  color: var(--text-secondary);
  font-size: 0.8125rem;
}

.about-update-status {
  display: flex;
  align-items: center;
  gap: 0.375rem;
  margin-block-start: 0.75rem;
}

.about-download-progress {
  margin-block-end: 0.375rem;
}

.about-orbit {
  position: relative;
  justify-self: center;
  width: min(70%, 10.9375rem);
  aspect-ratio: 1;
}

.about-orbit::before,
.about-orbit::after {
  content: '';
  position: absolute;
  pointer-events: none;
  border-radius: 50%;
  inset: -10%;
  border: 1px solid var(--ui-hairline);
  background:
    radial-gradient(circle at 18% 18%, var(--accent-color) 2%, transparent 2.4%),
    radial-gradient(circle at 82% 82%, var(--accent-companion) 2%, transparent 2.4%);
}

.about-orbit::after {
  inset: -20%;
  border-style: dashed;
  background:
    radial-gradient(circle at 7% 34%, var(--accent-companion) 2%, transparent 2.4%),
    radial-gradient(circle at 93% 65%, var(--accent-color) 2%, transparent 2.4%);
  opacity: 0.48;
}

.about-portrait {
  width: 100%;
  height: auto;
  justify-self: center;
  border-radius: 50%;
  box-shadow: 0 0.9375rem 2.1875rem color-mix(in srgb, var(--accent-color) 23%, transparent);
}

.about-footer {
  display: flex;
  flex-wrap: wrap;
  gap: 0.375rem 1.25rem;
  padding-block: 0.875rem;
  border-top: 1px solid var(--border-color);
  color: var(--text-secondary);
  font-size: 0.75rem;
}

@container settings-pane (max-width: 22rem) {
  .about-hero {
    grid-template-columns: minmax(0, 1fr) minmax(4.375rem, 0.55fr);
    padding-block-end: 1.25rem;
  }
}
</style>
