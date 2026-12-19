<script setup lang="ts">
import { ref, computed, watch, onBeforeUnmount, useId, nextTick } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhCheckCircle, PhArrowClockwise, PhBookOpen } from '@phosphor-icons/vue';
import { KeyValueList } from '@/components/settings';
import OverlayTabs from '@/components/common/OverlayTabs.vue';
import SettingsEditorDialog from '@/components/settings/base/SettingsEditorDialog.vue';
import type { AIProfileFormData, AIProfileTestResult } from '@/types/aiProfile';
import { defaultAIProfileFormData } from '@/types/aiProfile';
import { useAIProfiles } from '@/composables/ai/useAIProfiles';
import { getAIErrorMessage } from '@/utils/aiError';
import { useSettingsEditorGuard } from '@/composables/ui/useSettingsEditorGuard';
import { openInBrowser } from '@/utils/browser';

const { t, locale } = useI18n();
const { testConfig, createProfile, updateProfile } = useAIProfiles();
const paneId = useId();
const activePane = ref<'connection' | 'headers'>('connection');
const panes = computed(() => [
  { id: 'connection' as const, label: t('setting.ai.connectionSettings') },
  { id: 'headers' as const, label: t('setting.ai.aiCustomHeaders') },
]);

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
type RequiredField = 'name' | 'model' | 'endpoint';
const requiredField = ref<RequiredField | null>(null);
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
const feedback = ref<HTMLElement | null>(null);
watch([testError, testResult], () => {
  if ((testError.value || testResult.value) && window.innerWidth < 768) {
    feedback.value?.scrollIntoView?.({ block: 'nearest' });
  }
}, { flush: 'post' });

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
    if (requiredField.value && formData.value[requiredField.value].trim()) {
      requiredField.value = null;
    }
  },
  { deep: true }
);

function checkRequired(fields: RequiredField[]) {
  const missing = fields.find((field) => !formData.value[field].trim());
  requiredField.value = missing ?? null;
  if (!missing) return true;
  activePane.value = 'connection';
  void nextTick(() => document.getElementById(`${paneId}-${missing}`)?.focus());
  return false;
}

// Test the current configuration
async function testConfiguration() {
  if (isTesting.value || isSaving.value || !checkRequired(['model', 'endpoint'])) return;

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
    if (
      mounted &&
      profileId === props.editProfileId &&
      snapshot === JSON.stringify(formData.value)
    ) {
      testError.value = t('setting.ai.aiTestFailed');
    }
  } finally {
    isTesting.value = false;
  }
}

// Save the profile
async function saveProfile() {
  if (isSaving.value) return;
  saveError.value = null;
  if (!checkRequired(['name', 'model', 'endpoint'])) return;
  isSaving.value = true;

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
</script>

<template>
  <SettingsEditorDialog
    :title="editorTitle"
    :busy="isSaving"
    :before-close="canLeave"
    @close="emit('close')"
  >
    <fieldset :disabled="isSaving" class="min-w-0">
      <OverlayTabs
        v-model="activePane"
        :id-prefix="paneId"
        :label="editorTitle"
        :items="panes"
        :disabled="isSaving"
      />

      <div
        v-show="activePane === 'connection'"
        :id="paneId + '-panel-connection'"
        :aria-labelledby="paneId + '-tab-connection'"
        role="tabpanel"
        class="profile-fields"
      >
        <div class="profile-field">
          <label :for="paneId + '-name'">{{ t('setting.ai.profileName') }}</label>
          <input
            :id="paneId + '-name'"
            v-model="formData.name"
            type="text"
            :placeholder="t('setting.ai.profileNamePlaceholder')"
            :aria-invalid="requiredField === 'name' || undefined"
            :aria-describedby="requiredField === 'name' ? paneId + '-name-error' : undefined"
            class="input-field w-full"
            required
          />
          <small v-if="requiredField === 'name'" :id="paneId + '-name-error'" class="profile-error">
            {{ t('setting.ai.nameRequired') }}
          </small>
        </div>
        <div class="profile-field">
          <label :for="paneId + '-model'">{{ t('setting.ai.aiModel') }}</label>
          <input
            :id="paneId + '-model'"
            v-model="formData.model"
            type="text"
            :placeholder="t('setting.ai.aiModelPlaceholder')"
            :aria-invalid="requiredField === 'model' || undefined"
            :aria-describedby="requiredField === 'model' ? paneId + '-model-error' : undefined"
            class="input-field w-full"
            required
          />
          <small
            v-if="requiredField === 'model'"
            :id="paneId + '-model-error'"
            class="profile-error"
          >
            {{ t('setting.ai.modelRequired') }}
          </small>
        </div>
        <div class="profile-field profile-field-wide">
          <label :for="paneId + '-endpoint'">{{ t('setting.ai.aiEndpoint') }}</label>
          <input
            :id="paneId + '-endpoint'"
            v-model="formData.endpoint"
            type="text"
            :placeholder="t('setting.ai.aiEndpointPlaceholder')"
            class="input-field w-full"
            :aria-invalid="requiredField === 'endpoint' || undefined"
            :aria-describedby="`${paneId}-endpoint-hint${requiredField === 'endpoint' ? ` ${paneId}-endpoint-error` : ''}`"
            required
          />
          <small
            v-if="requiredField === 'endpoint'"
            :id="paneId + '-endpoint-error'"
            class="profile-error"
          >
            {{ t('setting.ai.endpointRequired') }}
          </small>
          <small :id="paneId + '-endpoint-hint'" class="text-xs text-text-secondary">
            {{ t('setting.ai.aiEndpointDesc') }}
          </small>
        </div>
        <label class="profile-field profile-field-wide">
          <span>{{ t('setting.ai.aiApiKey') }}</span>
          <input
            v-model="formData.api_key"
            type="password"
            :placeholder="t('setting.ai.aiApiKeyPlaceholder')"
            class="input-field w-full"
          />
        </label>
      </div>

      <div
        v-show="activePane === 'headers'"
        :id="paneId + '-panel-headers'"
        :aria-labelledby="paneId + '-tab-headers'"
        role="tabpanel"
        class="profile-headers"
      >
        <KeyValueList
          v-model="formData.custom_headers"
          :key-placeholder="t('setting.ai.aiCustomHeadersName')"
          :value-placeholder="t('setting.ai.aiCustomHeadersValue')"
          :add-button-text="t('setting.ai.aiCustomHeadersAdd')"
          :remove-button-title="t('setting.ai.aiCustomHeadersRemove')"
          :debounce-ms="0"
          ascii-only
        />
      </div>

      <div ref="feedback" class="profile-support">
        <p v-if="testError" role="alert" class="text-sm" style="color: var(--overlay-danger)">
          {{ testError }}
        </p>
        <p
          v-else-if="testResult?.config_valid && testResult.connection_success"
          role="status"
          class="flex items-center gap-1.5 text-sm"
          style="color: var(--overlay-success)"
        >
          <PhCheckCircle :size="16" class="shrink-0" aria-hidden="true" />
          {{ t('setting.ai.aiConfigAllGood') }}
        </p>
        <dl v-if="testResult" class="profile-test-details">
          <div>
            <dt>{{ t('setting.ai.configValid') }}</dt>
            <dd>{{ t(testResult.config_valid ? 'common.action.yes' : 'common.action.no') }}</dd>
          </div>
          <div>
            <dt>{{ t('setting.ai.connectionSuccess') }}</dt>
            <dd>
              {{ t(testResult.connection_success ? 'common.action.yes' : 'common.action.no') }}
            </dd>
          </div>
          <div v-if="testResult.response_time_ms > 0">
            <dt>{{ t('setting.ai.responseTime') }}</dt>
            <dd>{{ testResult.response_time_ms }} {{ t('common.time.ms') }}</dd>
          </div>
        </dl>
        <button
          type="button"
          class="inline-flex items-center gap-1.5 text-xs text-accent hover:underline"
          @click="openDocumentation"
        >
          <PhBookOpen :size="14" aria-hidden="true" />
          {{ t('setting.ai.aiConfigurationGuide') }}
        </button>
      </div>
    </fieldset>

    <template #footer>
      <p
        v-if="saveError"
        role="alert"
        class="w-full break-words text-xs"
        style="color: var(--overlay-danger)"
      >
        {{ saveError }}
      </p>
      <button
        type="button"
        class="overlay-button overlay-ghost me-auto"
        data-testid="test-connection"
        :disabled="isSaving || isTesting"
        @click="testConfiguration"
      >
        <PhArrowClockwise
          :size="16"
          :class="{ 'motion-safe:animate-spin': isTesting }"
          aria-hidden="true"
        />
        {{ isTesting ? t('setting.ai.testing') : t('setting.ai.testAIConfig') }}
      </button>
      <button
        type="button"
        class="overlay-button overlay-secondary"
        :disabled="isSaving"
        @click="dismiss"
      >
        {{ t('common.action.cancel') }}
      </button>
      <button
        type="button"
        class="overlay-button overlay-primary"
        :disabled="isSaving"
        @click="saveProfile"
      >
        {{ isSaving ? t('common.action.saving') : t('common.action.save') }}
      </button>
    </template>
  </SettingsEditorDialog>
</template>

<style scoped>
.profile-fields {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.75rem;
  padding-block: 1rem;
}

.profile-field {
  display: grid;
  align-content: start;
  gap: 0.25rem;
  color: var(--text-primary);
  font-size: 0.8125rem;
}

.profile-field:focus-within > :is(label, span):first-child {
  color: var(--ui-accent-text);
}

.profile-field-wide {
  grid-column: 1 / -1;
}

.profile-error {
  color: var(--overlay-danger);
  font-size: 0.75rem;
}

.profile-headers {
  padding-block: 1rem;
}

.profile-support {
  display: grid;
  justify-items: start;
  gap: 0.45rem;
  padding-block-start: 0.75rem;
  border-top: 1px solid var(--overlay-line);
}

.profile-test-details {
  width: 100%;
  padding-block: 0.625rem;
  display: flex;
  flex-wrap: wrap;
  gap: 0.375rem 1rem;
  color: var(--text-secondary);
  font-size: 0.75rem;
}

.profile-test-details div {
  display: flex;
  gap: 0.375rem;
}

.profile-test-details dd {
  overflow-wrap: anywhere;
  font-variant-numeric: tabular-nums;
  color: var(--text-primary);
}

@container settings-pane (max-width: 30rem) {
  .profile-fields {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
