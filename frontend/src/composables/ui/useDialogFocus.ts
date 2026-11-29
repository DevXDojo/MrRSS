import { nextTick, onBeforeMount, onBeforeUnmount, onMounted, onUnmounted, type Ref } from 'vue';

const focusable = 'a[href], button, input, select, textarea, iframe, [tabindex], [contenteditable]';

export function useDialogFocus(scope: Ref<HTMLElement | null>, isTop: () => boolean) {
  let opener: HTMLElement | undefined;
  let restore = false;

  const defaultTarget = (root: HTMLElement) =>
    root.querySelector<HTMLElement>('[data-dialog-focus]') ??
    root.querySelector<HTMLElement>('[role="dialog"][tabindex="-1"]');

  function onTab(event: KeyboardEvent) {
    const root = scope.value;
    if (event.key !== 'Tab' || event.defaultPrevented || !root || !isTop()) return;
    const checked = Array.from(
      root.querySelectorAll<HTMLInputElement>('input[type="radio"]:checked')
    );
    const controls = Array.from(root.querySelectorAll<HTMLElement>(focusable)).filter(
      (element) =>
        element.tabIndex >= 0 &&
        !element.matches(':disabled') &&
        !element.closest('[inert]') &&
        element.getClientRects().length > 0 &&
        (!(element instanceof HTMLInputElement) ||
          element.type !== 'radio' ||
          element.checked ||
          !checked.some((radio) => radio.name === element.name && radio.form === element.form))
    );
    const index = controls.indexOf(document.activeElement as HTMLElement);
    const next = event.shiftKey ? controls.at(-1) : controls[0];
    const atEdge = event.shiftKey ? index === 0 : index === controls.length - 1;
    if (index === -1 || atEdge) {
      event.preventDefault();
      (next ?? defaultTarget(root))?.focus();
    }
  }

  onBeforeMount(() => {
    if (document.activeElement instanceof HTMLElement) opener = document.activeElement;
  });

  onMounted(() => {
    const root = scope.value;
    if (root && isTop() && !root.contains(document.activeElement)) {
      defaultTarget(root)?.focus({ preventScroll: true });
    }
    document.addEventListener('keydown', onTab);
  });

  onBeforeUnmount(() => {
    restore =
      isTop() &&
      (scope.value?.contains(document.activeElement) === true ||
        document.activeElement === document.body);
    document.removeEventListener('keydown', onTab);
  });

  onUnmounted(async () => {
    if (!restore || !opener) return;
    await nextTick();
    if (document.activeElement === document.body && opener.isConnected) {
      opener.focus({ preventScroll: true });
    }
  });
}
