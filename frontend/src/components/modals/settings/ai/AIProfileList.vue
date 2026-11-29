<script setup lang="ts">
import { ref, onMounted } from 'vue';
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
import AIProfileModal from './AIProfileModal.vue';
import { getAIErrorMessage } from '@/utils/aiError';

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

// Modal state
const isModalOpen = ref(false);
const editProfileId = ref<number | null>(null);
const editProfileData = ref<AIProfileFormData | undefined>(undefined);

// Test state
const testResults = ref<Map<number, AIProfileTestResult>>(new Map());
const testingProfiles = ref<Set<number>>(new Set());
const isTestingAll = ref(false);

// Load profiles on mount
onMounted(() => {
  fetchProfiles();
});

// Open modal for adding new profile
function openAddModal() {
  editProfileId.value = null;
  editProfileData.value = undefined;
  isModalOpen.value = true;
}

// Open modal for editing existing profile
async function openEditModal(profile: AIProfile) {
  editProfileId.value = profile.id;
  // Fetch full profile data (with masked API key)
  const fullProfile = await getProfile(profile.id);
  if (fullProfile) {
    editProfileData.value = profileToFormData(fullProfile);
  } else {
    editProfileData.value = profileToFormData(profile);
  }
  isModalOpen.value = true;
}

// Close modal
function closeModal() {
  isModalOpen.value = false;
  editProfileId.value = null;
  editProfileData.value = undefined;
}

// Handle modal save
function handleModalSaved() {
  fetchProfiles();
}

// Delete profile with confirmation
async function handleDelete(profile: AIProfile) {
  const confirmed = await window.showConfirm({
    title: t('setting.ai.deleteProfileTitle'),
    message: t('setting.ai.deleteProfileConfirm', { name: profile.name }),
    isDanger: true,
  });

  if (confirmed) {
    const success = await deleteProfile(profile.id);
    if (success) {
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
  <SettingGroup data-setting-id="setting.ai.aiProfiles" :icon="PhRobot" :title="t('setting.ai.aiProfiles')" :description="t('setting.ai.isDanger')">
    <template #actions>
      <button data-setting-id="setting.ai.addProfile" type="button" class="btn-secondary text-xs" @click="openAddModal">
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
    <div v-if="isLoading && profiles.length === 0" class="flex items-center gap-2 px-3 py-2 text-sm text-text-secondary" role="status">
      <PhArrowClockwise :size="16" class="animate-spin" aria-hidden="true" />
      {{ t('common.state.loading') }}
    </div>

    <!-- Empty State -->
    <div v-else-if="profiles.length === 0" class="px-3 py-2">
      <div class="text-sm text-text-secondary">{{ t('setting.ai.noProfiles') }}</div>
      <div class="text-xs text-text-tertiary">{{ t('setting.ai.noProfilesHint') }}</div>
    </div>

    <!-- Profiles List -->
    <div v-else class="divide-y divide-border">
      <div v-for="profile in profiles" :key="profile.id" class="profile-item">
        <div class="flex items-center gap-2.5">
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
            <div class="profile-details flex min-w-0 flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-text-secondary">
              <span v-if="profile.model !== profile.name" class="max-w-full truncate" :title="profile.model">{{ profile.model }}</span>
              <span class="profile-endpoint max-w-full min-w-0 truncate font-mono" :title="profile.endpoint">{{ profile.endpoint }}</span>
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
              <PhCheck :size="14" class="text-green-500" />
            </div>
            <div
              v-else-if="getTestStatus(profile.id) === 'error'"
              class="status-indicator status-error"
              :title="getTestError(profile.id)"
            >
              <PhX :size="14" class="text-red-500" />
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
              @click="openEditModal(profile)"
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
          v-if="testResults.get(profile.id)?.error_message && getTestStatus(profile.id) === 'error'"
          role="status"
          class="mt-1.5 rounded bg-red-500/5 px-2 py-1 text-xs break-words text-red-500"
        >
          {{ getTestError(profile.id) }}
        </div>
      </div>
    </div>
  </SettingGroup>

  <!-- Profile Modal -->
  <AIProfileModal
    :is-open="isModalOpen"
    :edit-profile-id="editProfileId"
    :initial-data="editProfileData"
    @close="closeModal"
    @saved="handleModalSaved"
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
  @apply bg-bg-secondary;
}

@media (min-width: 760px) and (pointer: fine) {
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

/* Status indicator */
.status-indicator {
  @apply w-6 h-6 flex items-center justify-center rounded-full bg-bg-tertiary;
}

.status-indicator.status-success {
  @apply bg-green-500/10;
}

.status-indicator.status-error {
  @apply bg-red-500/10;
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
</style>
