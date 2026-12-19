import { ref } from 'vue';
import { describe, expect, it, vi } from 'vitest';
import { useImageGestures } from './useImageGestures';

function setup() {
  const surface = document.createElement('div');
  const image = document.createElement('img');
  surface.append(image);
  for (const el of [surface, image]) {
    Object.defineProperties(el, { clientWidth: { value: 320 }, clientHeight: { value: 400 } });
  }
  surface.getBoundingClientRect = () => new DOMRect(0, 0, 320, 400);
  const viewer = { scale: ref(1), position: ref({ x: 0, y: 0 }), isDragging: ref(false) };
  const next = vi.fn();
  const previous = vi.fn();
  const gestures = useImageGestures(viewer, previous, next);
  function touch(points: number[], x = 0, y = 200) {
    return {
      currentTarget: surface,
      touches: points.map((clientX) => ({ clientX, clientY: 200 })),
      changedTouches: [{ clientX: x, clientY: y }],
    } as unknown as TouchEvent;
  }
  return { gestures, viewer, next, previous, touch };
}

describe('image gestures', () => {
  it('requires a deliberate horizontal swipe and ignores cancellation', () => {
    const { gestures, next, previous, touch } = setup();
    gestures.start(touch([200]));
    gestures.cancel();
    gestures.end(touch([], 10));
    gestures.start(touch([200]));
    gestures.end(touch([], 160));
    gestures.start(touch([200]));
    gestures.end(touch([], 100, 60));
    gestures.start(touch([200]));
    gestures.end(touch([], 40));
    gestures.start(touch([40]));
    gestures.end(touch([], 200));
    expect(next).toHaveBeenCalledTimes(1);
    expect(previous).toHaveBeenCalledTimes(1);
  });

  it('keeps the pinch focal point fixed and bounds one-finger panning', () => {
    const { gestures, viewer, next, previous, touch } = setup();
    gestures.start(touch([60, 140]));
    gestures.move(touch([20, 180]));
    expect(viewer.scale.value).toBe(2);
    expect(viewer.position.value.x).toBe(60);
    gestures.end(touch([20]));
    gestures.move(touch([310]));
    expect(viewer.position.value.x).toBe(160);
    gestures.end(touch([], 310));
    gestures.start(touch([310]));
    gestures.move(touch([10]));
    gestures.end(touch([], 10));
    expect(viewer.position.value.x).toBe(-140);
    expect(next).not.toHaveBeenCalled();
    expect(previous).not.toHaveBeenCalled();
    expect(viewer.isDragging.value).toBe(false);
  });

  it('never turns the last finger of a pinch at fit scale into navigation', () => {
    const { gestures, viewer, next, touch } = setup();
    gestures.start(touch([0, 300]));
    gestures.move(touch([50, 250]));
    gestures.end(touch([250]));
    gestures.end(touch([], 10));
    expect(viewer.scale.value).toBe(1);
    expect(next).not.toHaveBeenCalled();
  });
});
