<script setup lang="ts">
import { useI18n } from 'vue-i18n';
import { PhPlay, PhBinoculars } from '@phosphor-icons/vue';
import { ButtonControl, SettingGroup, SettingItem } from '@/components/settings';

const { t } = useI18n();

const emit = defineEmits<{
  'discover-all': [];
}>();

function handleDiscoverAll() {
  emit('discover-all');
}
</script>

<template>
  <SettingGroup
    data-setting-id="modal.feed.feedDiscovery"
    :title="t('modal.feed.feedDiscovery')"
    :description="t('modal.discovery.discoveryLongRunningWarning')"
  >
    <!-- Discover All Feeds -->
    <SettingItem
      data-setting-id="modal.discovery.discoverAllFeeds"
      :icon="PhBinoculars"
      :title="t('modal.discovery.discoverAllFeeds')"
    >
      <ButtonControl
        data-setting-id="modal.discovery.startDiscovery"
        :label="t('modal.discovery.startDiscovery')"
        :icon="PhPlay"
        class="text-[var(--ui-accent-text)]"
        type="secondary"
        @click="handleDiscoverAll"
      />
    </SettingItem>
  </SettingGroup>
</template>

<style scoped></style>
