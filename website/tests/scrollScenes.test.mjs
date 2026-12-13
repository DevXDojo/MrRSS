import test from 'node:test';
import assert from 'node:assert/strict';
import { models } from '../src/particleModels.ts';
import {
  createChapterMotion,
  createHeroCycle,
  featurePosition,
  transition,
} from '../src/scrollScenes.ts';

test('the hero cycles slowly and gives a fresh interval after interaction or pause', () => {
  const advance = createHeroCycle();
  assert.equal(advance(7.9, true), false);
  assert.equal(advance(1, false), false);
  assert.equal(advance(7.9, true), false);
  assert.equal(advance(0.2, true), true);
  assert.equal(advance(0.2, true), false);
});

const box = (top, height = 480) => ({ top, height, left: 100, width: 1200 });
const hero = { from: 'star', to: 'broadcast', progress: 1 };
const platform = { from: 'windows', to: 'darwin', progress: 1 };
const layout = {
  height: 1000,
  hero: box(250),
  wave: box(1000, 200),
  featureTop: 1200,
  feature: box(200),
  position: 0,
  downloadTop: 5080,
  download: box(190),
};
function frame(overrides, still = false, selected = 0) {
  return transition({ ...layout, ...overrides }, 0, hero, platform, 0, 0, still, selected);
}
function shape(scene) {
  assert.ok(scene.blend === 0 || scene.blend === 1);
  return scene.blend === 0 ? scene.start.shape : scene.end.shape;
}

test('the hero opens into the wave and all five chapters work in both directions', () => {
  assert.equal(shape(frame({})), 'broadcast');
  assert.equal(shape(frame({ wave: box(400, 200), featureTop: 600 })), 'wave');
  const chapters = ['star', 'translate', 'chat', 'modules', 'globe'];
  for (const i of [0, 1, 2, 3, 4, 3, 2, 1, 0]) {
    const top = -720 * i;
    const position = featurePosition({
      getBoundingClientRect: () => box(top, 3880),
      firstElementChild: { clientHeight: 1000 },
    });
    assert.equal(shape(frame({ featureTop: top, position, downloadTop: top + 3880 })), chapters[i]);
  }
  assert.equal(shape(frame({ downloadTop: 90 })), 'darwin');
});

test('the particle cloud settles when scrolling stops and can reverse direction', () => {
  const advance = createChapterMotion();
  for (const [position, expected] of [
    [0.52, 'translate'],
    [0.48, 'star'],
    [2.5, 'modules'],
    [2.49, 'chat'],
  ]) {
    for (let i = 0; i < 45; i++) advance(position, 1 / 60);
    assert.equal(shape(frame({ featureTop: 0, position: advance(position, 1 / 60) })), expected);
  }
});

test('paused mode has no sticky travel and honors the selected chapter', () => {
  assert.equal(
    featurePosition({
      getBoundingClientRect: () => box(-300, 800),
      firstElementChild: { clientHeight: 800 },
    }),
    0
  );
  assert.equal(shape(frame({ featureTop: 0 }, true, 3)), 'modules');
  assert.equal(shape(frame({ featureTop: 0 }, true, 4)), 'globe');
});

test('all particle shapes have finite coordinates and nonnegative intensity', () => {
  for (const [name, model] of Object.entries(models)) {
    for (let i = 0; i < 2000; i++) {
      const point = model(i / 2000, (i % 26) / 26);
      assert.ok(point.every(Number.isFinite) && point[3] >= 0, name);
    }
  }
});
