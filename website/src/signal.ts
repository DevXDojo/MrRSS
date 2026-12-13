import { models, platformLogo } from './particleModels';
import { type Solid, type Pose, type Transition } from './scrollScenes';
const { cos, sin, random, PI } = Math;

// Additive brightness maps to a single colour ramp. Keeping one channel per
// pixel lets even software-rendered browsers run the same point simulation.
function palette() {
  const stops = [
    [0, 0, 0],
    [4, 34, 104],
    [0, 90, 221],
    [0, 123, 255],
    [45, 157, 255],
    [90, 191, 255],
    [166, 224, 255],
    [243, 252, 255],
  ];
  const colors = new Uint32Array(256);
  const bytes = new Uint8ClampedArray(colors.buffer);
  for (let i = 0; i < 256; i++) {
    const n = (i / 256) * (stops.length - 1);
    const j = Math.floor(n);
    for (let k = 0; k < 3; k++)
      bytes[4 * i + k] = stops[j][k] + (n - j) * (stops[j + 1][k] - stops[j][k]);
    bytes[4 * i + 3] = 255;
  }
  return colors;
}

export function createSignal(canvas: HTMLCanvasElement, count: number) {
  const ctx = canvas.getContext('2d', { alpha: false })!;
  const colors = palette();
  const samples = new Float32Array(count * 4);
  const ribbon = new Float32Array(count * 3);
  const solids = new Map<Solid, Float32Array>();
  const logo = (platform: string) =>
    platformLogo(document.querySelector<SVGPathElement>(`[data-platform="${platform}"] path`)!);
  const shapes = {
    ...models,
    windows: logo('windows'),
    darwin: logo('darwin'),
    linux: logo('linux'),
  };
  for (const shape of Object.keys(shapes)) solids.set(shape as Solid, new Float32Array(count * 4));
  const start = new Float32Array(count * 3),
    end = new Float32Array(count * 3);
  for (let i = 0; i < count; i++) {
    const thread = i > count * 0.74;
    const u = random(),
      v = thread ? (i % 26) / 26 : random();
    const offset = i * 4;
    const dust = i < count * 0.22;
    const spread = dust ? 0.016 + 0.45 * random() ** 2 : thread ? 0.0005 : 0.008 * random();
    const gain = (dust ? 0.38 : thread ? 0.65 : 0.92) * (0.24 + 1.8 * random() ** 2);
    for (const [name, target] of solids) {
      const point = shapes[name](u, v);
      for (let k = 0; k < 3; k++) target[offset + k] = point[k] + (random() - 0.5) * spread * 2;
      target[offset + 3] = point[3] * gain;
    }
    samples.set([random() - 0.5, random() - 0.5, random() - 0.5, random() * PI * 2], offset);
    ribbon.set([u, (i % 17) / 16, (dust ? 0.27 : 0.032) * (random() - 0.5)], i * 3);
  }
  let image: ImageData,
    pixels: Uint32Array,
    field: Uint16Array,
    ratio = 1;
  function resize(width: number, height: number) {
    ratio = Math.min(
      1.65,
      Math.max(1, window.devicePixelRatio),
      Math.sqrt(1460000 / (width * height))
    );
    canvas.width = Math.max(1, Math.round(width * ratio));
    canvas.height = Math.max(1, Math.round(height * ratio));
    image = ctx.createImageData(canvas.width, canvas.height);
    pixels = new Uint32Array(image.data.buffer);
    field = new Uint16Array(pixels.length);
  }

  // Seventeen strands share a travelling wave but cross at different depths.
  function wave(p: Pose, time: number, out: Float32Array) {
    for (let j = 0; j < out.length; j += 3) {
      const u = ribbon[j],
        v = ribbon[j + 1];
      const bend = sin(u * 7 + time * 1.25 + v * 2.6);
      const y = 0.33 * bend + 0.16 * sin(14 * u - time + v * 4) + ribbon[j + 2] * 2;
      out[j] = p.x + (u - 0.5) * p.width * 1.07;
      out[j + 1] = p.y + p.height * y;
      out[j + 2] = (j < count * 0.66 ? 18 : 65) * (1 + 0.7 * sin(u * 18 + time * 2 + v * 4));
    }
  }

  function project(p: Pose, time: number, burst: number, out: Float32Array) {
    if (p.shape === 'wave') return wave(p, time, out);

    const data = solids.get(p.shape)!;
    const open = p.shape === 'translate' ? 0.36 * sin(time * 1.25) : 0;
    const spread = p.shape === 'modules' ? 0.036 * sin(time * 1.3) : 0;
    const reply = p.shape === 'chat' ? 0.023 * sin(time * 1.7) : 0;
    const cx = cos(p.pitch),
      sx = sin(p.pitch),
      cy = cos(p.yaw),
      sy = sin(p.yaw);
    const ca = cos(p.roll),
      sa = sin(p.roll);
    const energy = Math.min(555, 135 + (72 * (p.width * ratio) ** 2) / count);
    for (let i = 0, j = 0; i < data.length; i += 4, j += 3) {
      const noise = samples[i + 3];
      const drift = i < count * 0.88 ? 0.012 : 0.0008;
      const movement = burst + drift * sin(time * 1.45 + noise);
      let x = data[i] + movement * samples[i];
      let y = data[i + 1] + movement * samples[i + 1];
      let z = data[i + 2] + movement * samples[i + 2];
      if (open) z += open * x * x * 1.8;
      if (spread) {
        x += Math.sign(data[i]) * spread;
        y += Math.sign(data[i + 1]) * spread;
        z += Math.sign(data[i + 2]) * spread;
      }
      if (reply) y += Math.sign(data[i + 2]) * reply;
      const tx = x * cy + z * sy,
        tz = z * cy - x * sy;
      const ty = y * cx - tz * sx;
      const depth = tz * cx + y * sx;
      const proj = 1 / (1 - depth * 0.51);
      const pulse = Math.max(0, sin(time * 2.25 + (x + y) * 6));
      out[j] = p.x + (tx * ca - ty * sa) * proj * p.width;
      out[j + 1] = p.y - (tx * sa + ty * ca) * proj * p.width;
      out[j + 2] =
        energy * data[i + 3] * (0.66 + 0.26 * sin(noise + time * 2) + 0.49 * pulse ** 8) * proj;
    }
  }

  function render(track: Transition, time: number, burst: number, mouseX: number, mouseY: number) {
    const { start: p, end: q, blend } = track;
    const w = canvas.width;
    const h = canvas.height;
    if (blend < 1) project(p, time, burst, start);
    if (blend > 0) project(q, time, burst, end);
    field.fill(0);
    const mix = blend > 0 && blend < 1;
    const points = blend === 1 ? end : start;
    const reach =
      p.shape === 'wave' || q.shape === 'wave' ? Math.min(w, h) / ratio : p.width * 0.65;
    const curl = sin(PI * blend) * reach;
    const radius = 1 / Math.min(79, (w * 0.12) / ratio) ** 2;
    for (let i = 0, j = 0; j < points.length; j += 3, i += 4) {
      let x = points[j],
        y = points[j + 1],
        power = points[j + 2];
      if (mix) {
        // Different travel times and a transverse sweep keep the cloud
        // continuous through a change of shape, even when scrolling backwards.
        const t = blend + samples[i] * blend * (1 - blend) * 1.86;
        x += (end[j] - x) * t + curl * (samples[i + 1] * 0.09 + sin(ribbon[j] * 7) * 0.125);
        y += (end[j + 1] - y) * t + curl * (samples[i + 2] * 0.18 + cos(ribbon[j] * 7) * 0.125);
        power += (end[j + 2] - power) * t;
      }
      const dx = x - mouseX,
        dy = y - mouseY;
      const hover = Math.max(0, 1 - (dx * dx + dy * dy) * radius);
      const px = (x + dx * hover * 0.56) * ratio;
      const py = (y + dy * hover * 0.56) * ratio;
      if (px < 1 || px >= w - 2 || py < 1 || py >= h - 2) continue;
      power *= 1 + hover;
      const ix = px | 0,
        iy = py | 0,
        index = iy * w + ix;
      const fx = px - ix,
        fy = py - iy;
      field[index] += power * (1 - fx) * (1 - fy);
      field[index + 1] += power * fx * (1 - fy);
      field[index + w] += power * (1 - fx) * fy;
      field[index + w + 1] += power * fx * fy;
    }
    for (let i = w; i < field.length - w; i++) {
      const halo = (field[i - 1] + field[i + 1] + field[i - w] + field[i + w]) >> 4;
      pixels[i] = colors[Math.min(255, field[i] + halo)];
    }
    ctx.putImageData(image, 0, 0);
  }
  return { resize, render };
}
