<script setup lang="ts">
import { ref, computed, watch, onBeforeUnmount } from 'vue';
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
import { ButtonControl, SettingItem, KeyValueList, StatusBoxGroup } from '@/components/settings';
import SettingsEditorDialog from '@/components/settings/base/SettingsEditorDialog.vue';
import type { AIProfileFormData, AIProfileTestResult } from '@/types/aiProfile';
import type { Status } from '@/components/settings/base/StatusBox.vue';
import { defaultAIProfileFormData } from '@/types/aiProfile';
import { useAIProfiles } from '@/composables/ai/useAIProfiles';
import { getAIErrorMessage } from '@/utils/aiError';
import { useSettingsEditorGuard } from '@/composables/ui/useSettingsEditorGuard';
import { openInBrowser } from '@/utils/browser';

const { t, locale } = useI18n();
const { testConfig, createProfile, updateProfile } = useAIProfiles();

interface Props {
  editProfileId?: number | null;
  initialData?: AIProfileFormData;
}

const props = withDefaults(defineProps<Props>(), {
  editProfileId: null,
  initialData: undefined,
});

const emit = defineEmits<{
  close: [];
}>();

// Form data
const initialData = { ...(props.initialData ?? defaultAIProfileFormData) };
const formData = ref<AIProfileFormData>({ ...initialData });
const isSaving = ref(false);
const saveError = ref<string | null>(null);
const isDirty = computed(() => JSON.stringify(formData.value) !== JSON.stringify(initialData));
const { canLeave, dismiss } = useSettingsEditorGuard(
  () => isDirty.value,
  () => isSaving.value,
  () => emit('close')
);
let mounted = true;
onBeforeUnmount(() => {
  mounted = false;
});

// Test state
const isTesting = ref(false);
const testResult = ref<AIProfileTestResult | null>(null);
const testError = ref<string | null>(null);

// Computed
const isEditMode = computed(
  () => props.editProfileId !== null && props.editProfileId !== undefined
);
const editorTitle = computed(() =>
  isEditMode.value ? t('setting.ai.editProfile') : t('setting.ai.addProfile')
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
  if (isTesting.value) return;
  if (!formData.value.endpoint.trim() || !formData.value.model.trim()) {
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
      !mounted ||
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
  if (isSaving.value) return;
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
</script>

<template>
  <SettingsEditorDialog :title="editorTitle" :busy="isSaving" :before-close="canLeave" @close="emit('close')">
    <fieldset :disabled="isSaving" class="profile-form min-w-0">
      <!-- Profile Name -->
      <SettingItem :icon="PhRobot" :title="t('setting.ai.profileName')" required>
        <input
          v-model="formData.name"
          type="text"
          :aria-label="t('setting.ai.profileName')"
          :placeholder="t('setting.ai.profileNamePlaceholder')"
          class="input-field w-full sm:w-48 text-xs sm:text-sm"
        />
      </SettingItem>

      <!-- API Key -->
      <SettingItem :icon="PhKey" :title="t('setting.ai.aiApiKey')">
        <input
          v-model="formData.api_key"
          type="password"
          :aria-label="t('setting.ai.aiApiKey')"
          :placeholder="t('setting.ai.aiApiKeyPlaceholder')"
          class="input-field w-full sm:w-48 text-xs sm:text-sm"
        />
      </SettingItem>

      <!-- Endpoint -->
      <SettingItem
        :icon="PhLink"
        :title="t('setting.ai.aiEndpoint')"
        :description="t('setting.ai.aiEndpointDesc')"
        layout="column"
        required
      >
        <input
          v-model="formData.endpoint"
          type="text"
          :aria-label="t('setting.ai.aiEndpoint')"
          :placeholder="t('setting.ai.aiEndpointPlaceholder')"
          class="input-field w-full text-sm"
        />
      </SettingItem>

      <!-- Model -->
      <SettingItem :icon="PhBrain" :title="t('setting.ai.aiModel')" required>
        <input
          v-model="formData.model"
          type="text"
          :aria-label="t('setting.ai.aiModel')"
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
          :debounce-ms="0"
          ascii-only
        />
      </SettingItem>

      <!-- Test Configuration Section -->
      <div class="rounded-lg border border-border bg-bg-primary py-2">
        <!-- Test Status Display -->
        <StatusBoxGroup
          :statuses="testStatuses"
          :action-button="{
            label: isTesting ? t('setting.ai.testing') : t('setting.ai.testAIConfig'),
            icon: PhArrowClockwise,
            loading: isTesting,
            disabled: !formData.endpoint.trim() || !formData.model.trim(),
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
    </fieldset>

    <template #footer>
      <p
        v-if="saveError"
        role="alert"
        class="mr-auto min-w-0 wrap-anywhere text-xs text-red-600 dark:text-red-400"
      >
        {{ saveError }}
      </p>
      <ButtonControl
        type="secondary"
        :label="t('common.action.cancel')"
        :disabled="isSaving"
        @click="dismiss"
      />
      <ButtonControl
        type="primary"
        :label="isSaving ? t('common.action.saving') : t('common.action.save')"
        :loading="isSaving"
        @click="saveProfile"
      />
    </template>
  </SettingsEditorDialog>
</template>

<style scoped>
@reference "../../../../style.css";
.profile-form {
  --settings-row-inline: 0;
}

.input-field {
  @apply rounded-md border border-border bg-bg-secondary px-2 py-1 text-text-primary transition-colors focus:border-accent focus:outline-none;
  min-height: var(--ui-control-height);
}

@container settings-pane (max-width: 25rem) {
  .profile-form :deep(.setting-item-action) { width: 100%; }
  .profile-form .input-field { width: 100%; }
}
</style>
