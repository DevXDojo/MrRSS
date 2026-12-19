import {
  computed,
  inject,
  nextTick,
  onBeforeUnmount,
  provide,
  shallowRef,
  type InjectionKey,
  type ShallowRef,
} from 'vue';
import { useI18n } from 'vue-i18n';

interface SettingsEditor {
  canLeave: () => Promise<boolean>;
}

const editorKey: InjectionKey<ShallowRef<SettingsEditor | undefined>> = Symbol('settingsEditor');

export function provideSettingsEditorGuard() {
  const editor = shallowRef<SettingsEditor>();
  provide(editorKey, editor);
  return {
    canLeave: () => editor.value?.canLeave() ?? Promise.resolve(true),
    editorOpen: computed(() => Boolean(editor.value)),
  };
}

export function useSettingsEditorNavigation() {
  const editor = inject(editorKey, undefined);
  return () => editor?.value?.canLeave() ?? Promise.resolve(true);
}

export function useDiscardGuard(
  isDirty: () => boolean,
  isSaving: () => boolean,
  close: () => void
) {
  const { t } = useI18n();
  let confirming = false;

  async function canLeave(): Promise<boolean> {
    if (isSaving() || confirming) return false;
    if (!isDirty()) return true;
    const trigger = document.activeElement;
    confirming = true;
    try {
      const confirmed = await window.showConfirm({
        title: t('modal.common.unsavedChangesTitle'),
        message: t('modal.common.unsavedChangesMessage'),
        confirmText: t('common.action.discard'),
        cancelText: t('common.cancel'),
        isDanger: true,
      });
      if (!confirmed && trigger instanceof HTMLElement) {
        await nextTick();
        if (trigger.isConnected) trigger.focus({ preventScroll: true });
      }
      return confirmed;
    } finally {
      confirming = false;
    }
  }

  async function dismiss() {
    if (await canLeave()) close();
  }

  return { canLeave, dismiss };
}

export function useSettingsEditorGuard(
  isDirty: () => boolean,
  isSaving: () => boolean,
  close: () => void
) {
  const host = inject(editorKey, undefined);
  const { canLeave, dismiss } = useDiscardGuard(isDirty, isSaving, close);
  const editor = { canLeave };
  if (host) host.value = editor;
  onBeforeUnmount(() => {
    if (host?.value === editor) host.value = undefined;
  });
  return { canLeave, dismiss };
}
