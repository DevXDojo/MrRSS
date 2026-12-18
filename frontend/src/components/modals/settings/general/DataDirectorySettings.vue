<script setup lang="ts">
import { nextTick, onMounted, ref, useTemplateRef } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhDatabase, PhFolderOpen } from '@phosphor-icons/vue';
import { SettingItem } from '@/components/settings';
const { t } = useI18n();
interface StorageStatus {
  data_directory: string;
  pending_directory: string;
  last_error: string;
  managed: boolean;
}
const status = ref<StorageStatus | null>(null);
const path = ref('');
const busy = ref(false);
const backingUp = ref(false);
const editing = ref(false);
const destination = useTemplateRef<HTMLInputElement>('destination');
const changeButton = useTemplateRef<HTMLButtonElement>('changeButton');

async function setEditing(value: boolean) {
  editing.value = value;
  if (!value) path.value = '';
  await nextTick();
  (value ? destination.value : changeButton.value)?.focus();
}
async function request(url: string, options?: RequestInit) {
  const response = await fetch(url, options);
  if (!response.ok) {
    let message = t('setting.database.directoryFailed');
    try {
      const data = await response.json();
      message = data.error?.message || message;
    } catch {
      /* no JSON */
    }
    throw new Error(message);
  }
  return response.json();
}
onMounted(async () => {
  try {
    const response = await fetch('/api/settings/data-directory');
    if (response.status === 501) return;
    if (!response.ok) throw new Error(t('setting.database.directoryFailed'));
    status.value = await response.json();
  } catch {
    window.showToast(t('setting.database.directoryFailed'), 'error');
  }
});

async function backup() {
  if (backingUp.value) return;
  backingUp.value = true;
  try {
    const { name }: { name: string } = await request('/api/settings/backup', { method: 'POST' });
    if (name) window.showToast(t('setting.database.backupSaved', { name }), 'success');
  } catch {
    window.showToast(t('setting.database.backupFailed'), 'error');
  } finally {
    backingUp.value = false;
  }
}

async function browse() {
  busy.value = true;
  try {
    const data = await request('/api/settings/data-directory/select', { method: 'POST' });
    if (data.path) path.value = data.path;
  } catch (error) {
    window.showToast(
      error instanceof Error ? error.message : t('setting.database.directoryFailed'),
      'error'
    );
  } finally {
    busy.value = false;
  }
}
async function save() {
  const confirmed = await window.showConfirm({
    title: t('setting.database.dataDirectory'),
    message: t('setting.database.directoryConfirm', { path: path.value }),
  });
  if (!confirmed) return;
  busy.value = true;
  try {
    status.value = await request('/api/settings/data-directory', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ path: path.value }),
    });
    path.value = '';
    editing.value = false;
    window.showToast(t('setting.database.directoryScheduled'), 'success');
  } catch (error) {
    window.showToast(
      error instanceof Error ? error.message : t('setting.database.directoryFailed'),
      'error'
    );
  } finally {
    busy.value = false;
  }
}
async function cancel() {
  busy.value = true;
  try {
    status.value = await request('/api/settings/data-directory', { method: 'DELETE' });
  } catch (error) {
    window.showToast(
      error instanceof Error ? error.message : t('setting.database.directoryFailed'),
      'error'
    );
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <SettingItem
    data-setting-id="setting.database.dataDirectory"
    v-if="status"
    :icon="PhFolderOpen"
    :title="t('setting.database.dataDirectory')"
    :description="t('setting.database.directoryDescription')"
    :class="{ 'directory-summary': !editing && !status.pending_directory && !status.last_error }"
    layout="column"
  >
    <div class="space-y-1.5">
      <div class="flex flex-wrap items-center justify-between gap-x-3 gap-y-1">
        <p class="directory-current min-w-0 flex-1 text-xs break-all">
          <span class="text-text-secondary">{{ t('setting.database.directoryCurrent') }} </span>
          <span v-if="status.data_directory" class="font-mono text-[var(--ui-muted)]">{{
            status.data_directory
          }}</span>
        </p>
        <button
          v-if="status.managed && !editing && !status.pending_directory"
          ref="changeButton"
          type="button"
          class="btn-secondary ml-auto text-xs"
          @click="setEditing(true)"
        >
          {{ t('setting.database.directoryChange') }}
        </button>
      </div>
      <p v-if="!status.managed" class="text-xs text-text-secondary">
        {{ t('setting.database.directoryOverridden') }}
      </p>
      <template v-else>
        <p
          v-if="status.last_error"
          role="alert"
          class="wrap-anywhere text-xs text-[var(--overlay-danger)]"
        >
          {{ t('setting.database.directoryMigrationFailed') }} {{ status.last_error }}
        </p>
        <div v-if="status.pending_directory" class="flex flex-wrap items-center justify-between gap-2">
          <div class="min-w-0 text-xs" role="status">
            <p class="break-all">{{ t('setting.database.directoryPending') }} {{ status.pending_directory }}</p>
            <p class="text-text-secondary">{{ t('setting.database.directoryScheduled') }}</p>
          </div>
          <button type="button" class="btn-secondary ml-auto text-xs" :disabled="busy" @click="cancel">
            {{ t('setting.database.directoryCancel') }}
          </button>
        </div>
        <div v-else-if="editing" class="flex flex-wrap items-center gap-1.5">
          <input
            v-model="path"
            ref="destination"
            class="input-field min-w-36 flex-1 font-mono text-xs"
            :disabled="busy"
            :aria-label="t('setting.database.directoryDestination')"
            :placeholder="t('setting.database.directoryDestination')"
          />
          <button type="button" class="btn-secondary text-xs" :disabled="busy" @click="browse">
            {{ t('setting.database.directoryBrowse') }}
          </button>
          <button
            type="button"
            class="overlay-button overlay-primary"
            :disabled="busy || !path.trim()"
            @click="save"
          >
            {{ t('setting.database.directoryChange') }}
          </button>
          <button type="button" class="btn-secondary text-xs" :disabled="busy" @click="setEditing(false)">
            {{ t('common.cancel') }}
          </button>
        </div>
      </template>
    </div>
  </SettingItem>
  <SettingItem
    v-if="status"
    data-setting-id="setting.database.backup"
    :icon="PhDatabase"
    :title="t('setting.database.backup')"
    :description="t('setting.database.backupDesc')"
    description-display="inline"
  >
    <button type="button" class="btn-secondary text-xs" :disabled="backingUp || busy" @click="backup">
      {{ t(backingUp ? 'setting.database.backingUp' : 'setting.database.chooseBackupFolder') }}
    </button>
  </SettingItem>
</template>

<style scoped>
@media (min-width: 760px) and (pointer: fine) {
  .directory-summary {
    display: grid;
    grid-template-columns: max-content minmax(0, 1fr);
    align-items: center;
  }

  .directory-summary .directory-current {
    text-align: end;
  }
}
</style>
