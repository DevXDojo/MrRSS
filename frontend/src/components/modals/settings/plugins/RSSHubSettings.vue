<script setup lang="ts">
import { ref, computed } from 'vue';
import { PhPulse, PhSpinnerGap } from '@phosphor-icons/vue';
import { useI18n } from 'vue-i18n';
import type { SettingsData } from '@/types/settings';
import { useAppStore } from '@/stores/app';
import {
  NestedSettingsContainer,
  SubSettingItem,
  InputControl,
  SettingItem,
  ToggleControl,
} from '@/components/settings';

const { t } = useI18n();
const store = useAppStore();

interface Props {
  settings: SettingsData;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  'update:settings': [settings: SettingsData];
}>();

function updateSetting(key: keyof SettingsData, value: any) {
  emit('update:settings', {
    ...props.settings,
    [key]: value,
  });
}

const isTesting = ref(false);

// Check if there are any RSSHub feeds
const hasRSSHubFeeds = computed(() => {
  return store.feeds && store.feeds.some((f) => f.url.startsWith('rsshub://'));
});

// Handle RSSHub toggle - prevent disabling if there are RSSHub feeds
function handleToggleRSSHub(e: Event) {
  const target = e.target as HTMLInputElement;
  const newValue = target.checked;

  // Prevent disabling if there are RSSHub feeds
  if (!newValue && hasRSSHubFeeds.value) {
    window.showToast(t('setting.rsshub.cannotDisableWithFeeds'), 'error');
    // Reset checkbox to enabled
    target.checked = true;
    return;
  }

  updateSetting('rsshub_enabled', newValue);
}

// Test RSSHub connection
async function testConnection() {
  isTesting.value = true;

  try {
    const response = await fetch('/api/rsshub/test-connection', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        endpoint: props.settings.rsshub_endpoint,
        api_key: props.settings.rsshub_api_key,
      }),
    });

    const result = await response.json();

    if (result.success) {
      window.showToast(t('setting.rsshub.connectionSuccessful'), 'success');
    } else {
      window.showToast(result.error || t('setting.rsshub.connectionFailed'), 'error');
    }
  } catch (error) {
    window.showToast(
      error instanceof Error ? error.message : t('setting.rsshub.connectionFailed'),
      'error'
    );
  } finally {
    isTesting.value = false;
  }
}
</script>

<template>
  <!-- Enable RSSHub -->
  <SettingItem
    data-setting-id="setting.rsshub.enabled"
    :title="t('setting.rsshub.enabled')"
  >
    <template #icon>
      <img src="/assets/plugin_icons/rsshub.svg" alt="" class="setting-row-logo" />
    </template>
    <ToggleControl
      :model-value="props.settings.rsshub_enabled"
      :aria-label="t('setting.rsshub.enabled')"
      @change="handleToggleRSSHub"
    />
  </SettingItem>

  <NestedSettingsContainer v-if="props.settings.rsshub_enabled">

    <!-- Endpoint -->
    <SubSettingItem
      data-setting-id="setting.rsshub.endpoint"
      :title="t('setting.rsshub.endpoint')"
      :description="t('setting.rsshub.notSuggestOfficial')"
      layout="editor"
      required
    >
      <InputControl
        :model-value="props.settings.rsshub_endpoint"
        class="font-mono"
        placeholder="https://rsshub.app"
        width="w-full"
        @update:model-value="updateSetting('rsshub_endpoint', $event)"
      />
    </SubSettingItem>

    <!-- API Key -->
    <SubSettingItem
      data-setting-id="setting.rsshub.apiKey"
      :title="t('setting.rsshub.apiKey')"
    >
      <InputControl
        type="password"
        :model-value="props.settings.rsshub_api_key"
        :placeholder="t('setting.rsshub.optional')"
        width="md"
        @update:model-value="updateSetting('rsshub_api_key', $event)"
      />
    </SubSettingItem>

    <!-- Test Connection -->
    <SubSettingItem
      data-setting-id="setting.rsshub.testConnection"
      :title="t('setting.rsshub.testConnection')"
    >
      <button
        class="btn-secondary"
        :disabled="isTesting"
        :aria-busy="isTesting"
        @click="testConnection"
      >
        <PhSpinnerGap
          v-if="isTesting"
          :size="16"
          class="motion-safe:animate-spin"
          aria-hidden="true"
        />
        <PhPulse v-else :size="16" aria-hidden="true" />
        {{ isTesting ? t('setting.rsshub.testing') : t('setting.rsshub.testConnection') }}
      </button>
    </SubSettingItem>
  </NestedSettingsContainer>
</template>
