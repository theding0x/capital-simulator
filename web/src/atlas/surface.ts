/* Atlas — the Surface. A lush canvas orrery of capital-orbits drifting around
 * the average rate of profit p̄′ as a luminous centre of gravity.
 *
 * Each capital is a celestial body: a ring carrying the three coexisting arcs of
 * its circuit (M money · P production · C′ commodity), with value-dots travelling
 * the circumference — one lap per turnover, lingering in production. All rings share
 * one orbit and one speed (orbit.ts seats them), so they never meet. As capital
 * accumulates the rings grow and the orbit widens.
 *
 * "As it is" adds an outer band to each ring: the profit and rent the capital
 * receives, in proportion to its size, divided by title.
 *
 * The alienation loop: when surplus (Σs) is pumped up from the abode below, gold
 * motes rise from the lower edge and are drawn into the orbits, thickening them.
 *
 * One rAF loop, additive bloom via layered strokes (cheap). Honours reduced-motion.
 * Typed port of the design prototype's surface.js.
 */
import type { ObservatorySnapshot } from "../types";
import { clamp, lerp, formatPence } from "./animation";
import { orbitLayout, orbitPath, wantedRadius } from "./orbit";
import type { FieldBox, OrbitLayout } from "./orbit";
import { titlesOf } from "./titles";

/** The two readings of the surface. */
export type SurfaceView = "appears" | "is";

type FieldCapital = ObservatorySnapshot["capitals"][number];

interface Body {
  id: string;
  cap?: FieldCapital;
  refTotal: number;
  seat: number; // fraction of the orbit, eased toward the layout
  outer: number; // radius of everything drawn for the ring, eased likewise
  dots: number[];
  sx: number; // last-rendered screen centre x (CSS px)
  sy: number; // last-rendered screen centre y (CSS px)
  sr: number; // last-rendered outer radius (CSS px)
}

interface Mote {
  x: number;
  y: number;
  vy: number;
  life: number;
  r: number;
}

const GOLD: [number, number, number] = [200, 162, 64]; // surplus / value / money arc
const GOLD_HI: [number, number, number] = [232, 198, 96];
const RED: [number, number, number] = [192, 57, 43]; // capital / production arc
const LEAD: [number, number, number] = [74, 90, 138]; // necessary / constant / commodity arc
const RED_HI: [number, number, number] = [212, 64, 48];
const BONE: [number, number, number] = [244, 236, 216]; // value-dots
// the titles, in the colours of the cards below (.gr-sw.e, .i, .r)
const ENTERPRISE: [number, number, number] = [143, 116, 214];
const INTEREST: [number, number, number] = [23, 165, 137];
const RENT: [number, number, number] = [207, 102, 80];
const rgba = (c: [number, number, number], a: number): string =>
  `rgba(${c[0]},${c[1]},${c[2]},${a})`;

const ORBIT_PER_SECOND = 0.003; // of the circumference, for every ring alike

/** Thickness of the ring's arcs, as a part of its radius: the share of surplus-value. */
function arcThickness(c: FieldCapital): number {
  return 0.16 + clamp(c.surplus_pence / Math.max(1, c.total_pence), 0, 0.6) * 0.5;
}

/** Width of the outer band, as a part of the ring's radius: the profit and rent received
 *  on each pound of capital. */
function bandThickness(c: FieldCapital): number {
  return clamp(((c.profit_pence + c.rent_pence) / Math.max(1, c.total_pence)) * 1.6, 0, 0.8);
}

/** Radius of all that is drawn for a ring, in either view, as a multiple of its own
 *  radius. Both views use the same, so that switching moves nothing. */
function reach(c: FieldCapital): number {
  const arcs = arcThickness(c);
  return Math.max(1 + arcs * 1.3, 1 + arcs / 2 + bandThickness(c) + 0.18);
}

// paced angle: lap-progress p∈[0,1) → fraction around the circle over arcs
// [fm,fp,fc], lingering in P by `lingerP`× (the dot visibly slows in production).
function pacedFrac(
  p: number,
  fm: number,
  fp: number,
  fc: number,
  lingerP: number
): number {
  const wm = fm,
    wp = fp * lingerP,
    wc = fc;
  const wsum = wm + wp + wc || 1;
  const tm = wm / wsum,
    tp = wp / wsum;
  const aM = fm,
    aP = fm + fp;
  const q = ((p % 1) + 1) % 1;
  if (q < tm) return (q / tm) * aM;
  if (q < tm + tp) return aM + ((q - tm) / tp) * (aP - aM);
  return aP + ((q - tm - tp) / (1 - tm - tp)) * (1 - aP);
}

/** Nearest body whose centre is within `sr + tol` of (mx,my); null if none.
 *  Pure — exported for testing. Uses a circular hit-radius (ignores the
 *  ecliptic squash; the tolerance band is generous). */
export function pickBody(
  bodies: { id: string; sx: number; sy: number; sr: number }[],
  mx: number,
  my: number,
  tol = 6
): string | null {
  let best: string | null = null;
  let bestD = Infinity;
  for (const b of bodies) {
    const dx = mx - b.sx;
    const dy = my - b.sy;
    const d = Math.hypot(dx, dy);
    if (d <= b.sr + tol && d < bestD) {
      bestD = d;
      best = b.id;
    }
  }
  return best;
}

export class AtlasSurface {
  private canvas: HTMLCanvasElement;
  private ctx: CanvasRenderingContext2D;
  private snap: ObservatorySnapshot | null = null;
  private bodies = new Map<string, Body>(); // id → render state
  private motes: Mote[] = []; // rising gold motes (the loop)
  private depth = 0; // 0 surface … 1 abode (recede/parallax)
  private reduced = false;
  private running = true;
  private speed = 1;
  private t = 0; // seconds
  private _raf = 0;
  private _last = 0;
  private _spawnAcc = 0;
  private _surplusPrev = 0;
  private _pulse = 0; // recent Σs growth → mote intensity & ring thickening
  private _dpr = 1;
  private _w = 0;
  private _h = 0;
  private _ro: ResizeObserver | null = null;
  private box: FieldBox | null = null;
  private layout: OrbitLayout | null = null; // where the rings are heading
  private orbit = { cx: 0, cy: 0, a: 0, b: 0 }; // where they are
  private phase = 0; // of the common orbit, 0–1
  private view: SurfaceView = "appears";
  private selectedId: string | null = null;
  private stale = false; // something changed while the run is paused
  private hoveredId: string | null = null;
  private _onMove: ((e: PointerEvent) => void) | null = null;
  private _onLeave: (() => void) | null = null;
  private _onClick: ((e: MouseEvent) => void) | null = null;

  constructor(canvas: HTMLCanvasElement, onSelect: (id: string) => void) {
    this.canvas = canvas;
    this.ctx = canvas.getContext("2d") as CanvasRenderingContext2D;
    this._resize(); // measure once up front; the observer keeps it current
    const at = (e: MouseEvent, tol: number) =>
      pickBody([...this.bodies.values()].filter((b) => b.cap), e.offsetX, e.offsetY, tol);
    const hover = (id: string | null) => {
      if (id !== this.hoveredId) this.stale = true;
      this.hoveredId = id;
      this.canvas.style.cursor = id ? "pointer" : "default";
    };
    this._onMove = (e) => {
      // a finger has no hover, and would leave one behind
      if (e.pointerType !== "touch") hover(at(e, 2));
    };
    this._onLeave = () => hover(null);
    this._onClick = (e) => {
      const id = at(e, 10);
      if (id) onSelect(id);
    };
    this.canvas.addEventListener("pointermove", this._onMove);
    this.canvas.addEventListener("pointerleave", this._onLeave);
    this.canvas.addEventListener("click", this._onClick);
  }

  /** The part of the canvas in which the capitals orbit. */
  setField(box: FieldBox) {
    this.box = box;
    this._arrange(true);
  }
  setView(view: SurfaceView) {
    this.view = view;
    this.stale = true;
  }
  setSelected(id: string | null) {
    this.selectedId = id;
    this.stale = true;
  }
  setReduced(v: boolean) {
    this.reduced = v;
  }
  setDepth(d: number) {
    this.depth = clamp(d, 0, 1);
  }
  setSpeed(v: number) {
    this.speed = v > 0 ? v : 1;
  }

  setSnapshot(snap: ObservatorySnapshot) {
    this.snap = snap;
    // surplus growth → loop pulse
    const s = snap.aggregate.surplus_pence;
    if (this._surplusPrev > 0) {
      const growth = (s - this._surplusPrev) / Math.max(1, this._surplusPrev);
      this._pulse = clamp(this._pulse * 0.6 + growth * 6, 0, 1.4);
    }
    this._surplusPrev = s;

    const present = new Set(snap.capitals.map((c) => c.id));
    this.bodies.forEach((b) => {
      if (!present.has(b.id)) this.bodies.delete(b.id);
    });
    let seated = true;
    snap.capitals.forEach((c) => {
      let b = this.bodies.get(c.id);
      if (!b) {
        seated = false;
        b = {
          id: c.id,
          refTotal: c.total_pence || 1,
          seat: 0,
          outer: 0,
          dots: [0, 1 / 3, 2 / 3],
          sx: 0,
          sy: 0,
          sr: 0,
        };
        this.bodies.set(c.id, b);
      }
      b.cap = c;
    });
    this._arrange(!seated);
    // paint immediately so the orrery is always composed, even where rAF is
    // throttled (hidden tabs / capture contexts); the rAF loop adds motion.
    try {
      this._frame(1 / 60);
    } catch {
      /* canvas not ready yet */
    }
  }

  start() {
    if (this._raf) return;
    // Measure on element resize only — keeps getBoundingClientRect (a forced
    // synchronous layout reflow) out of the per-frame hot path.
    if (typeof ResizeObserver !== "undefined" && !this._ro) {
      this._ro = new ResizeObserver(() => this._resize());
      this._ro.observe(this.canvas);
    }
    this._last = performance.now();
    const loop = (now: number) => {
      const dt = Math.min(0.05, (now - this._last) / 1000);
      this._last = now;
      if (this.running) this._frame(dt);
      else if (this.stale) this._frame(0);
      this._raf = requestAnimationFrame(loop);
    };
    this._raf = requestAnimationFrame(loop);
  }
  stop() {
    cancelAnimationFrame(this._raf);
    this._raf = 0;
    this._ro?.disconnect();
    this._ro = null;
    if (this._onMove) this.canvas.removeEventListener("pointermove", this._onMove);
    if (this._onLeave) this.canvas.removeEventListener("pointerleave", this._onLeave);
    if (this._onClick) this.canvas.removeEventListener("click", this._onClick);
    this._onMove = null;
    this._onLeave = null;
    this._onClick = null;
  }
  setRunning(v: boolean) {
    this.running = v;
  }

  /** Works out the seats anew; `atOnce` puts the rings there without easing. */
  private _arrange(atOnce: boolean) {
    const box = this.box;
    const capitals = this.snap?.capitals;
    if (!box || !capitals?.length) return;
    const growths = capitals.map((c) => c.total_pence / (this.bodies.get(c.id)?.refTotal || 1));
    const wanted = capitals.map((c, i) => wantedRadius(growths[i], box) * reach(c));
    const mean = growths.reduce((n, g) => n + Math.log(Math.max(1, g)), 0) / growths.length;
    this.layout = orbitLayout(wanted, box, Math.min(0.9 + 0.03 * mean, 1));
    if (atOnce) this._ease(1);
    this.stale = true;
  }

  /** Moves the rings the fraction `k` of the way to their seats. */
  private _ease(k: number) {
    const to = this.layout;
    const capitals = this.snap?.capitals;
    if (!to || !capitals || !this.box) return;
    const o = this.orbit;
    o.cx = lerp(o.cx, to.cx, k);
    o.cy = lerp(o.cy, to.cy, k);
    o.a = lerp(o.a, to.a, k);
    o.b = lerp(o.b, to.b, k);
    capitals.forEach((c, i) => {
      const b = this.bodies.get(c.id);
      if (!b || !this.box) return;
      const outer = wantedRadius(c.total_pence / b.refTotal, this.box) * reach(c) * to.scale;
      b.seat = lerp(b.seat, to.seats[i], k);
      b.outer = lerp(b.outer, outer, k);
    });
  }

  private _resize() {
    const dpr = Math.min(2, window.devicePixelRatio || 1);
    const r = this.canvas.getBoundingClientRect();
    const w = Math.max(1, Math.round(r.width * dpr));
    const h = Math.max(1, Math.round(r.height * dpr));
    if (this.canvas.width !== w || this.canvas.height !== h) {
      this.canvas.width = w;
      this.canvas.height = h;
      this.stale = true;
    }
    this._dpr = dpr;
    this._w = r.width;
    this._h = r.height;
  }

  private _frame(dt: number) {
    const ctx = this.ctx,
      W = this._w,
      H = this._h,
      dpr = this._dpr;
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    this.stale = false;
    if (!this.reduced) this.t += dt;
    this._pulse = Math.max(0, this._pulse - dt * 0.35);

    const reduced = this.reduced;
    this._ease(reduced || !this.running ? 1 : 0.08);
    const box = this.box ?? { x: 0, y: 0, w: W, h: H };
    const { a, b: semiMinor } = this.orbit;
    const cx = this.layout ? this.orbit.cx : box.x + box.w / 2;
    const cy = this.layout ? this.orbit.cy : box.y + box.h / 2;
    const across = Math.min(box.w, box.h);

    // ---- ground: warm radial well toward the centre of gravity ----
    ctx.clearRect(0, 0, W, H);
    const depthDim = 1 - this.depth * 0.55;
    const g = ctx.createRadialGradient(cx, cy, 0, cx, cy, Math.max(W, H) * 0.72);
    g.addColorStop(0, `rgba(26,24,18,${0.95 * depthDim})`);
    g.addColorStop(0.32, `rgba(16,16,22,${0.9 * depthDim})`);
    g.addColorStop(1, "rgba(7,8,10,0)");
    ctx.fillStyle = g;
    ctx.fillRect(0, 0, W, H);

    if (!this.snap) return;

    // ---- centre of gravity: luminous gold core (p̄′) ----
    ctx.globalCompositeOperation = "lighter";
    const coreR = across * (0.07 + 0.016 * Math.sin(this.t * 1.3) + this._pulse * 0.03);
    const core = ctx.createRadialGradient(cx, cy, 0, cx, cy, coreR * 6.5);
    const coreA = 0.45 * depthDim; // the rate is read on it
    core.addColorStop(0, rgba(GOLD_HI, 1.0 * coreA));
    core.addColorStop(0.18, rgba(GOLD, 0.6 * coreA));
    core.addColorStop(0.5, rgba([120, 80, 30], 0.28 * coreA));
    core.addColorStop(1, rgba(GOLD, 0));
    ctx.fillStyle = core;
    ctx.beginPath();
    ctx.arc(cx, cy, coreR * 6.5, 0, Math.PI * 2);
    ctx.fill();
    ctx.globalCompositeOperation = "source-over";

    // ---- faint gravitation guide rings ----
    ctx.strokeStyle = rgba(GOLD, 0.05 * depthDim);
    ctx.lineWidth = 1;
    for (const part of [0.6, 0.8, 1]) {
      ctx.beginPath();
      ctx.ellipse(cx, cy, a * part, semiMinor * part, 0, 0, Math.PI * 2);
      ctx.stroke();
    }

    // ---- bodies ----
    const lingerP = 2.4;
    const asItIs = this.view === "is";
    const allCapital = this.snap.capitals.reduce((n, c) => n + c.total_pence, 0);
    const distribution = this.snap.distribution;
    // the orbit waits while a ring is pointed at, so that it can be chosen
    if (!reduced && this.running && this.hoveredId === null) {
      this.phase = (this.phase + ORBIT_PER_SECOND * dt * this.speed) % 1;
    }
    const path = orbitPath(a, semiMinor);
    this.bodies.forEach((b) => {
      const c = b.cap;
      if (!c) return;
      const at = path(b.seat + this.phase);
      const bx = cx + at.x;
      const by = cy + at.y;
      const ringR = b.outer / reach(c);
      b.sx = bx;
      b.sy = by;
      b.sr = b.outer;

      const halted = c.status === "halted";
      const sum = c.money_pence + c.production_pence + c.commodity_pence || 1;
      const fm = c.money_pence / sum,
        fp = c.production_pence / sum,
        fc = c.commodity_pence / sum;

      const sw = ringR * arcThickness(c);
      const isHovered = this.hoveredId === c.id;
      const isSelected = this.selectedId === c.id;
      const pointed = this.hoveredId ?? this.selectedId;
      const hoverDim = pointed === null || isHovered || isSelected ? 1 : this.hoveredId ? 0.35 : 0.6;
      const dim = (halted ? 0.32 : depthDim) * hoverDim;

      // base track
      ctx.lineWidth = sw;
      ctx.lineCap = "butt";
      ctx.strokeStyle = rgba([22, 25, 34], 0.9 * dim);
      ctx.beginPath();
      ctx.arc(bx, by, ringR, 0, Math.PI * 2);
      ctx.stroke();

      if (isHovered || isSelected) {
        ctx.lineWidth = isSelected ? 2 : 1;
        ctx.strokeStyle = rgba(BONE, 0.85 * depthDim);
        ctx.beginPath();
        ctx.arc(bx, by, b.outer - 1, 0, Math.PI * 2);
        ctx.stroke();
      }

      // three arcs (additive bloom = fat translucent + crisp)
      const arcs = [
        { col: GOLD, a0: 0, a1: fm },
        { col: RED, a0: fm, a1: fm + fp },
        { col: LEAD, a0: fm + fp, a1: 1 },
      ];
      const TAU = Math.PI * 2,
        gap = 0.012;
      for (const seg of arcs) {
        const s = -Math.PI / 2 + (seg.a0 + gap) * TAU;
        const e = -Math.PI / 2 + (seg.a1 - gap) * TAU;
        if (e <= s) continue;
        if (!asItIs) {
          // the glow brightens as the mass of surplus-value grows
          ctx.globalCompositeOperation = "lighter";
          ctx.lineWidth = sw * 2.6;
          ctx.strokeStyle = rgba(seg.col, (0.16 + this._pulse * 0.1) * dim);
          ctx.beginPath();
          ctx.arc(bx, by, ringR, s, e);
          ctx.stroke();
          ctx.lineWidth = sw * 1.5;
          ctx.strokeStyle = rgba(seg.col, 0.14 * dim);
          ctx.beginPath();
          ctx.arc(bx, by, ringR, s, e);
          ctx.stroke();
          ctx.globalCompositeOperation = "source-over";
        }
        ctx.lineWidth = sw;
        ctx.strokeStyle = rgba(seg.col, (asItIs ? 0.4 : 0.95) * dim);
        ctx.beginPath();
        ctx.arc(bx, by, ringR, s, e);
        ctx.stroke();
      }

      if (asItIs) {
        const titles = titlesOf(c, distribution, allCapital);
        this._drawTitles(bx, by, ringR, sw, bandThickness(c) * ringR, titles, dim);
      }

      // value-dots travelling the circuit
      const lap = (c.turnover_number > 0 ? c.turnover_number : 1) / 8;
      for (let i = 0; i < b.dots.length; i++) {
        if (!reduced && this.running) b.dots[i] = (b.dots[i] + dt * lap * this.speed) % 1;
        const frac = pacedFrac(b.dots[i], fm, fp, fc, lingerP);
        const a = -Math.PI / 2 + frac * TAU;
        const dx = bx + Math.cos(a) * ringR;
        const dy = by + Math.sin(a) * ringR;
        ctx.globalCompositeOperation = "lighter";
        ctx.fillStyle = rgba(BONE, 0.5 * dim);
        ctx.beginPath();
        ctx.arc(dx, dy, sw * (asItIs ? 0.5 : 0.9), 0, Math.PI * 2);
        ctx.fill();
        ctx.globalCompositeOperation = "source-over";
        ctx.fillStyle = rgba(BONE, 0.95 * dim);
        ctx.beginPath();
        ctx.arc(dx, dy, Math.max(1.6, sw * 0.42), 0, Math.PI * 2);
        ctx.fill();
      }

      if (halted) {
        ctx.fillStyle = rgba([138, 133, 120], 0.5);
        ctx.font = "9px 'IBM Plex Mono', monospace";
        ctx.textAlign = "center";
        ctx.fillText("halted", bx, by + 3);
      }
    });

    // ---- the alienation loop: gold rising from the abode below ----
    const spawnRate = (0.6 + this._pulse * 14) * (reduced ? 0 : 1);
    this._spawnAcc += spawnRate * dt;
    while (this._spawnAcc >= 1) {
      this._spawnAcc -= 1;
      this.motes.push({
        x: cx + (Math.random() - 0.5) * W * 0.7,
        y: H + 8,
        vy: -(40 + Math.random() * 60),
        life: 1,
        r: 1.2 + Math.random() * 1.8,
      });
    }
    ctx.globalCompositeOperation = "lighter";
    for (const m of this.motes) {
      m.y += m.vy * dt;
      // gentle pull toward the centre of gravity
      m.x += (cx - m.x) * 0.4 * dt;
      m.life -= dt * 0.32;
      const a = clamp(m.life, 0, 1) * 0.7 * depthDim;
      ctx.fillStyle = rgba(GOLD_HI, a);
      ctx.beginPath();
      ctx.arc(m.x, m.y, m.r, 0, Math.PI * 2);
      ctx.fill();
    }
    ctx.globalCompositeOperation = "source-over";
    this.motes = this.motes.filter((m) => m.life > 0 && m.y > -20);

    // ---- vignette ----
    const vg = ctx.createRadialGradient(cx, cy, Math.min(W, H) * 0.3, cx, cy, Math.max(W, H) * 0.7);
    vg.addColorStop(0, "rgba(7,8,10,0)");
    vg.addColorStop(1, `rgba(5,5,7,${0.55 + this.depth * 0.3})`);
    ctx.fillStyle = vg;
    ctx.fillRect(0, 0, W, H);

    // ---- the name of the ring pointed at (last, above the field) ----
    const named = this.hoveredId ? this.bodies.get(this.hoveredId) : undefined;
    if (named?.cap) this._drawName(named, named.cap);
  }

  /** The outer band: what the capital receives, clockwise from the top. Where interest
   *  exceeds the profit it fills the profit's place, and a broken rim marks the loss. */
  private _drawTitles(
    x: number,
    y: number,
    ringR: number,
    sw: number,
    width: number,
    titles: ReturnType<typeof titlesOf>,
    dim: number
  ) {
    const ctx = this.ctx;
    const inner = ringR + sw / 2 + ringR * 0.06;
    const band = titles.total > 0 ? Math.max(1.5, width) : 0;
    const loss = titles.enterprise < 0;
    const parts = [
      { col: ENTERPRISE, pence: Math.max(0, titles.enterprise) },
      { col: INTEREST, pence: Math.max(0, loss ? titles.total - titles.rent : titles.interest) },
      { col: RENT, pence: Math.max(0, titles.rent) },
    ].filter((p) => p.pence > 0);
    if (band > 0) {
      const gap = parts.length > 1 ? 0.03 : 0;
      let from = -Math.PI / 2;
      ctx.lineWidth = band;
      for (const p of parts) {
        const to = from + (p.pence / titles.total) * Math.PI * 2;
        if (to - gap > from + gap) {
          ctx.strokeStyle = rgba(p.col, dim);
          ctx.beginPath();
          ctx.arc(x, y, inner + band / 2, from + gap, to - gap);
          ctx.stroke();
        }
        from = to;
      }
    }
    if (titles.enterprise <= -50) {
      ctx.lineWidth = 1.5;
      ctx.strokeStyle = rgba(RED_HI, dim);
      ctx.setLineDash([3, 3]);
      ctx.beginPath();
      ctx.arc(x, y, inner + band + ringR * 0.05, 0, Math.PI * 2);
      ctx.stroke();
      ctx.setLineDash([]);
    }
  }

  private _drawName(b: Body, c: FieldCapital) {
    const ctx = this.ctx;
    const text = `${c.name} · ${formatPence(c.total_pence)}`;
    ctx.font = "12px 'IBM Plex Sans', sans-serif";
    const w = ctx.measureText(text).width + 20;
    const x = clamp(b.sx - w / 2, 6, Math.max(6, this._w - w - 6));
    const above = b.sy - b.sr - 32;
    const y = above > 54 ? above : b.sy + b.sr + 8;
    ctx.fillStyle = "rgba(12,12,16,0.92)";
    ctx.strokeStyle = "rgba(200,162,64,0.35)";
    ctx.lineWidth = 1;
    this._roundRect(x, y, w, 24, 6);
    ctx.fill();
    ctx.stroke();
    ctx.fillStyle = rgba(BONE, 0.95);
    ctx.textAlign = "center";
    ctx.fillText(text, x + w / 2, y + 16);
    ctx.textAlign = "left";
  }

  /** Path a rounded rectangle (caller fills/strokes). */
  private _roundRect(x: number, y: number, w: number, h: number, r: number) {
    const ctx = this.ctx;
    ctx.beginPath();
    ctx.moveTo(x + r, y);
    ctx.arcTo(x + w, y, x + w, y + h, r);
    ctx.arcTo(x + w, y + h, x, y + h, r);
    ctx.arcTo(x, y + h, x, y, r);
    ctx.arcTo(x, y, x + w, y, r);
    ctx.closePath();
  }
}
