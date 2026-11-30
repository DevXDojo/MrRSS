<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
const props = defineProps<{ feedId: number; standalone?: boolean }>();
const { t } = useI18n();
const contentSelector = ref('');
const removeSelector = ref('');
const cookie = ref('');
const cookieOrigin = ref('');
const hasCookie = ref(false);
const clearCookie = ref(false);
const loading = ref(true);
const saving = ref(false);
const loadFailed = ref(false);
const saveFailed = ref(false);
const retry = ref(0);
const canSave = computed(() => !loading.value && !loadFailed.value && !saving.value);
watch(
  [() => props.feedId, retry],
  async ([id], _, onCleanup) => {
    const controller = new AbortController();
    onCleanup(() => controller.abort());
    loading.value = true;
    loadFailed.value = false;
    saveFailed.value = false;
    try {
      const res = await fetch(`/api/feeds/content-options?id=${id}`, { signal: controller.signal });
      if (!res.ok) throw new Error('Content options');
      const options = await res.json();
      if (controller.signal.aborted) return;
      contentSelector.value = options.content_selector || '';
      removeSelector.value = options.remove_selector || '';
      cookieOrigin.value = options.cookie_origin || '';
      hasCookie.value = options.has_cookie === true;
      cookie.value = '';
      clearCookie.value = false;
    } catch {
      if (!controller.signal.aborted) loadFailed.value = true;
    } finally {
      if (!controller.signal.aborted) loading.value = false;
    }
  },
  { immediate: true }
);
async function save() {
  if (loading.value || loadFailed.value || saving.value) return;
  saving.value = true;
  saveFailed.value = false;
  try {
    const res = await fetch(`/api/feeds/content-options?id=${props.feedId}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        content_selector: contentSelector.value,
        remove_selector: removeSelector.value,
        cookie_origin: cookieOrigin.value,
        ...(clearCookie.value ? { cookie: '' } : cookie.value ? { cookie: cookie.value } : {}),
      }),
    });
    if (!res.ok) throw new Error('Content options');
    const saved = await res.json();
    hasCookie.value = saved.has_cookie === true;
    cookie.value = '';
    clearCookie.value = false;
    window.showToast(t('modal.feed.contentOptionsSaved'), 'success');
  } catch {
    saveFailed.value = true;
  } finally {
    saving.value = false;
  }
}

defineExpose({ canSave, save, saving });
</script>
<template>
  <p v-if="loading" role="status" class="py-3 text-sm text-text-secondary">
    {{ t('common.state.loading') }}
  </p>
  <div v-else-if="loadFailed" class="space-y-2 py-3 text-sm">
    <p role="alert">{{ t('modal.feed.contentOptionsError') }}</p>
    <button type="button" class="overlay-button overlay-ghost -ms-2" @click="retry++">
      {{ t('modal.feed.retry') }}
    </button>
  </div>
  <fieldset
    v-else
    class="min-w-0 space-y-3"
    :class="{ 'overlay-divider border-t py-3': !standalone }"
    :disabled="saving"
  >
    <legend :class="standalone ? 'sr-only' : 'text-sm font-medium'">
      {{ t('modal.feed.contentOptions') }}
    </legend>
    <p class="text-xs text-text-secondary">
      {{
        t(standalone ? 'modal.feed.contentOptionsStandaloneHelp' : 'modal.feed.contentOptionsHelp')
      }}
    </p>
    <label class="block text-sm text-text-primary">
      {{ t('modal.feed.contentSelector') }}
      <input
        v-model="contentSelector"
        data-testid="content-selector"
        maxlength="4096"
        class="w-full mt-1 px-3 py-2 bg-bg-secondary border border-border rounded-lg"
        placeholder="article .content"
      />
    </label>
    <label class="block text-sm text-text-primary">
      {{ t('modal.feed.removeSelector') }}
      <input
        v-model="removeSelector"
        data-testid="remove-selector"
        maxlength="4096"
        class="w-full mt-1 px-3 py-2 bg-bg-secondary border border-border rounded-lg"
        placeholder=".advertisement, .related"
      />
    </label>
    <div class="overlay-divider space-y-3 border-t pt-3">
      <h4 class="text-sm font-semibold">{{ t('modal.feed.siteAccess') }}</h4>
      <label class="block text-sm text-text-primary">
        {{ t('modal.feed.cookieOrigin') }}
        <input
          v-model="cookieOrigin"
          data-testid="cookie-origin"
          class="w-full mt-1 px-3 py-2 bg-bg-secondary border border-border rounded-lg"
          placeholder="https://example.com"
        />
      </label>
      <label class="block text-sm text-text-primary">
        {{ t('modal.feed.cookie') }}
        <input
          v-model="cookie"
          data-testid="feed-cookie"
          type="password"
          autocomplete="new-password"
          maxlength="8192"
          class="w-full mt-1 px-3 py-2 bg-bg-secondary border border-border rounded-lg"
          :placeholder="hasCookie ? t('modal.feed.cookieSaved') : 'name=value; name2=value2'"
          :disabled="clearCookie"
        />
      </label>
      <p class="text-xs text-text-secondary">{{ t('modal.feed.cookieHelp') }}</p>
      <label v-if="hasCookie" class="flex items-center gap-2 text-sm"
        ><input v-model="clearCookie" type="checkbox" />{{ t('modal.feed.clearCookie') }}</label
      >
    </div>
    <p v-if="saveFailed" role="alert" class="text-sm text-[var(--overlay-danger)]">
      {{ t('modal.feed.contentOptionsError') }}
    </p>
    <button v-if="!standalone" type="button" class="overlay-button overlay-secondary" @click="save">
      {{ saving ? t('common.action.saving') : t('modal.feed.saveContentOptions') }}
    </button>
  </fieldset>
</template>
