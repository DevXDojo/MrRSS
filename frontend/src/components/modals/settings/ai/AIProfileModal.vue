<script setup lang="ts">
import { ref, computed, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import {
  PhRobot,
  PhKey,
  PhLink,
  PhBrain,
  PhSliders,
  PhArrowClockwise,
  PhBookOpen,
} from '@phosphor-icons/vue';
import { SettingItem, KeyValueList, StatusBoxGroup } from '@/components/settings';
import BaseModal from '@/components/common/BaseModal.vue';
import ModalFooter from '@/components/common/ModalFooter.vue';
import type { AIProfileFormData, AIProfileTestResult } from '@/types/aiProfile';
import type { Status } from '@/components/settings/base/StatusBox.vue';
import { defaultAIProfileFormData } from '@/types/aiProfile';
import { useAIProfiles } from '@/composables/ai/useAIProfiles';
import { getAIErrorMessage } from '@/utils/aiError';
import { LARGE_MODAL_Z_INDEX } from '@/composables/ui/useModalClose';
import { openInBrowser } from '@/utils/browser';

const { t, locale } = useI18n();
const { testConfig, createProfile, updateProfile } = useAIProfiles();

interface Props {
  isOpen: boolean;
  editProfileId?: number | null;
  initialData?: AIProfileFormData;
}

const props = withDefaults(defineProps<Props>(), {
  editProfileId: null,
  initialData: undefined,
});

const emit = defineEmits<{
  close: [];
  saved: [profileId: number];
}>();

// Form data
const formData = ref<AIProfileFormData>({ ...defaultAIProfileFormData });
const isSaving = ref(false);
const saveError = ref<string | null>(null);

// Test state
const isTesting = ref(false);
const testResult = ref<AIProfileTestResult | null>(null);
const testError = ref<string | null>(null);

// Computed
const isEditMode = computed(
  () => props.editProfileId !== null && props.editProfileId !== undefined
);
const modalTitle = computed(() =>
  isEditMode.value ? t('setting.ai.editProfile') : t('setting.ai.addProfile')
);

// Initialize form data when modal opens or editProfileId changes
watch(
  () => [props.isOpen, props.editProfileId, props.initialData],
  async () => {
    if (props.isOpen) {
      if (props.initialData) {
        formData.value = { ...props.initialData };
      } else {
        formData.value = { ...defaultAIProfileFormData };
      }
      // Reset test state
      testResult.value = null;
      testError.value = null;
      saveError.value = null;
    }
  },
  { immediate: true }
);

watch(
  formData,
  () => {
    testResult.value = null;
    testError.value = null;
  },
  { deep: true }
);

// Test the current configuration
async function testConfiguration() {
  if (!formData.value.endpoint || !formData.value.model) {
    testError.value = t('setting.ai.configIncomplete');
    return;
  }

  isTesting.value = true;
  testError.value = null;
  testResult.value = null;
  const snapshot = JSON.stringify(formData.value);
  const profileId = props.editProfileId;

  try {
    const { api_key, endpoint, model, custom_headers } = formData.value;
    const reuseKey = props.editProfileId && (!api_key || api_key === props.initialData?.api_key);
    const result = await testConfig({
      profile_id: reuseKey ? (props.editProfileId ?? undefined) : undefined,
      api_key: reuseKey ? undefined : api_key,
      endpoint: endpoint.trim(),
      model: model.trim(),
      custom_headers,
    });

    if (
      !props.isOpen ||
      profileId !== props.editProfileId ||
      snapshot !== JSON.stringify(formData.value)
    )
      return;
    if (result) {
      testResult.value = result;
      if (!result.config_valid || !result.connection_success) {
        testError.value = getAIErrorMessage(result);
      }
    } else {
      testError.value = t('setting.ai.aiTestFailed');
    }
  } catch (e) {
    console.error('Test failed:', e);
    testError.value = t('setting.ai.aiTestFailed');
  } finally {
    isTesting.value = false;
  }
}

// Save the profile
async function saveProfile() {
  // Validate required fields
  if (!formData.value.name.trim()) {
    saveError.value = t('setting.ai.nameRequired');
    return;
  }
  if (!formData.value.endpoint.trim()) {
    saveError.value = t('setting.ai.endpointRequired');
    return;
  }
  if (!formData.value.model.trim()) {
    saveError.value = t('setting.ai.modelRequired');
    return;
  }

  isSaving.value = true;
  saveError.value = null;

  try {
    let savedProfile;
    if (isEditMode.value && props.editProfileId) {
      savedProfile = await updateProfile(props.editProfileId, formData.value);
    } else {
      savedProfile = await createProfile(formData.value);
    }

    if (savedProfile) {
      window.showToast(
        isEditMode.value ? t('setting.ai.profileUpdated') : t('setting.ai.profileCreated'),
        'success'
      );
      emit('saved', savedProfile.id);
      emit('close');
    }
  } catch (e) {
    console.error('Save failed:', e);
    saveError.value = getAIErrorMessage(e);
  } finally {
    isSaving.value = false;
  }
}

// Open documentation
function openDocumentation() {
  const docUrl = locale.value.startsWith('zh')
    ? 'https://github.com/DevXDojo/MrRSS/blob/main/docs/AI_CONFIGURATION.zh.md'
    : 'https://github.com/DevXDojo/MrRSS/blob/main/docs/AI_CONFIGURATION.md';
  openInBrowser(docUrl);
}

// Status display for test results
const testStatuses = computed((): Status[] => {
  return [
    {
      label: t('setting.ai.configValid'),
      value: testResult.value
        ? testResult.value.config_valid
          ? t('common.action.yes')
          : t('common.action.no')
        : '-',
      type: testResult.value
        ? testResult.value.config_valid
          ? ('success' as const)
          : ('error' as const)
        : ('neutral' as const),
    },
    {
      label: t('setting.ai.connectionSuccess'),
      value: testResult.value
        ? testResult.value.connection_success
          ? t('common.action.yes')
          : t('common.action.no')
        : '-',
      type: testResult.value
        ? testResult.value.connection_success
          ? ('success' as const)
          : ('error' as const)
        : ('neutral' as const),
    },
    {
      label: t('setting.ai.responseTime'),
      value:
        testResult.value && testResult.value.response_time_ms > 0
          ? testResult.value.response_time_ms
          : '-',
      unit: testResult.value && testResult.value.response_time_ms > 0 ? t('common.time.ms') : '',
      type:
        testResult.value && testResult.value.response_time_ms > 0
          ? ('neutral' as const)
          : ('neutral' as const),
    },
  ];
});

// Handle close
function handleClose() {
  emit('close');
}
</script>

<template>
  <Teleport to="body">
    <BaseModal v-if="isOpen" :title="modalTitle" size="2xl" :z-index="LARGE_MODAL_Z_INDEX + 10" @close="handleClose">
      <!-- Form Content -->
      <div class="profile-form px-2 py-2 text-text-primary sm:px-3">
        <!-- Profile Name -->
        <SettingItem
          :icon="PhRobot"
          :title="t('setting.ai.profileName')"
          required
        >
          <input
            v-model="formData.name"
            type="text"
            :placeholder="t('setting.ai.profileNamePlaceholder')"
            class="input-field w-full sm:w-48 text-xs sm:text-sm"
          />
        </SettingItem>

        <!-- API Key -->
        <SettingItem
          :icon="PhKey"
          :title="t('setting.ai.aiApiKey')"
        >
          <input
            v-model="formData.api_key"
            type="password"
            :placeholder="t('setting.ai.aiApiKeyPlaceholder')"
            class="input-field w-full sm:w-48 text-xs sm:text-sm"
          />
        </SettingItem>

        <!-- Endpoint -->
        <SettingItem
          :icon="PhLink"
          :title="t('setting.ai.aiEndpoint')"
          :description="t('setting.ai.aiEndpointDesc')"
          required
        >
          <input
            v-model="formData.endpoint"
            type="text"
            :placeholder="t('setting.ai.aiEndpointPlaceholder')"
            class="input-field w-full sm:w-48 text-xs sm:text-sm"
          />
        </SettingItem>

        <!-- Model -->
        <SettingItem
          :icon="PhBrain"
          :title="t('setting.ai.aiModel')"
          required
        >
          <input
            v-model="formData.model"
            type="text"
            :placeholder="t('setting.ai.aiModelPlaceholder')"
            class="input-field w-full sm:w-48 text-xs sm:text-sm"
          />
        </SettingItem>

        <!-- Custom Headers -->
        <SettingItem :icon="PhSliders" :title="t('setting.ai.aiCustomHeaders')" layout="column">
          <KeyValueList
            v-model="formData.custom_headers"
            :key-placeholder="t('setting.ai.aiCustomHeadersName')"
            :value-placeholder="t('setting.ai.aiCustomHeadersValue')"
            :add-button-text="t('setting.ai.aiCustomHeadersAdd')"
            :remove-button-title="t('setting.ai.aiCustomHeadersRemove')"
            ascii-only
            compact
          />
        </SettingItem>

        <!-- Test Configuration Section -->
        <div class="border-t border-border">
          <!-- Test Status Display -->
          <StatusBoxGroup
            :statuses="testStatuses"
            :action-button="{
              label: isTesting ? t('setting.ai.testing') : t('setting.ai.testAIConfig'),
              icon: PhArrowClockwise,
              loading: isTesting,
              disabled: !formData.endpoint || !formData.model,
              onClick: testConfiguration,
            }"
          />

          <!-- Test Error -->
          <div
            v-if="testError"
            role="alert"
            class="mx-3 mb-1 rounded bg-red-500/10 px-2 py-1 text-xs text-red-500"
          >
            {{ testError }}
          </div>

          <!-- Test Success (when all checks pass) -->
          <div
            v-if="testResult?.config_valid && testResult?.connection_success && !testError"
            role="status"
            class="mx-3 mb-1 rounded bg-green-500/10 px-2 py-1 text-xs text-green-600 dark:text-green-400"
          >
            {{ t('setting.ai.aiConfigAllGood') }}
          </div>
        </div>

        <!-- Documentation Link -->
        <div class="px-3 py-1">
          <button
            type="button"
            class="text-xs sm:text-sm text-accent hover:underline flex items-center gap-1"
            @click="openDocumentation"
          >
            <PhBookOpen :size="14" />
            {{ t('setting.ai.aiConfigurationGuide') }}
          </button>
        </div>
      </div>

      <!-- Footer -->
      <template #footer>
        <div class="flex items-center justify-between">
          <!-- Error Message -->
          <div v-if="saveError" class="text-xs sm:text-sm text-red-500 flex-1 mr-4">
            {{ saveError }}
          </div>
          <div v-else class="flex-1" />

          <!-- Actions -->
          <ModalFooter
            align="right"
            :secondary-button="{
              label: t('common.action.cancel'),
              onClick: handleClose,
            }"
            :primary-button="{
              label: isSaving ? t('common.action.saving') : t('common.action.save'),
              disabled: isSaving,
              loading: isSaving,
              onClick: saveProfile,
            }"
          />
        </div>
      </template>
    </BaseModal>
  </Teleport>
</template>

<style scoped>
@reference "../../../../style.css";
.profile-form {
  --ui-control-height: 1.9375rem;
  --setting-row-height: 2.25rem;
  --setting-row-padding: 0.125rem;
}

.input-field {
  @apply rounded-md border border-border bg-bg-secondary px-2 py-1 text-text-primary transition-colors focus:border-accent focus:outline-none;
  min-height: var(--ui-control-height);
}
</style>
