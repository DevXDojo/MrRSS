// A point on the surface, followed by its light intensity.
export type Point = [number, number, number, number];
const { cos, sin, PI, pow, random } = Math;
const tau = 2 * PI;

function ball(u: number, v: number, x: number, y: number, r: number): Point {
  const t = Math.acos(2 * u - 1);
  const a = tau * v;
  return [
    x + r * cos(a) * sin(t),
    y + r * cos(t),
    r * sin(a) * sin(t),
    0.38 + 0.6 * pow(1 - sin(t) * Math.abs(sin(a)), 2) + 0.3 * u,
  ];
}

// A tube along a quarter circle, with a hemisphere on each end.
function broadcast(u: number, v: number): Point {
  if (u < 0.1) return ball(u / 0.1, v, -0.36, -0.36, 0.119);
  const outer = u >= 0.44;
  const radius = outer ? 0.8 : 0.427;
  const length = (outer ? (u - 0.44) / 0.56 : (u - 0.1) / 0.34) * ((radius * PI) / 2 + 0.18) - 0.09;
  const a = Math.max(0, Math.min(PI / 2, length / radius));
  const end = length - a * radius;
  const b = v * tau + a * 0.75;
  const r = Math.sqrt(Math.max(0, 0.09 ** 2 - end ** 2));
  const side = radius + r * cos(b);
  const rim = pow(1 - (Math.abs(sin(b)) * r) / 0.09, 3);
  return [
    -0.38 + side * cos(a) - end * sin(a),
    -0.38 + side * sin(a) + end * cos(a),
    r * sin(b),
    0.26 + 0.71 * rim + 0.55 * pow(0.5 + 0.5 * cos(3 * b - a * 2), 3),
  ];
}

function star(u: number, v: number): Point {
  const small = u > 0.82;
  const a = (small ? (u - 0.82) / 0.18 : u / 0.82) * tau;
  const b = v * tau;
  const t = 0.64 + 0.36 * cos(b);
  const r = (small ? 0.185 : 0.51) * t;
  return [
    r * pow(cos(a), 3) + (small ? 0.316 : -0.07),
    r * pow(sin(a), 3) + (small ? 0.32 : -0.06),
    r * 0.29 * sin(b),
    0.13 + 0.49 * t * t,
  ];
}

// Latitude bands turn independently of the two crossing satellite orbits.
function globe(u: number, v: number): Point {
  const a = tau * v;
  if (u < 0.23) {
    const angle = u < 0.115 ? 0.52 : -0.52;
    const r = 0.57 + 0.014 * sin(u * 680);
    return [
      r * cos(a),
      r * sin(a) * sin(angle),
      r * sin(a) * cos(angle),
      0.35 + pow(0.5 + 0.5 * cos(a * 6), 6),
    ];
  }
  const s = (u - 0.23) / 0.77;
  const latitude = Math.acos((2 * (Math.floor(s * 46) + 0.5)) / 46 - 1);
  const r = 0.414;
  const t = latitude + 0.003 * sin(a * 9);
  return [
    r * cos(a) * sin(t),
    r * cos(t),
    r * sin(a) * sin(t),
    0.2 + 0.52 * pow(sin(3 * a + latitude * 2), 4),
  ];
}

// Sample a cylindrical stroke between two points in the local xy plane.
type Segment = [number, number, number, number];
function stroke(u: number, v: number, lines: Segment[], radius: number): Point {
  const t = u * lines.length;
  const [x, y, bx, by] = lines[Math.floor(t)];
  const dx = bx - x,
    dy = by - y;
  const k = (cos(tau * v) * radius) / Math.hypot(dx, dy);
  return [
    x + dx * (t % 1) - dy * k,
    y + dy * (t % 1) + dx * k,
    radius * sin(tau * v),
    0.48 + 0.44 * cos(tau * v) ** 4,
  ];
}

const latin: Segment[] = [
  [-0.14, -0.16, 0, 0.17],
  [0, 0.17, 0.14, -0.16],
  [-0.092, -0.055, 0.092, -0.055],
];
const han: Segment[] = [
  [0, 0.18, 0.02, 0.132],
  [-0.16, 0.088, 0.16, 0.088],
  [-0.092, 0.087, -0.035, -0.031],
  [-0.035, -0.031, 0.05, -0.111],
  [0.05, -0.111, 0.16, -0.155],
  [0.1, 0.088, 0.044, -0.026],
  [0.044, -0.026, -0.03, -0.105],
  [-0.03, -0.105, -0.16, -0.16],
];

// Each leaf has a curved spine, a rolled fore edge and three visible sheets.
// Both scripts follow the page surface instead of sitting on a flat billboard.
function translate(u: number, v: number): Point {
  const side = u < 0.5 ? -1 : 1;
  const s = (u * 2) % 1;
  let x: number, y: number, z: number, light: number;
  if (s < 0.34) {
    [x, y, z, light] = stroke(s / 0.34, v, side < 0 ? latin : han, 0.023);
    x += side * 0.288;
    z += 0.026;
    light *= 1.45;
  } else if (s < 0.68) {
    const edge = ((s - 0.34) / 0.34) * 4;
    const k = edge % 1;
    x = side * (0.01 + 0.53 * (edge < 2 ? k : edge < 3 ? 0 : 1));
    y = 0.65 * (edge < 2 ? (edge < 1 ? -0.5 : 0.5) : k - 0.5);
    const layer = v < 0.56 ? 0 : v < 0.8 ? 1 : 2;
    y -= layer * 0.023;
    z = -layer * 0.024;
    light = layer === 0 ? 0.78 : 0.34;
  } else {
    x = side * (0.01 + (0.53 * (s - 0.68)) / 0.32);
    y = 0.65 * (v - 0.5);
    z = -0.01 * random();
    light = 0.16 + 0.21 * pow(0.5 + 0.5 * cos(x * 21 + y * 5), 3);
  }
  const k = Math.abs(x) / 0.54;
  const bend = sin(k * PI);
  return [
    x,
    y + 0.082 * bend - 0.035 + side * 0.04,
    z + 0.09 - 0.19 * k - 0.066 * bend + 0.042 * y * side,
    light,
  ];
}

// Two independent speech shells. Each tail is pulled out of its own curved
// perimeter. The near shell carries a star, the rear one three typing lights.
function chat(u: number, v: number): Point {
  const near = u > 0.57;
  const t = near ? (u - 0.57) / 0.43 : u / 0.57;
  const side = near ? 1 : -1;
  const cx = near ? 0.19 : -0.144,
    cy = near ? -0.176 : 0.15;
  const depth = near ? 0.11 : -0.105;
  if (t < 0.23) {
    if (near) {
      const a = (t / 0.23) * tau;
      const r = 0.118 * (0.6 + 0.4 * cos(v * tau));
      return [
        cx + r * cos(a) ** 3,
        cy + r * sin(a) ** 3,
        depth + 0.062 + 0.024 * sin(v * tau),
        0.84,
      ];
    }
    const k = (t / 0.23) * 3;
    const p = ball(k % 1, v, cx + (Math.floor(k) - 1) * 0.143, cy, 0.04);
    p[2] += depth + 0.066;
    return p;
  }
  const rim = t < 0.7;
  const a = tau * (rim ? (t - 0.23) / 0.47 : (t - 0.7) / 0.3);
  const b = tau * v;
  const r = rim ? 1 + 0.081 * cos(b) : Math.sqrt(v);
  const nx = cos(a),
    ny = sin(a);
  const tail = pow(Math.max(0, -0.85 * ny + 0.526 * side * nx), 48);
  const w = near ? 0.263 : 0.343,
    h = near ? 0.218 : 0.253;
  const x = w * (nx * r + side * 0.26 * tail * r);
  const y = h * (ny * r - 0.46 * tail * r);
  const z = rim ? 0.026 * sin(b) : 0.05 * (1 - r * r);
  const light = rim
    ? 0.29 + 0.58 * cos(b) ** 4 + 0.3 * pow(0.5 + 0.5 * cos(a * 5), 4)
    : 0.1 + 0.17 * r ** 3;
  return [cx + x, cy + y, depth + z + side * x * 0.15, light];
}

// Eight independent rounded blocks with open channels between them.
function modules(u: number, v: number): Point {
  const index = Math.floor(u * 8);
  const f = (u * 8 - index) * 6;
  const axis = Math.floor(f / 2);
  const coord = [0, 0, 0];
  coord[axis] = Math.floor(f) % 2 === 0 ? 1 : -1;
  coord[(axis + 1) % 3] = 2 * (f % 1) - 1;
  coord[(axis + 2) % 3] = 2 * v - 1;
  const core = coord.map((n) => Math.max(-0.72, Math.min(0.72, n)));
  const d = coord.map((n, i) => n - core[i]);
  const length = Math.hypot(...d);
  const out = core.map(
    (n, i) => ((index >> i) & 1 ? 1 : -1) * 0.18 + 0.132 * (n + (0.28 * d[i]) / length)
  );
  const edge = (length - 0.28) / 0.115;
  const light =
    0.2 +
    0.13 * (axis === 1 ? 1 : 0) +
    0.98 * edge +
    0.26 * pow(0.5 + 0.5 * cos((out[1] + out[0]) * 16), 6);
  return [out[0], out[1], out[2], light];
}

export const models = { broadcast, star, translate, chat, modules, globe };

// Use the same outlines as the platform picker. Sample the edges separately
// to keep the inner contours of small features such as the penguin legible.
export function platformLogo(path: SVGPathElement) {
  const { x, y, width, height } = path.getBBox();
  const size = 320;
  const canvas = document.createElement('canvas');
  canvas.width = canvas.height = size;
  const ctx = canvas.getContext('2d')!;
  const scale = (size - 8) / Math.max(width, height);
  ctx.translate(size / 2, size / 2);
  ctx.scale(scale, scale);
  ctx.translate(-x - width / 2, -y - height / 2);
  ctx.fill(new Path2D(path.getAttribute('d')!));
  const mask = ctx.getImageData(0, 0, size, size).data;
  const face: number[] = [],
    rim: number[] = [];
  for (let i = 0; i < size * size; i++) {
    if (mask[i * 4 + 3] < 128) continue;
    face.push(i);
    if ([1, -1, size, -size].some((step) => mask[(i + step) * 4 + 3] < 128)) rim.push(i);
  }
  const gain = 0.26 + face.length / (size * size);
  return (u: number, v: number): Point => {
    const edge = u < 0.27;
    const set = edge ? rim : face;
    const p = set[Math.floor(set.length * (edge ? u / 0.27 : (u - 0.27) / 0.73))];
    const px = ((p % size) + random()) / size - 0.5;
    const py = 0.5 - (Math.floor(p / size) + random()) / size;
    const z = edge ? (v - 0.5) * 0.092 : (v < 0.68 ? 1 : -1) * 0.046;
    const glint = pow(0.5 + 0.5 * cos(12 * px + 8 * py), 5);
    return [px, py, z, gain * (edge ? 0.75 + 0.46 * cos(tau * v) ** 4 : 0.45 + glint * 0.72)];
  };
}
