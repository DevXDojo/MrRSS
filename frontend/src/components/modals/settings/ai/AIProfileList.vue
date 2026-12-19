<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import {
  PhRobot,
  PhPlus,
  PhPencil,
  PhTrash,
  PhTestTube,
  PhArrowClockwise,
  PhCheck,
  PhX,
} from '@phosphor-icons/vue';
import { SettingGroup } from '@/components/settings';
import type { AIProfile, AIProfileTestResult, AIProfileFormData } from '@/types/aiProfile';
import { useAIProfiles } from '@/composables/ai/useAIProfiles';
import { getProviderIconUrl } from '@/composables/ai/useAIProvider';
import AIProfileEditor from './AIProfileEditor.vue';
import { getAIErrorMessage } from '@/utils/aiError';
import { useSettingsEditorNavigation } from '@/composables/ui/useSettingsEditorGuard';

const { t } = useI18n();
const {
  profiles,
  isLoading,
  fetchProfiles,
  getProfile,
  deleteProfile,
  testProfile,
  testAllProfiles,
  profileToFormData,
} = useAIProfiles();

const canLeaveEditor = useSettingsEditorNavigation();
const isEditorOpen = ref(false);
const editProfileId = ref<number | null>(null);
const editProfileData = ref<AIProfileFormData | undefined>(undefined);
let editorTrigger: HTMLElement | null = null;
let openRequest = 0;
onBeforeUnmount(() => {
  openRequest++;
});

// Test state
const testResults = ref<Map<number, AIProfileTestResult>>(new Map());
const testingProfiles = ref<Set<number>>(new Set());
const isTestingAll = ref(false);

// Load profiles on mount
onMounted(() => {
  fetchProfiles();
});

async function openEditor(event: MouseEvent, profile?: AIProfile) {
  const id = profile?.id ?? null;
  const trigger = event.currentTarget as HTMLElement;
  if (isEditorOpen.value && editProfileId.value === id) return;
  if (!(await canLeaveEditor())) return;
  const request = ++openRequest;
  isEditorOpen.value = false;
  const fullProfile = profile ? ((await getProfile(profile.id)) ?? profile) : undefined;
  if (request !== openRequest) return;
  editorTrigger = trigger;
  editProfileId.value = id;
  editProfileData.value = fullProfile ? profileToFormData(fullProfile) : undefined;
  isEditorOpen.value = true;
}

async function closeEditor() {
  isEditorOpen.value = false;
  editProfileId.value = null;
  editProfileData.value = undefined;
  await nextTick();
  editorTrigger?.focus({ preventScroll: true });
  editorTrigger?.scrollIntoView?.({ block: 'nearest' });
}

// Delete profile with confirmation
async function handleDelete(profile: AIProfile) {
  if (isEditorOpen.value && editProfileId.value === profile.id && !(await canLeaveEditor())) return;
  const confirmed = await window.showConfirm({
    title: t('setting.ai.deleteProfileTitle'),
    message: t('setting.ai.deleteProfileConfirm', { name: profile.name }),
    isDanger: true,
  });

  if (confirmed) {
    const success = await deleteProfile(profile.id);
    if (success) {
      if (editProfileId.value === profile.id) await closeEditor();
      window.showToast(t('setting.ai.profileDeleted'), 'success');
      // Clear test result for this profile
      testResults.value.delete(profile.id);
    } else {
      window.showToast(t('setting.ai.deleteProfileFailed'), 'error');
    }
  }
}

// Test single profile
async function handleTestProfile(profile: AIProfile) {
  testingProfiles.value.add(profile.id);

  try {
    const result = await testProfile(profile.id);
    if (result) {
      testResults.value.set(profile.id, result);
    }
  } finally {
    testingProfiles.value.delete(profile.id);
  }
}

// Test all profiles
async function handleTestAllProfiles() {
  isTestingAll.value = true;
  testResults.value.clear();

  try {
    const results = await testAllProfiles();
    for (const result of results) {
      testResults.value.set(result.profile_id, result);
    }
  } finally {
    isTestingAll.value = false;
  }
}

// Get test result status for display
function getTestStatus(profileId: number): 'success' | 'error' | 'unknown' {
  const result = testResults.value.get(profileId);
  if (!result) return 'unknown';
  return result.config_valid && result.connection_success ? 'success' : 'error';
}

function getTestError(profileId: number): string {
  const result = testResults.value.get(profileId);
  return result ? getAIErrorMessage(result) : '';
}
</script>

<template>
  <SettingGroup
    :plain="!profiles.length"
    data-setting-id="setting.ai.aiProfiles"
    :title="t('setting.ai.aiProfiles')"
    :description="t('setting.ai.isDanger')"
  >
    <template #actions>
      <button
        data-setting-id="setting.ai.addProfile"
        type="button"
        class="overlay-button overlay-primary text-xs"
        aria-haspopup="dialog"
        @click="openEditor($event)"
      >
        <PhPlus :size="16" />
        {{ t('setting.ai.addProfile') }}
      </button>

      <button
        type="button"
        class="btn-secondary text-xs"
        data-setting-id="setting.ai.testAllProfiles"
        :disabled="isTestingAll || profiles.length === 0"
        @click="handleTestAllProfiles"
      >
        <PhArrowClockwise :size="16" :class="{ 'animate-spin': isTestingAll }" />
        {{ isTestingAll ? t('setting.ai.testingAll') : t('setting.ai.testAllProfiles') }}
      </button>
    </template>

    <!-- Loading State -->
    <div
      v-if="isLoading && profiles.length === 0"
      class="flex items-center gap-2 px-3 py-2 text-sm text-text-secondary"
      role="status"
    >
      <PhArrowClockwise :size="16" class="animate-spin" aria-hidden="true" />
      {{ t('common.state.loading') }}
    </div>

    <!-- Empty State -->
    <div v-else-if="profiles.length === 0" class="setting-empty">
      <PhRobot :size="20" weight="duotone" aria-hidden="true" />
      <div>
        <p>{{ t('setting.ai.noProfiles') }}</p>
        <p>{{ t('setting.ai.noProfilesHint') }}</p>
      </div>
    </div>

    <!-- Profiles List -->
    <div v-else-if="profiles.length" class="divide-y divide-border">
      <div v-for="profile in profiles" :key="profile.id" class="profile-record">
        <div class="profile-item">
          <div class="profile-row flex flex-wrap items-center gap-2.5">
            <!-- AI Provider Logo -->
            <div class="flex size-5 shrink-0 items-center justify-center">
              <img
                v-if="getProviderIconUrl(profile.model) ?? undefined"
                :src="getProviderIconUrl(profile.model) ?? undefined"
                alt=""
                class="size-4 object-contain"
              />
              <PhRobot v-else :size="16" class="text-text-tertiary" aria-hidden="true" />
            </div>

            <!-- Profile Info -->
            <div class="profile-info flex-1 min-w-0">
              <div class="truncate text-sm font-medium" :title="profile.name">
                {{ profile.name }}
              </div>
              <div
                class="profile-details flex min-w-0 flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-text-secondary"
              >
                <span
                  v-if="profile.model !== profile.name"
                  class="max-w-full truncate"
                  :title="profile.model"
                  >{{ profile.model }}</span
                >
                <span
                  class="profile-endpoint max-w-full min-w-0 truncate font-mono"
                  :title="profile.endpoint"
                  >{{ profile.endpoint }}</span
                >
              </div>
            </div>

            <!-- Test Result Indicator (only show when tested or testing) -->
            <div class="shrink-0">
              <div v-if="testingProfiles.has(profile.id)" class="status-indicator">
                <PhArrowClockwise :size="16" class="animate-spin text-text-secondary" />
              </div>
              <div
                v-else-if="getTestStatus(profile.id) === 'success'"
                class="status-indicator status-success"
                :title="t('setting.ai.connectionSuccess')"
              >
                <PhCheck :size="14" class="text-[var(--overlay-success)]" />
              </div>
              <div
                v-else-if="getTestStatus(profile.id) === 'error'"
                class="status-indicator status-error"
                :title="getTestError(profile.id)"
              >
                <PhX :size="14" class="text-[var(--overlay-danger)]" />
              </div>
            </div>

            <!-- Action buttons -->
            <div class="flex shrink-0 items-center gap-1">
              <button
                type="button"
                class="setting-icon-action"
                :disabled="testingProfiles.has(profile.id)"
                :title="t('setting.ai.testProfile')"
                :aria-label="t('setting.ai.testProfile')"
                @click="handleTestProfile(profile)"
              >
                <PhTestTube :size="16" />
              </button>
              <button
                type="button"
                class="setting-icon-action"
                :title="t('setting.ai.editProfile')"
                :aria-label="t('setting.ai.editProfile')"
                  aria-haspopup="dialog"
                @click="openEditor($event, profile)"
              >
                <PhPencil :size="16" />
              </button>
              <button
                type="button"
                class="setting-icon-action setting-icon-action-danger"
                :title="t('setting.ai.deleteProfile')"
                :aria-label="t('setting.ai.deleteProfile')"
                @click="handleDelete(profile)"
              >
                <PhTrash :size="16" />
              </button>
            </div>
          </div>

          <!-- Test Result Details (shown when there's an error) -->
          <div
            v-if="
              testResults.get(profile.id)?.error_message && getTestStatus(profile.id) === 'error'
            "
            role="status"
            class="setting-error mt-1.5 break-words text-xs"
          >
            {{ getTestError(profile.id) }}
          </div>
        </div>
      </div>
    </div>
  </SettingGroup>
  <AIProfileEditor
    v-if="isEditorOpen"
    :edit-profile-id="editProfileId"
    :initial-data="editProfileData"
    @close="closeEditor"
  />
</template>

<style scoped>
@reference "../../../../style.css";
/* Profile item styling - similar to RuleItem */
.profile-item {
  @apply px-3 py-1 transition-colors;
  min-height: var(--setting-list-row-height);
}

.profile-item:hover {
  background-color: var(--ui-hover);
}

@container settings-pane (min-width: 36rem) {
  .profile-info {
    display: grid;
    grid-template-columns: minmax(90px, 0.78fr) minmax(0, 2.2fr);
    align-items: center;
    gap: 8px;
  }

  .profile-details {
    flex-wrap: nowrap;
  }

  .profile-endpoint {
    flex: 1 1 auto;
  }
}

@container settings-pane (max-width: 26rem) {
  .profile-info {
    flex-basis: 70%;
  }
  .profile-row > div:last-child {
    margin-inline-start: auto;
  }
}

/* Status indicator */
.status-indicator {
  @apply w-6 h-6 flex items-center justify-center;
}

/* Loading spinner */
.animate-spin {
  animation: spin 1s linear infinite;
  display: inline-block;
}

@keyframes spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}
@media (width < 768px) {
  .profile-item { padding-block: 0.75rem; }
  .profile-row > div:last-child { width: 100%; flex-wrap: wrap; }
  .profile-row .setting-icon-action {
    display: flex;
    gap: 0.25rem;
    justify-content: center;
    width: auto;
    flex: 1 1 auto;
    font-size: 0.8125rem;
    background: var(--overlay-inset);
  }
  .profile-row .setting-icon-action::after { content: attr(aria-label); }
}
</style>
