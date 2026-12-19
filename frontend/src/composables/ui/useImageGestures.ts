import type { Ref } from 'vue';

interface Point {
  x: number;
  y: number;
}
interface Viewer {
  scale: Ref<number>;
  position: Ref<Point>;
  isDragging: Ref<boolean>;
}

// Coordinates are relative to the centre of the untransformed image.
export function useImageGestures(viewer: Viewer, previous: () => void, next: () => void) {
  let origin: Point;
  let centre: Point;
  let base: Point;
  let distance = 0;
  let zoom = 1;
  let canSwipe = false;
  let surface: HTMLElement | undefined;
  let image: HTMLImageElement | null;

  function midpoint(touches: TouchList) {
    const a = touches[0];
    const b = touches[1] ?? a;
    return {
      x: (a.clientX + b.clientX) / 2 - centre.x,
      y: (a.clientY + b.clientY) / 2 - centre.y,
    };
  }

  function span(touches: TouchList) {
    return Math.hypot(
      touches[0].clientX - touches[1].clientX,
      touches[0].clientY - touches[1].clientY
    );
  }

  function start(event: TouchEvent) {
    if (event.touches.length > 2) return cancel();
    const el = event.currentTarget as HTMLElement;
    const rect = el.getBoundingClientRect();
    image = el.querySelector('img');
    centre = { x: rect.left + rect.width / 2, y: rect.top + rect.height / 2 };
    origin = midpoint(event.touches);
    base = viewer.position.value;
    zoom = viewer.scale.value;
    distance = event.touches.length === 2 ? Math.max(1, span(event.touches)) : 0;
    canSwipe = !surface && !distance && zoom <= 1;
    surface = el;
    viewer.isDragging.value = true;
  }

  function move(event: TouchEvent) {
    if (!surface || event.touches.length !== (distance ? 2 : 1)) return;
    if (!distance && canSwipe) return;
    const point = midpoint(event.touches);
    const scale = distance
      ? Math.min(5, Math.max(1, (zoom * span(event.touches)) / distance))
      : zoom;
    const clamp = (n: number, overflow: number) => {
      const limit = Math.max(0, overflow / 2);
      return Math.min(limit, Math.max(-limit, n));
    };
    viewer.scale.value = scale;
    viewer.position.value = {
      x: clamp(
        point.x - ((origin.x - base.x) * scale) / zoom,
        (image?.clientWidth ?? 0) * scale - surface.clientWidth
      ),
      y: clamp(
        point.y - ((origin.y - base.y) * scale) / zoom,
        (image?.clientHeight ?? 0) * scale - surface.clientHeight
      ),
    };
  }

  function cancel() {
    surface = undefined;
    image = null;
    viewer.isDragging.value = false;
    canSwipe = false;
  }

  function end(event: TouchEvent) {
    if (!surface) return;
    if (event.touches.length) return start(event);
    const { clientX, clientY } = event.changedTouches[0];
    const dx = clientX - centre.x - origin.x;
    const dy = clientY - centre.y - origin.y;
    const change = canSwipe && Math.abs(dx) > Math.max(56, 1.5 * Math.abs(dy));
    cancel();
    if (change) (dx < 0 ? next : previous)();
  }

  return { start, move, end, cancel };
}
