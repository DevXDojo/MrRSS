<script setup lang="ts">
import ModalFooter from '@/components/common/ModalFooter.vue';
import { computed, nextTick, onBeforeUnmount, ref, useId, type Component } from 'vue';
import { useI18n } from 'vue-i18n';
import {
  PhArrowUp,
  PhArrowDown,
  PhGlobe,
  PhArticle,
  PhBookOpenText,
  PhTranslate,
  PhTextAa,
  PhArticleNyTimes,
  PhCircle,
  PhStar,
  PhClockCountdown,
  PhArrowSquareOut,
  PhTextT,
  PhLinkSimple,
  PhArrowClockwise,
} from '@phosphor-icons/vue';
import BaseModal from '@/components/common/BaseModal.vue';
import SiYuanIcon from '@/components/common/SiYuanIcon.vue';
import { setSettingsFromRawData, useSettings } from '@/composables/core/useSettings';
import { parseToolbarLayout, toolbarActions, type ToolbarActionID } from '@/utils/articleToolbar';
import { useSettingsEditorGuard } from '@/composables/ui/useSettingsEditorGuard';

const props = defineProps<{ availableActions: readonly ToolbarActionID[]; showContent: boolean }>();
const emit = defineEmits<{ close: [] }>();
const { t } = useI18n();
const listTitle = useId();
const { settings } = useSettings();
const items = ref(parseToolbarLayout(settings.value.article_toolbar_layout));
const initialLayout = JSON.stringify(items.value);
const isDirty = computed(() => JSON.stringify(items.value) !== initialLayout);
const visiblePreview = computed(() =>
  items.value.filter((item) => item.visible && props.availableActions.includes(item.id))
);
const saveError = ref(false);
const saving = ref(false);
const { canLeave } = useSettingsEditorGuard(
  () => isDirty.value,
  () => saving.value,
  () => emit('close')
);
const actionIcons: Record<ToolbarActionID, Component | string> = {
  view: PhGlobe,
  readingMode: PhBookOpenText,
  translation: PhTranslate,
  read: PhCircle,
  favorite: PhStar,
  readLater: PhClockCountdown,
  browser: PhArrowSquareOut,
  copyTitle: PhTextT,
  copyLink: PhLinkSimple,
  reload: PhArrowClockwise,
  obsidian: '/assets/plugin_icons/obsidian.svg',
  notion: '/assets/plugin_icons/notion.svg',
  zotero: '/assets/plugin_icons/zotero.png',
  siyuan: SiYuanIcon,
};
let controller: AbortController | null = null;
onBeforeUnmount(() => controller?.abort());

function label(id: ToolbarActionID) {
  return t(toolbarActions.find((action) => action.id === id)!.label);
}

async function move(index: number, direction: number, event: MouseEvent) {
  const target = index + direction;
  if (target < 0 || target >= items.value.length) return;
  const button = event.currentTarget as HTMLButtonElement;
  [items.value[index], items.value[target]] = [items.value[target], items.value[index]];
  if (event.detail !== 0) return;
  await nextTick();
  const focus = button.disabled
    ? button.parentElement?.querySelector<HTMLButtonElement>('button:not(:disabled)')
    : button;
  focus?.focus({ preventScroll: true });
  focus?.scrollIntoView?.({ block: 'nearest' });
}

async function save() {
  if (saving.value || !isDirty.value) return;
  saving.value = true;
  saveError.value = false;
  controller = new AbortController();
  try {
    const response = await fetch('/api/settings', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ article_toolbar_layout: JSON.stringify(items.value) }),
      signal: controller.signal,
    });
    if (!response.ok) throw new Error('Unable to save toolbar settings');
    const data: Record<string, string> = await response.json();
    if (controller.signal.aborted) return;
    setSettingsFromRawData(data);
    window.dispatchEvent(new CustomEvent('settings-updated', { detail: { autoSave: true } }));
    emit('close');
  } catch {
    if (!controller.signal.aborted) saveError.value = true;
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <BaseModal
    mobile="page"
    :title="t('article.toolbar.customize')"
    size="md"
    :z-index="80"
    :loading="saving"
    :before-close="canLeave"
    @close="emit('close')"
  >
    <div class="px-4 pt-3 pb-2 sm:px-5">
      <p class="mb-2 text-sm text-text-secondary">{{ t('article.toolbar.customizeHint') }}</p>
      <section class="toolbar-preview" :aria-label="t('article.toolbar.preview')">
        <h4 class="text-xs font-semibold text-text-secondary">
          {{ t('article.toolbar.preview') }}
        </h4>
        <ol v-if="visiblePreview.length" class="toolbar-preview-items">
          <li
            v-for="item in visiblePreview"
            :key="item.id"
            :title="label(item.id)"
            :data-action="item.id"
          >
            <template v-if="item.id === 'translation'">
              <PhArticleNyTimes
                v-if="settings.translation_trigger_mode === 'manual'"
                :size="18"
                aria-hidden="true"
              />
              <PhTextAa :size="18" aria-hidden="true" />
              <PhTranslate :size="18" aria-hidden="true" />
            </template>
            <PhArticle
              v-else-if="item.id === 'view' && !showContent"
              :size="18"
              aria-hidden="true"
            />
            <img
              v-else-if="typeof actionIcons[item.id] === 'string'"
              :src="String(actionIcons[item.id])"
              alt=""
              width="18"
              height="18"
            />
            <component v-else :is="actionIcons[item.id]" :size="18" aria-hidden="true" />
            <span class="sr-only">{{ label(item.id) }}</span>
          </li>
        </ol>
        <p v-else class="text-xs text-text-secondary">{{ t('article.toolbar.previewEmpty') }}</p>
      </section>
      <h4 :id="listTitle" class="toolbar-list-heading">{{ t('article.toolbar.actionList') }}</h4>
      <ol class="toolbar-actions-list" :aria-labelledby="listTitle">
        <li v-for="(item, index) in items" :key="item.id" class="toolbar-action">
          <label class="flex min-w-0 flex-1 cursor-pointer items-center gap-2 py-1.5 text-sm">
            <input
              v-model="item.visible"
              type="checkbox"
              :disabled="saving"
              class="shrink-0 accent-accent"
            />
            <span class="min-w-0 break-words" :class="{ 'text-text-secondary': !item.visible }">
              {{ label(item.id) }}
              <small
                v-if="!availableActions.includes(item.id)"
                class="block text-xs text-text-secondary"
              >
                {{ t('article.toolbar.unavailableHere') }}
              </small>
            </span>
          </label>
          <div class="flex shrink-0 gap-1">
            <button
              type="button"
              class="overlay-icon-button"
              :disabled="saving || index === 0"
              :aria-label="t('article.toolbar.moveUp', { name: label(item.id) })"
              @click="move(index, -1, $event)"
            >
              <PhArrowUp :size="16" aria-hidden="true" />
            </button>
            <button
              type="button"
              class="overlay-icon-button"
              :disabled="saving || index === items.length - 1"
              :aria-label="t('article.toolbar.moveDown', { name: label(item.id) })"
              @click="move(index, 1, $event)"
            >
              <PhArrowDown :size="16" aria-hidden="true" />
            </button>
          </div>
        </li>
      </ol>
    </div>
    <template #footer>
      <p v-if="saveError" role="alert" class="mb-2 text-sm" style="color: var(--overlay-danger)">
        {{ t('article.toolbar.saveFailed') }}
      </p>
      <ModalFooter
        :primary-button="{ label: t('common.save'), disabled: saving || !isDirty, loading: saving }"
        :secondary-button="{ label: t('common.cancel'), disabled: saving }"
        @primary-click="save"
        @secondary-click="emit('close')"
      >
        <template #left>
          <button
            type="button"
            class="overlay-button overlay-ghost me-auto"
            :disabled="saving"
            @click="items = parseToolbarLayout('[]')"
          >
            {{ t('article.toolbar.reset') }}
          </button>
        </template>
      </ModalFooter>
    </template>
  </BaseModal>
</template>

<style scoped>
.toolbar-preview {
  position: sticky;
  z-index: 1;
  top: 0;
  display: grid;
  gap: 0.375rem;
  padding: 0.625rem 0;
  background: var(--overlay-paper);
}

.toolbar-preview-items,
.toolbar-preview-items li {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.toolbar-preview-items {
  flex-wrap: wrap;
  gap: 0.25rem;
  padding: 0.375rem 0.5rem;
  min-height: 2.25rem;
  background-color: var(--overlay-inset);
  border-radius: var(--ui-radius-control);
  color: var(--ui-ink);
}

.toolbar-preview-items li {
  padding: 0.125rem 0.25rem;
}

.toolbar-list-heading {
  margin-block: 0.375rem;
  font-size: 0.875rem;
  font-weight: 600;
}

.toolbar-action {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  min-height: 2.375rem;
}

.toolbar-action + .toolbar-action {
  border-block-start: 1px solid var(--ui-line);
}

.toolbar-action:is(:hover, :focus-within) {
  background-color: var(--ui-hover);
}

@media (pointer: coarse) {
  .toolbar-action {
    min-height: 2.75rem;
  }
}
</style>
