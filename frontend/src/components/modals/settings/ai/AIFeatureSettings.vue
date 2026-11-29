<script setup lang="ts">
import { nextTick, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import {
  PhRobot,
  PhChatCircleText,
  PhBroom,
  PhMagnifyingGlass,
} from '@phosphor-icons/vue';
import {
  SettingGroup,
  SettingWithToggle,
  NestedSettingsContainer,
  SubSettingItem,
  TextAreaControl,
  ToggleControl,
} from '@/components/settings';
import AIProfileSelector from './AIProfileSelector.vue';
import AIChatQuickPromptsSettings from './AIChatQuickPromptsSettings.vue';
import '@/components/settings/styles.css';
import type { SettingsData } from '@/types/settings';

const { t } = useI18n();

interface Props {
  settings: SettingsData;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  'update:settings': [settings: SettingsData];
}>();

async function updateSetting(key: keyof SettingsData, value: any) {
  const anchor =
    document.activeElement instanceof HTMLElement
      ? document.activeElement.closest<HTMLElement>('.setting-item')
      : null;
  const scrollContainer = anchor?.closest<HTMLElement>('[data-settings-content]');
  const scrollTop = scrollContainer?.scrollTop;

  emit('update:settings', {
    ...props.settings,
    [key]: value,
  });

  await nextTick();
  if (scrollContainer && scrollTop !== undefined) {
    scrollContainer.scrollTop = scrollTop;
  }
}

const isDeleting = ref(false);

async function clearAllChatSessions() {
  const confirmed = await window.showConfirm({
    title: t('setting.ai.clearAllChats'),
    message: t('setting.ai.clearAllChatsConfirm'),
    isDanger: true,
  });
  if (!confirmed) return;

  isDeleting.value = true;
  try {
    const response = await fetch('/api/ai/chat/sessions/delete-all', {
      method: 'DELETE',
    });

    if (response.ok) {
      const data = await response.json();
      window.showToast(t('setting.ai.clearAllChatsSuccess', { count: data.count || 0 }), 'success');
    } else {
      const errorText = await response.text();
      console.error('Server error:', response.status, errorText);
      window.showToast(t('setting.ai.clearAllChatsFailed'), 'error');
    }
  } catch (error) {
    console.error('Failed to clear chat sessions:', error);
    window.showToast(t('setting.ai.clearAllChatsFailed'), 'error');
  } finally {
    isDeleting.value = false;
  }
}
</script>

<template>
  <SettingGroup data-setting-id="setting.ai.aiFeatures" :icon="PhRobot" :title="t('setting.ai.aiFeatures')">
    <!-- AI Search -->
    <SettingWithToggle
      data-setting-id="setting.ai.aiSearchEnabled"
      :icon="PhMagnifyingGlass"
      :title="t('setting.ai.aiSearchEnabled')"
      :description="t('setting.ai.aiSearchEnabledDesc')"
      :model-value="props.settings.ai_search_enabled"
      @update:model-value="updateSetting('ai_search_enabled', $event)"
    />

    <NestedSettingsContainer v-if="props.settings.ai_search_enabled">
      <SubSettingItem
        data-setting-id="aiSearchProfile"
        :title="t('setting.ai.selectProfile')"
      >
        <AIProfileSelector
          :model-value="props.settings.ai_search_profile_id"
          @update:model-value="updateSetting('ai_search_profile_id', $event)"
        />
      </SubSettingItem>
    </NestedSettingsContainer>

    <!-- AI Chat -->
    <SettingWithToggle
      data-setting-id="setting.ai.aiChatEnabled"
      :icon="PhChatCircleText"
      :title="t('setting.ai.aiChatEnabled')"
      :model-value="props.settings.ai_chat_enabled"
      @update:model-value="updateSetting('ai_chat_enabled', $event)"
    />

    <NestedSettingsContainer v-if="props.settings.ai_chat_enabled">
      <SubSettingItem
        data-setting-id="setting.ai.saveChatHistory"
        :title="t('setting.ai.saveChatHistory')"
        :description="t('setting.ai.saveChatHistoryDesc')"
      >
        <ToggleControl
          :model-value="props.settings.ai_chat_save_history"
          @update:model-value="updateSetting('ai_chat_save_history', $event)"
        />
      </SubSettingItem>

      <SubSettingItem
        data-setting-id="aiChatProfile"
        :title="t('setting.ai.selectProfile')"
      >
        <AIProfileSelector
          :model-value="props.settings.ai_chat_profile_id"
          @update:model-value="updateSetting('ai_chat_profile_id', $event)"
        />
      </SubSettingItem>

      <SubSettingItem
        data-setting-id="setting.ai.responsePreferences"
        :title="t('setting.ai.responsePreferences')"
        :description="t('setting.ai.responsePreferencesDesc')"
        layout="editor"
      >
        <TextAreaControl
          id="ai-chat-response-preferences"
          :model-value="props.settings.ai_chat_response_preferences"
          :placeholder="t('setting.ai.responsePreferencesPlaceholder')"
          :rows="4"
          compact
          @update:model-value="updateSetting('ai_chat_response_preferences', $event)"
        />
      </SubSettingItem>

      <SubSettingItem
        data-setting-id="setting.ai.quickPrompts"
        :title="t('setting.ai.quickPrompts')"
        :description="t('setting.ai.quickPromptsDesc')"
        layout="editor"
      >
        <AIChatQuickPromptsSettings
          :model-value="props.settings.ai_chat_quick_prompts"
          @update:model-value="updateSetting('ai_chat_quick_prompts', $event)"
        />
      </SubSettingItem>

      <SubSettingItem
        data-setting-id="setting.ai.clearAllChats"
        v-if="props.settings.ai_chat_save_history"
        :title="t('setting.ai.clearAllChats')"
      >
        <button
          type="button"
          :disabled="isDeleting"
          class="btn-secondary"
          @click="clearAllChatSessions"
        >
          <PhBroom :size="16" class="sm:w-5 sm:h-5" />
          {{ isDeleting ? t('setting.database.cleaning') : t('setting.ai.clearAllChatsButton') }}
        </button>
      </SubSettingItem>
    </NestedSettingsContainer>
  </SettingGroup>
</template>

<style scoped></style>
