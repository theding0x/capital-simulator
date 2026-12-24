// The arithmetic of Vol. II Ch. 21. It mirrors AdvanceExtendedYear in
// services/simulation-engine/internal/reproduction/extended_reproduction.go;
// keep the two in step.

export interface Department {
  c: number;
  v: number;
  s: number;
  total: number;
}

export interface Split {
  deltaC: number;
  deltaV: number;
  consumed: number;
  rateBps: number;
}

export interface ExtendedYear {
  splitI: Split;
  splitII: Split;
  nextI: Department;
  nextII: Department;
  /** I(v + Δv + consumed), and II(c + Δc). */
  offeredByI: number;
  requiredByII: number;
  balanced: boolean;
}

/** a × b ÷ d, rounded half up; 0 unless all three are positive. */
function mulDivHalfUp(a: number, b: number, d: number): number {
  if (a <= 0 || b <= 0 || d <= 0) return 0;
  return Math.floor((a * b + Math.floor(d / 2)) / d);
}

/** Divides new capital in the department's own proportion c ÷ (c + v). */
function splitSurplus(d: Department, reinvested: number): Split {
  const deltaC = mulDivHalfUp(reinvested, d.c, d.c + d.v);
  return {
    deltaC,
    deltaV: reinvested - deltaC,
    consumed: d.s - reinvested,
    rateBps: mulDivHalfUp(reinvested, 10000, d.s),
  };
}

/**
 * What Dept II accumulates, derived from what Dept I needs. Δc is taken in two
 * parts, I(v + consumed) − IIc and ΔvI, and the Δv of each part is rounded half
 * up, as Marx does. Without a need II accumulates nothing; where the need
 * exceeds its surplus-value, all of it.
 */
function deriveSplitII(dI: Department, dII: Department, splitI: Split): Split {
  const first = dI.v + splitI.consumed - dII.c;
  const need = first + splitI.deltaV;
  if (need <= 0 || dII.s <= 0) return splitSurplus(dII, 0);
  const parts = first < 0 ? [need] : [first, splitI.deltaV];
  const deltaV = parts.reduce((sum, part) => sum + mulDivHalfUp(part, dII.v, dII.c), 0);
  if (need + deltaV > dII.s) return splitSurplus(dII, dII.s);
  return {
    deltaC: need,
    deltaV,
    consumed: dII.s - need - deltaV,
    rateBps: mulDivHalfUp(need + deltaV, 10000, dII.s),
  };
}

/** Adds the new capital; the rate of surplus-value stays the same. */
function advance(d: Department, split: Split): Department {
  const c = d.c + split.deltaC;
  const v = d.v + split.deltaV;
  const surplusRateBps = d.v > 0 ? Math.floor((d.s * 10000) / d.v) : 0;
  const s = Math.floor((v * surplusRateBps) / 10000);
  return { c, v, s, total: c + v + s };
}

/** Reckons one year, given the rate of accumulation in Dept I. */
export function advanceExtendedYear(dI: Department, dII: Department, rateIBps: number): ExtendedYear {
  const splitI = splitSurplus(dI, mulDivHalfUp(dI.s, rateIBps, 10000));
  const splitII = deriveSplitII(dI, dII, splitI);
  const offeredByI = dI.v + splitI.deltaV + splitI.consumed;
  const requiredByII = dII.c + splitII.deltaC;
  return {
    splitI,
    splitII,
    nextI: advance(dI, splitI),
    nextII: advance(dII, splitII),
    offeredByI,
    requiredByII,
    balanced: offeredByI === requiredByII,
  };
}
