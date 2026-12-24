import { clamp } from "./animation";

/* The seats of the capitals on their common orbit. Pure geometry: nothing here
 * draws or keeps state, so the rule that no two rings touch can be checked alone. */

/** A rectangle of the canvas, in CSS pixels. */
export interface FieldBox {
  x: number;
  y: number;
  w: number;
  h: number;
}

export interface OrbitLayout {
  cx: number;
  cy: number;
  a: number; // semi-axes of the ellipse
  b: number;
  scale: number; // of the radii asked for, at most 1
  seats: number[]; // fraction of the ellipse's circumference, one per ring
}

/** Clear space between two rings, and between a ring and the edge of the field. */
export const RING_GAP = 5;
/** Half the space kept free for the label at the centre. */
export const LABEL_HALF = { w: 84, h: 34 };
const MAX_FLATNESS = 1.5; // a ÷ b at most
const STEPS = 180;

/** The point at `fraction` of the circumference, for repeated use on one ellipse. */
export function orbitPath(a: number, b: number): (fraction: number) => { x: number; y: number } {
  const at = (i: number) => {
    const t = (i / STEPS) * Math.PI * 2;
    return { x: a * Math.cos(t), y: b * Math.sin(t) };
  };
  const run = [0];
  let from = at(0);
  for (let i = 1; i <= STEPS; i++) {
    const to = at(i);
    run.push(run[i - 1] + Math.hypot(to.x - from.x, to.y - from.y));
    from = to;
  }
  return (fraction) => {
    const want = (((fraction % 1) + 1) % 1) * run[STEPS];
    let lo = 0;
    let hi = STEPS;
    while (hi - lo > 1) {
      const mid = (lo + hi) >> 1;
      if (run[mid] <= want) lo = mid;
      else hi = mid;
    }
    return at(lo + (want - run[lo]) / (run[hi] - run[lo] || 1));
  };
}

/** Whether, at every phase of the orbit, the rings clear one another and the label. */
function clears(path: ReturnType<typeof orbitPath>, seats: number[], radii: number[]): boolean {
  // The ellipse is symmetric about its centre, so half an orbit covers the whole.
  const phases = 40;
  for (let p = 0; p < phases; p++) {
    const at = seats.map((s) => path(s + p / phases / 2));
    for (let i = 0; i < at.length; i++) {
      const dx = Math.max(0, Math.abs(at[i].x) - LABEL_HALF.w);
      const dy = Math.max(0, Math.abs(at[i].y) - LABEL_HALF.h);
      if (Math.hypot(dx, dy) < radii[i] + 2) return false;
      for (let j = 0; j < i; j++) {
        if (Math.hypot(at[i].x - at[j].x, at[i].y - at[j].y) < radii[i] + radii[j] + RING_GAP) return false;
      }
    }
  }
  return true;
}

/** Seats rings of the outer radii `wanted` on one ellipse inside `box`, in the order
 *  given. Each takes a stretch of the orbit in proportion to its size. As all move at one
 *  speed along it, the stretches never change. Where the rings would touch, all are
 *  scaled down by one factor. `spread` (0–1) is how far the orbit reaches out. */
export function orbitLayout(wanted: number[], box: FieldBox, spread = 1): OrbitLayout {
  const total = wanted.reduce((n, r) => n + r, 0) || 1;
  const largest = Math.max(0, ...wanted);
  let used = 0;
  const seats = wanted.map((r) => {
    const seat = (used + r / 2) / total;
    used += r;
    return seat;
  });

  const axes = (scale: number) => {
    const edge = largest * scale + RING_GAP;
    const a = Math.max(1, (box.w / 2 - edge) * spread);
    const b = Math.max(1, (box.h / 2 - edge) * spread);
    return { a: Math.min(a, b * MAX_FLATNESS), b: Math.min(b, a * MAX_FLATNESS) };
  };
  const fits = (scale: number) => {
    const { a, b } = axes(scale);
    return clears(orbitPath(a, b), seats, wanted.map((r) => r * scale));
  };

  let scale = 1;
  if (!fits(1)) {
    let lo = 0;
    let hi = 1;
    for (let i = 0; i < 12; i++) {
      const mid = (lo + hi) / 2;
      if (fits(mid)) lo = mid;
      else hi = mid;
    }
    scale = lo;
  }
  return { cx: box.x + box.w / 2, cy: box.y + box.h / 2, ...axes(scale), scale, seats };
}

/** The part of the surface left for the orbit: beside the column of text where that
 *  gives more room, otherwise below it. `foot` is the height of the gate. */
export function fieldBox(
  w: number,
  h: number,
  column: { right: number; bottom: number },
  top: number,
  foot: number
): { box: FieldBox; beside: boolean } {
  const floor = h - foot;
  const under = Math.min(column.bottom, h * 0.5);
  const beside = { x: column.right, y: top, w: Math.max(1, w - column.right), h: Math.max(1, floor - top) };
  const below = { x: 0, y: under, w, h: Math.max(1, floor - under) };
  const room = (b: FieldBox) => Math.min(b.w, b.h * MAX_FLATNESS) + Math.min(b.h, b.w * MAX_FLATNESS);
  return room(beside) > room(below) ? { box: beside, beside: true } : { box: below, beside: false };
}

/** Radius a ring asks for, before the layout. It grows with accumulation on a log scale,
 *  so that growth stays visible over some 200 years. */
export function wantedRadius(growth: number, box: FieldBox): number {
  const base = clamp(Math.min(box.w, box.h) * 0.06, 14, 60);
  return base * Math.min(1 + 0.12 * Math.log(Math.max(1, growth)), 1.6);
}
