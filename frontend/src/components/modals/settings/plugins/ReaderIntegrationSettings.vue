<script setup lang="ts">
import { computed, ref, onMounted, onBeforeUnmount } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhArrowClockwise } from '@phosphor-icons/vue';
import type { SettingsData } from '@/types/settings';
import type { ReaderSyncStatus } from '@/types/models';
import { useAppStore } from '@/stores/app';
import { NestedSettingsContainer, NumberControl, SettingItem, SubSettingItem, InputControl, ToggleControl } from '@/components/settings';
import ReaderProviderIcon from '@/components/common/ReaderProviderIcon.vue';

const props = defineProps<{ settings: SettingsData; provider: 'freshrss' | 'miniflux' }>();
const emit = defineEmits<{ 'update:settings': [settings: SettingsData] }>();
const { t } = useI18n();
const store = useAppStore();
const name = computed(() => (props.provider === 'miniflux' ? 'Miniflux' : 'FreshRSS'));
type Field =
  'enabled' | 'server_url' | 'username' | 'api_password' | 'auto_sync_interval' | 'sync_on_startup';
function key(field: Field) {
  return `${props.provider}_${field}` as const;
}
const enabled = computed(() => props.settings[`${props.provider}_enabled`]);
function update(field: Field, value: string | boolean | number) {
  const changingAccount = field === 'server_url' || field === 'username';
  emit('update:settings', {
    ...props.settings,
    [key(field)]: value,
    ...(changingAccount && props.settings.reader_subscription_target === props.provider
      ? { reader_subscription_target: 'local' }
      : {}),
  });
}
async function toggle(event: Event) {
  const target = event.target as HTMLInputElement;
  if (
    !target.checked &&
    !(await window.showConfirm({
      title: name.value,
      message: t('setting.freshrss.disableConfirm'),
      isDanger: true,
    }))
  ) {
    target.checked = true;
    return;
  }
  emit('update:settings', {
    ...props.settings,
    [key('enabled')]: target.checked,
    ...(!target.checked && props.settings.reader_subscription_target === props.provider
      ? { reader_subscription_target: 'local' }
      : {}),
  });
}
async function toggleUploads(event: Event) {
  const input = event.target as HTMLInputElement;
  const checked = input.checked;
  input.checked = !checked;
  if (checked && !(await window.showConfirm({
    title: t('setting.freshrss.sendNew', { name: name.value }),
    message: t('setting.freshrss.sendNewConfirm', { name: name.value }),
  }))) return;
  if (controller.signal.aborted || !enabled.value) return;
  emit('update:settings', {
    ...props.settings,
    reader_subscription_target: checked ? props.provider : 'local',
  });
}
const requestingSync = ref(false);
const statusSyncing = ref(false);
const syncing = computed(() => requestingSync.value || statusSyncing.value);
const lastSync = ref<string | null>(null);
const lastError = ref<ReaderSyncStatus['last_error']>('');
const controller = new AbortController();
let poll: ReturnType<typeof setInterval> | undefined;
let fetchingStatus = false;
async function status() {
  if (!enabled.value || fetchingStatus) return;
  fetchingStatus = true;
  try {
    const res = await fetch(`/api/${props.provider}/status`, { signal: controller.signal });
    if (res.ok) {
      const data: ReaderSyncStatus = await res.json();
      lastSync.value = data.last_sync_time;
      lastError.value = data.last_error || '';
      statusSyncing.value = data.is_syncing === true;
    }
  } catch {
    /* Polling resumes on the next interval. */
  } finally {
    fetchingStatus = false;
  }
}
async function syncNow() {
  if (syncing.value) return;
  requestingSync.value = true;
  try {
    // Persist this integration's current values before starting sync, even if autosave is pending.
    const body = Object.fromEntries(
      (['enabled', 'server_url', 'username', 'api_password'] as Field[]).map((field) => [
        key(field),
        String(props.settings[key(field)]),
      ])
    );
    body.reader_subscription_target = props.settings.reader_subscription_target;
    const saved = await fetch('/api/settings', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
      signal: controller.signal,
    });
    if (!saved.ok) throw new Error();
    await store.startFreshRSSStatusPolling();
    const res = await fetch(`/api/${props.provider}/sync`, {
      method: 'POST',
      signal: controller.signal,
    });
    if (!res.ok) throw new Error();
    window.showToast(t('setting.freshrss.syncStarted'), 'success');
    await status();
  } catch {
    if (!controller.signal.aborted) window.showToast(t('setting.freshrss.syncFailed'), 'error');
  } finally {
    requestingSync.value = false;
  }
}
onMounted(() => {
  void status();
  poll = setInterval(status, 5000);
});
onBeforeUnmount(() => {
  controller.abort();
  clearInterval(poll);
});
</script>

<template>
  <div>
    <SettingItem
      :data-setting-id="provider + 'Integration'"
      :title="t('setting.freshrss.integration', { name })"
    >
      <template #icon>
        <ReaderProviderIcon :provider="provider" class="setting-row-logo" />
      </template>
      <ToggleControl
        :model-value="enabled"
        :aria-label="t('setting.freshrss.integration', { name })"
        @change="toggle"
      />
    </SettingItem>
    <NestedSettingsContainer v-if="enabled">
      <SubSettingItem
        :data-setting-id="provider + '.serverUrl'" :title="t('setting.freshrss.serverUrl')"
        :description="t('setting.freshrss.serverUrlDesc')"
        layout="editor"
        required
      >
        <InputControl
          type="url"
          :model-value="settings[`${provider}_server_url`]"
          :placeholder="`https://${provider}.example.com`"
          width="w-full"
          @update:model-value="update('server_url', $event)"
        />
      </SubSettingItem>
      <SubSettingItem
        :data-setting-id="provider + '.username'" :title="t('setting.freshrss.username')"
        required
      >
        <InputControl
          :model-value="settings[`${provider}_username`]"
          :placeholder="t('setting.freshrss.usernamePlaceholder')"
          width="md"
          @update:model-value="update('username', $event)"
        />
      </SubSettingItem>
      <SubSettingItem
        :data-setting-id="provider + '.apiPassword'" :title="t('setting.freshrss.apiPassword')"
        :description="t('setting.freshrss.apiPasswordDesc')"
      >
        <InputControl
          type="password"
          :model-value="settings[`${provider}_api_password`]"
          :placeholder="t('setting.freshrss.apiPasswordPlaceholder')"
          width="md"
          @update:model-value="update('api_password', $event)"
        />
      </SubSettingItem>
      <SubSettingItem
        :data-setting-id="provider + '.sendNew'"
        :title="t('setting.freshrss.sendNew', { name })"
        :description="t('setting.freshrss.sendNewDesc')"
      >
        <ToggleControl
          :model-value="settings.reader_subscription_target === provider"
          :aria-label="t('setting.freshrss.sendNew', { name })"
          @change="toggleUploads"
        />
      </SubSettingItem>
      <SubSettingItem :data-setting-id="provider + '.syncNow'" :title="t('setting.freshrss.syncNow')" :description="t('setting.freshrss.syncNowDesc')">
        <template #meta>
          {{ t('setting.freshrss.lastSync') }}:
          <span class="theme-number">{{
            lastSync ? new Date(lastSync).toLocaleString() : t('setting.freshrss.never')
          }}</span>
        </template>
        <template #extraInfo>
          <div
            v-if="lastError && !syncing"
            class="mt-1 wrap-anywhere text-xs text-[var(--overlay-danger)]"
            role="status"
          >
            {{ t(`setting.freshrss.syncErrors.${lastError}`) }}
          </div>
        </template>
        <button
          class="btn-secondary aria-busy:text-[var(--ui-accent-text)]"
          :aria-busy="syncing"
          :disabled="syncing"
          @click="syncNow"
        >
          <PhArrowClockwise :size="16" :class="{ 'motion-safe:animate-spin': syncing }" />
          {{ t(syncing ? 'setting.freshrss.syncing' : 'setting.freshrss.sync') }}
        </button>
      </SubSettingItem>
      <SubSettingItem
        :data-setting-id="provider + '.autoSyncInterval'" :title="t('setting.freshrss.autoSyncInterval')"
        :description="t('setting.freshrss.autoSyncIntervalDesc')"
      >
        <NumberControl
          :min="0"
          :max="525600"
          :model-value="settings[`${provider}_auto_sync_interval`]"
          :suffix="t('common.time.minutes')"
          update-on-input
          @update:model-value="
            update('auto_sync_interval', Math.min(525600, Math.max(0, Number($event) || 0)))
          "
        />
      </SubSettingItem>
      <SubSettingItem :data-setting-id="provider + '.syncOnStartup'" :title="t('setting.freshrss.syncOnStartup')">
        <ToggleControl
          :model-value="settings[`${provider}_sync_on_startup`]"
          :aria-label="t('setting.freshrss.syncOnStartup')"
          @update:model-value="update('sync_on_startup', $event)"
        />
      </SubSettingItem>
    </NestedSettingsContainer>
  </div>
</template>
