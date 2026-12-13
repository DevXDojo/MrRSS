<script setup lang="ts">
import { useI18n } from 'vue-i18n';
import { PhUpload, PhDownload, PhBroom } from '@phosphor-icons/vue';
import { ButtonControl, SettingGroup } from '@/components/settings';

const { t } = useI18n();

const emit = defineEmits<{
  'import-opml': [];
  'export-opml': [];
  'cleanup-database': [];
}>();

function handleImportOPML() {
  emit('import-opml');
}

function handleExportOPML() {
  emit('export-opml');
}

function handleCleanupDatabase() {
  emit('cleanup-database');
}
</script>

<template>
  <SettingGroup
    data-setting-id="setting.database.dataManagement"
    :title="t('setting.database.dataManagement')"
  >
    <div class="flex flex-wrap items-center gap-1.5 px-3 py-2">
      <ButtonControl
        data-setting-id="modal.opml.import"
        :label="t('modal.opml.import')"
        :icon="PhDownload"
        type="secondary"
        class="text-xs max-sm:flex-1"
        @click="handleImportOPML"
      />
      <ButtonControl
        data-setting-id="modal.opml.export"
        :label="t('modal.opml.export')"
        :icon="PhUpload"
        type="secondary"
        class="text-xs max-sm:flex-1"
        @click="handleExportOPML"
      />
      <ButtonControl
        data-setting-id="setting.database.cleanDatabase"
        :label="t('setting.database.cleanDatabase')"
        :icon="PhBroom"
        type="danger"
        class="text-xs max-sm:w-full sm:ml-auto"
        @click="handleCleanupDatabase"
      />
    </div>
  </SettingGroup>
</template>

<style scoped></style>
