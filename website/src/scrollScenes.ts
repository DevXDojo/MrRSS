import type { models } from './particleModels';

export type Solid = keyof typeof models | (typeof platforms)[number];
type Shape = Solid | 'wave';
export interface Pose {
  shape: Shape;
  x: number;
  y: number;
  width: number;
  height: number;
  yaw: number;
  pitch: number;
  roll: number;
}
export interface Transition {
  start: Pose;
  end: Pose;
  blend: number;
}

export const heroModels = ['broadcast', 'star', 'modules'] as const;
export const featureModels = ['star', 'translate', 'chat', 'modules', 'globe'] as const;
export const platforms = ['windows', 'darwin', 'linux'] as const;
export function createHeroCycle() {
  let elapsed = 0;
  return (dt: number, enabled: boolean) => {
    elapsed = enabled ? elapsed + dt : 0;
    if (elapsed < 8) return false;
    elapsed = 0;
    return true;
  };
}
export const clamp = (v: number) => Math.max(0, Math.min(1, v));
export function ease(t: number) {
  t = clamp(t);
  return t * t * (3 - 2 * t);
}
export function featurePosition(section: HTMLElement) {
  const { top, height } = section.getBoundingClientRect();
  const range = height - section.firstElementChild!.clientHeight;
  return range > 1 ? clamp(-top / range) * (featureModels.length - 1) : 0;
}

const hold = 0.23;

// Follow scroll continuously, then finish the current shape if the wheel or
// touch gesture stops between chapters. Leave page position under user control.
export function createChapterMotion() {
  let current = 0;
  let previous = 0;
  let idle = 0;
  let settled: number | undefined;
  return (position: number, dt: number) => {
    idle = position === previous ? idle + dt : 0;
    previous = position;
    const nearest = Math.round(position);
    if (idle > 0.12) settled = nearest;
    if (nearest !== settled || Math.abs(position - nearest) < hold) settled = undefined;
    const target = settled ?? position;
    if (Math.abs(current - target) > 1) current = target;
    current += (target - current) * (1 - Math.exp(-dt * 15));
    return current;
  };
}

function pose(shape: Shape, box: DOMRect, scale = 1): Pose {
  return {
    shape,
    x: box.left + box.width / 2,
    y: box.top + box.height / 2,
    width: box.width * scale,
    height: box.height * scale,
    yaw: 0,
    pitch: 0,
    roll: 0,
  };
}

export interface Choice {
  from: Solid;
  to: Solid;
  progress: number;
}

export function readLayout() {
  const anchor = (name: string) =>
    document.querySelector<HTMLElement>('[data-signal="' + name + '"]')!;
  return {
    hero: anchor('hero').getBoundingClientRect(),
    wave: anchor('wave').getBoundingClientRect(),
    feature: anchor('feature').getBoundingClientRect(),
    position: featurePosition(document.getElementById('features')!),
    download: anchor('download').getBoundingClientRect(),
    featureTop: document.getElementById('features')!.getBoundingClientRect().top,
    downloadTop: document.getElementById('download')!.getBoundingClientRect().top,
    height: window.innerHeight,
  };
}

// Interpolate in viewport coordinates so the same points can attach to moving
// elements. All chapter boundaries come from layout, including sticky travel.
export function transition(
  layout: ReturnType<typeof readLayout>,
  time: number,
  hero: Choice,
  platform: Choice,
  yaw: number,
  pitch: number,
  still: boolean,
  selectedFeature: number
): Transition {
  const { height: h, feature, wave, download } = layout;
  const mobile = wave.width <= 680;
  function art(shape: Solid) {
    const p = pose(shape, layout.hero, 0.59);
    const rss = shape === 'broadcast';
    p.x += layout.hero.width * 0.02;
    p.y += layout.hero.height * 0.015;
    p.yaw = yaw + (rss ? 0.32 : 0) + Math.sin(time * 0.66) * 0.135;
    p.pitch = pitch - (rss ? 0.22 : 0) + Math.sin(time * 0.84) * 0.075;
    p.roll = rss ? -0.11 : 0;
    if (shape === 'modules') {
      p.yaw += 0.68;
      p.pitch += 0.53;
    }
    return p;
  }
  function product(shape: Solid) {
    const p = pose(shape, download, 0.7);
    p.yaw = yaw - 0.21 + 0.18 * Math.sin(time * 0.72);
    p.pitch = pitch - 0.08 + 0.09 * Math.cos(time * 0.84);
    return p;
  }
  function chapter(shape: Solid) {
    const p = pose(shape, feature, 0.71);
    p.yaw = shape === 'globe' ? 0.45 * Math.sin(time * 0.42) : Math.sin(time * 0.8) * 0.24;
    if (shape === 'chat') p.yaw -= 0.11;
    p.pitch = -0.13 + 0.16 * Math.sin(time * 0.52);
    p.roll = shape === 'globe' ? 0.22 * Math.sin(time * 0.32) : 0;
    if (shape === 'modules') {
      p.yaw += 0.68;
      p.pitch += 0.61;
    }
    p.yaw += yaw;
    p.pitch += pitch;
    return p;
  }
  const mix = (start: Pose, end: Pose, blend: number) => {
    const t = still ? Math.round(clamp(blend)) : ease(blend);
    return { start, end, blend: t };
  };

  const ribbon = pose('wave', wave);
  const entering = 1 - wave.top / h;
  const leaving = 1 - layout.featureTop / h;
  const finishing = 0.91 - layout.downloadTop / h;
  if (finishing > 0) {
    const blend = finishing / 0.68;
    if (blend >= 1) return mix(product(platform.from), product(platform.to), platform.progress);
    return mix(
      chapter(featureModels[still ? selectedFeature : featureModels.length - 1]),
      product(platform.to),
      blend
    );
  }
  if (leaving > 0.48) {
    const blend = (leaving - 0.48) / 0.47;
    if (blend < 1) return mix(ribbon, chapter(featureModels[still ? selectedFeature : 0]), blend);
    const step = still ? selectedFeature : layout.position;
    const n = Math.min(featureModels.length - 2, Math.floor(step));
    return mix(
      chapter(featureModels[n]),
      chapter(featureModels[n + 1]),
      (step - n - hold) / (1 - 2 * hold)
    );
  }
  const startPoint = mobile ? 0.12 : 0.035;
  if (entering <= startPoint) {
    return mix(art(hero.from), art(hero.to), hero.progress);
  }
  if (entering < 0.52) {
    // Keep the source on screen until the ribbon has unspooled.
    const start = art(hero.to);
    if (!still) start.y += h * (entering - startPoint) * (mobile ? 0.37 : 0.78);
    return mix(start, ribbon, (entering - startPoint) / (0.52 - startPoint));
  }
  return mix(ribbon, ribbon, 1);
}
