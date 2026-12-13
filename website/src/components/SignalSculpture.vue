<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue';
import { createSignal } from '../signal';
import {
  createChapterMotion,
  createHeroCycle,
  heroModels,
  platforms,
  readLayout,
  transition,
  type Choice,
} from '../scrollScenes';
import { paused, reducedMotion, selectedFeature, selectedPlatform, t } from '../site';

const props = defineProps<{ scene: number }>();
const emit = defineEmits<{ advance: [] }>();
const cycle = createHeroCycle();
let automatic = false;
let morphSeconds = 0.8;
const canvas = ref<HTMLCanvasElement>();
const chapterMotion = createChapterMotion();
const hero: Choice = { from: heroModels[0], to: heroModels[props.scene], progress: 1 };
const platform: Choice = { from: platforms[0], to: platforms[selectedPlatform.value], progress: 1 };
let signal: ReturnType<typeof createSignal>;
let layout: ReturnType<typeof readLayout>;
let sizeObserver: ResizeObserver;
let frame = 0,
  last = 0,
  time = 0,
  burst = 0;
let pointer: number | null = null;
let startX = 0,
  startY = 0,
  startYaw = 0,
  startPitch = 0;
let yaw = 0,
  pitch = 0,
  turn = 0,
  tilt = 0;
let mouseX = -500,
  mouseY = -500;
let moved = false,
  dirty = true;

function schedule() {
  if (!frame && !document.hidden) frame = requestAnimationFrame(draw);
}

function scroll() {
  dirty = true;
  schedule();
}

function visibility() {
  last = 0;
  cycle(0, false);
  scroll();
}

function draw(now: number) {
  frame = 0;
  const still = reducedMotion.value || paused.value;
  if (dirty) {
    layout = readLayout();
    dirty = false;
  }
  // Use real elapsed time for the slideshow. Only cap the physics step.
  const elapsed = last ? (now - last) / 1000 : 0;
  const dt = Math.min(0.05, elapsed);
  last = now;
  if (!still) time += dt;
  if (pointer === null) {
    const decay = still ? 0 : Math.exp(-dt * 4.5);
    turn *= decay;
    tilt *= decay;
  }
  const smooth = still ? 1 : 1 - Math.exp(-dt * 16);
  yaw += (turn - yaw) * smooth;
  pitch += (tilt - pitch) * smooth;
  if (cycle(elapsed, !still && pointer === null && layout.wave.top >= layout.height * 0.98)) {
    automatic = true;
    emit('advance');
  }
  hero.progress = still ? 1 : Math.min(1, hero.progress + elapsed / morphSeconds);
  platform.progress = still ? 1 : Math.min(1, platform.progress + elapsed * 1.5);
  burst = still ? 0 : burst * Math.exp(-dt * 5);
  const position = chapterMotion(layout.position, dt);
  const step = transition(
    { ...layout, position },
    time,
    hero,
    platform,
    yaw,
    pitch,
    still,
    selectedFeature.value
  );
  signal.render(step, time, burst, mouseX, mouseY);
  if (!still && layout.download.bottom > -100) schedule();
}

function move(e: PointerEvent) {
  if (e.pointerId === pointer) {
    const dx = e.clientX - startX,
      dy = e.clientY - startY;
    moved ||= Math.abs(dx) + Math.abs(dy) > 5;
    turn = startYaw + dx * 0.012;
    tilt = startPitch + dy * 0.012;
  } else if (!reducedMotion.value && !paused.value && e.pointerType !== 'touch') {
    mouseX = e.clientX;
    mouseY = e.clientY;
  } else return;
  schedule();
}
function leave() {
  mouseX = mouseY = -500;
}

function start(e: PointerEvent) {
  if (e.button !== 0 || pointer !== null) return;
  if (!(e.target instanceof Element) || e.target.closest('button,a')) return;
  const surface = e.target.closest(
    '[data-signal="hero"],[data-signal="feature"],[data-signal="download"]'
  );
  if (!surface) return;
  pointer = e.pointerId;
  cycle(0, false);
  surface.setPointerCapture(pointer);
  startX = e.clientX;
  startY = e.clientY;
  startYaw = yaw;
  startPitch = pitch;
  moved = false;
  leave();
}

function release(e: PointerEvent) {
  if (e.pointerId !== pointer) return;
  pointer = null;
  if (!moved && e.type === 'pointerup') burst = 0.64;
  turn = yaw = Math.atan2(Math.sin(yaw), Math.cos(yaw));
  tilt = pitch = Math.atan2(Math.sin(pitch), Math.cos(pitch));
  schedule();
}

watch([reducedMotion, paused], visibility);
watch(
  () => props.scene,
  (i, prev) => {
    cycle(0, false);
    morphSeconds = automatic ? 1.8 : 0.8;
    automatic = false;
    hero.from = heroModels[prev];
    hero.to = heroModels[i];
    hero.progress = 0;
    schedule();
  }
);
watch(selectedPlatform, (i, prev) => {
  platform.from = platforms[prev];
  platform.to = platforms[i];
  platform.progress = 0;
  schedule();
});
watch(
  [reducedMotion, paused, selectedFeature],
  () => {
    leave();
    scroll();
  },
  { flush: 'post' }
);

onMounted(() => {
  const el = canvas.value!;
  signal = createSignal(el, window.innerWidth < 740 ? 24000 : 62000);
  let width = el.clientWidth,
    height = el.clientHeight;
  sizeObserver = new ResizeObserver(() => {
    if (width !== el.clientWidth || height !== el.clientHeight) {
      width = el.clientWidth;
      height = el.clientHeight;
      signal.resize(width, height);
    }
    scroll();
  });
  signal.resize(el.clientWidth, el.clientHeight);
  document.querySelectorAll('main, [data-signal]').forEach((item) => sizeObserver.observe(item));
  sizeObserver.observe(el);
  window.addEventListener('scroll', scroll, { passive: true });
  window.addEventListener('pointerdown', start);
  window.addEventListener('pointerup', release);
  window.addEventListener('pointercancel', release);
  window.addEventListener('lostpointercapture', release);
  window.addEventListener('pointermove', move, { passive: true });
  document.addEventListener('pointerleave', leave);
  document.addEventListener('visibilitychange', visibility);
  schedule();
});
onUnmounted(() => {
  sizeObserver.disconnect();
  cancelAnimationFrame(frame);
  window.removeEventListener('scroll', scroll);
  window.removeEventListener('pointerdown', start);
  window.removeEventListener('pointerup', release);
  window.removeEventListener('pointercancel', release);
  window.removeEventListener('lostpointercapture', release);
  window.removeEventListener('pointermove', move);
  document.removeEventListener('pointerleave', leave);
  document.removeEventListener('visibilitychange', visibility);
});
</script>

<template>
  <div
    class="sculpture"
    data-signal="hero"
    role="img"
    :aria-label="
      t('粒子雕塑，拖动旋转，点击散开', 'Particle sculpture. Drag to spin or click to scatter.')
    "
  />
  <Teleport to="body">
    <canvas ref="canvas" aria-hidden="true" />
  </Teleport>
</template>

<style scoped>
.sculpture {
  width: 100%;
  height: 100%;
  touch-action: pan-y;
  cursor: grab;
  background: radial-gradient(ellipse closest-side, #007bff10, transparent);
}
.sculpture:active {
  cursor: grabbing;
}
canvas {
  position: fixed;
  inset: 0;
  z-index: -1;
  width: 100%;
  height: 100%;
  pointer-events: none;
  mix-blend-mode: screen;
}
</style>
