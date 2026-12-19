import { onBeforeUnmount } from 'vue';

// Only handles take over a touch. Reuse the tree's drag handlers so the preview,
// auto-expansion, pinned ordering and provider restrictions stay in sync.
export function useTouchReorder() {
  let active: { handle: HTMLElement; id: number; x: number; y: number; started: boolean } | null =
    null;

  function dispatch(target: Element, type: string, event?: PointerEvent) {
    return target.dispatchEvent(
      new DragEvent(type, {
        bubbles: true,
        cancelable: true,
        clientX: event?.clientX,
        clientY: event?.clientY,
      })
    );
  }

  function cancel() {
    const drag = active;
    active = null;
    if (!drag) return;
    if (drag.started) dispatch(drag.handle, 'dragend');
    if (drag.handle.hasPointerCapture(drag.id)) drag.handle.releasePointerCapture(drag.id);
  }

  function pointerdown(event: PointerEvent) {
    if (event.pointerType !== 'touch') return;
    cancel();
    if (!event.isPrimary || !(event.target instanceof Element)) return;
    const handle = event.target.closest<HTMLElement>('[data-reorder]');
    if (!handle) return;
    handle.setPointerCapture(event.pointerId);
    active = { handle, id: event.pointerId, x: event.clientX, y: event.clientY, started: false };
  }

  function pointermove(event: PointerEvent) {
    if (!active || active.id !== event.pointerId) return;
    const { handle, x, y } = active;
    if (!active.started) {
      if (Math.hypot(event.clientX - x, event.clientY - y) < 6) return;
      if (!dispatch(handle, 'dragstart', event)) return cancel();
      active.started = true;
    }
    const target = document
      .elementFromPoint(event.clientX, event.clientY)
      ?.closest(
        handle.dataset.reorder === 'category' ? '.category-header' : '.feed-item, .category-header'
      );
    if (target && (event.currentTarget as Element).contains(target)) {
      dispatch(target, 'dragover', event);
      if (event.type === 'pointerup') dispatch(target, 'drop', event);
    }
  }

  function pointerup(event: PointerEvent) {
    if (active?.id !== event.pointerId) return;
    if (active.started) pointermove(event);
    cancel();
  }

  onBeforeUnmount(cancel);
  return { pointerdown, pointermove, pointerup, pointercancel: cancel, lostpointercapture: cancel };
}
