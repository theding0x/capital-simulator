import { useEffect, useState } from "react";
import { extendedReproductionApi } from "../../api";
import type {
  ExtendedReproductionScheme,
  DepartmentalCapital,
  ExtendedMoneyRequirement,
} from "../../types";
import { advanceExtendedYear, type Department, type Split } from "./extendedReproduction";
import "./Ch21ExtendedReproduction.css";

// Vol. II Ch. 21 — Accumulation and Reproduction on an Extended Scale.
//
// Unlike simple reproduction (Ch. 20), part of the surplus-value is converted
// into additional constant capital (Δc) and variable capital (Δv).
//
// Marx works through two illustrations. In both, Dept I accumulates one half of
// its surplus-value, and new capital is divided in the existing proportion c : v:
//
//   First:   I 4000c + 1000v + 1000s   → 400 Δc + 100 Δv, 500 consumed
//            II 1500c + 750v + 750s    → 100 Δc +  50 Δv, 600 consumed (20%)
//   Second:  I 5000c + 1000v + 1000s   → 417 Δc +  83 Δv, 500 consumed
//            II 1430c + 285v + 285s    → 153 Δc +  31 Δv, 101 consumed (64.6%)
//
// The accumulation of Dept II is not set. It is derived each year from what
// Dept I needs, I(v + Δv + consumed) = II(c + Δc): 1600 = 1600 in year 1 and
// 1760 = 1760 in year 2 of the first illustration.
//
// Which department grows faster is a result of the opening magnitudes: I in the
// first year of the first illustration, II in that of the second. From the
// second year both grow equally, up to rounding.
//
// The seeds store Marx's figures as they stand (not pence × 1000). Advancing a
// year changes the scheme in the backend.

// ── the two illustrations ─────────────────────────────────────────────────────

const ILLUSTRATIONS = [
  { id: "5eed000000000000002101", label: "First illustration" },
  { id: "5eed000000000000002108", label: "Second illustration" },
];

// Used where the backend lists a scheme without its departments. The rate of
// Dept II follows from these figures: 2000 bps in year 1.
const FALLBACK = {
  dI:  { c: 4000, v: 1000, s: 1000, total: 6000 },
  dII: { c: 1500, v: 750,  s: 750,  total: 3000 },
};

// The money-stock that circulates the product as it stands. Illustrative: the
// chapter's schemes give none.
const BASE_MONEY = 500;

// ── helpers ───────────────────────────────────────────────────────────────────

function fmt(n: number): string {
  return Math.round(n).toLocaleString();
}

function bpsToPercent(bps: number): string {
  return (bps / 100).toLocaleString(undefined, { maximumFractionDigits: 1 }) + "%";
}

function signedPercent(bps: number, unit = "%"): string {
  const tenths = Math.round(bps / 10);
  const sign = tenths > 0 ? "+" : tenths < 0 ? "−" : "";
  return `${sign}${(Math.abs(tenths) / 10).toFixed(1)}${unit}`;
}

function schemeLabel(s: ExtendedReproductionScheme): string {
  return ILLUSTRATIONS.find((i) => i.id === s.id)?.label ?? s.period;
}

function department(d: DepartmentalCapital): Department {
  return { c: d.constant_pence, v: d.variable_pence, s: d.surplus_pence, total: d.total_pence };
}

function openingDepartments(s: ExtendedReproductionScheme): { dI: Department; dII: Department } {
  return s.department_i && s.department_ii
    ? { dI: department(s.department_i), dII: department(s.department_ii) }
    : FALLBACK;
}

/** The capital of both departments at the start of each of `count` years. */
function projectYears(scheme: ExtendedReproductionScheme, count: number) {
  let { dI, dII } = openingDepartments(scheme);
  const years = [{ year: scheme.tick_count + 1, dI, dII }];
  while (years.length < count) {
    const next = advanceExtendedYear(dI, dII, scheme.accumulation_rate_i_bps);
    dI = next.nextI;
    dII = next.nextII;
    years.push({ year: scheme.tick_count + 1 + years.length, dI, dII });
  }
  return years;
}

function growthBps(prev: Department, curr: Department): number {
  return prev.total > 0 ? Math.round(((curr.total - prev.total) * 10000) / prev.total) : 0;
}

/** I − II, from the rounded tenths of a percent that the table shows. */
function difference(gI: number, gII: number): number {
  return (Math.round(gI / 10) - Math.round(gII / 10)) * 10;
}

interface SchemeProps {
  scheme: ExtendedReproductionScheme;
}

// ── Switch between the illustrations ──────────────────────────────────────────

interface IllustrationSwitchProps {
  schemes: ExtendedReproductionScheme[];
  selectedId: string;
  onSelect: (id: string) => void;
}

function IllustrationSwitch({ schemes, selectedId, onSelect }: IllustrationSwitchProps) {
  return (
    <div className="ch21-switch" role="group" aria-label="Illustration">
      {schemes.map((s) => (
        <button
          key={s.id}
          type="button"
          aria-pressed={s.id === selectedId}
          onClick={() => onSelect(s.id)}
        >
          {schemeLabel(s)}
        </button>
      ))}
    </div>
  );
}

// ── Widget 1 — The two departments and their accumulation ────────────────────

function DepartmentsTable({ scheme }: SchemeProps) {
  const { dI, dII } = openingDepartments(scheme);
  const year = advanceExtendedYear(dI, dII, scheme.accumulation_rate_i_bps);
  const rows: { name: string; cls: string; d: Department; split: Split; rateBps: number }[] = [
    { name: "I — Means of Production",     cls: "row-dept-i",  d: dI,  split: year.splitI,  rateBps: scheme.accumulation_rate_i_bps },
    { name: "II — Articles of Consumption", cls: "row-dept-ii", d: dII, split: year.splitII, rateBps: year.splitII.rateBps },
  ];

  return (
    <div className="ch21-widget">
      <p className="ch21-section-title">
        {schemeLabel(scheme)}: Year {scheme.tick_count + 1}
      </p>
      <p className="ch21-subtitle">
        Department I accumulates {bpsToPercent(scheme.accumulation_rate_i_bps)} of its surplus-value.
        Department II then has to accumulate {bpsToPercent(year.splitII.rateBps)} of its own to
        take the means of production that Department I offers.
      </p>
      <div className="ch21-table-wrap">
        <table className="ch21-table">
          <thead>
            <tr>
              <th>Department</th>
              <th>c</th>
              <th>v</th>
              <th>s</th>
              <th>Acc.&nbsp;Rate</th>
              <th className="col-delta">Δc</th>
              <th className="col-delta">Δv</th>
              <th className="col-consumed">Consumed</th>
              <th>Total</th>
            </tr>
          </thead>
          <tbody>
            {rows.map(({ name, cls, d, split, rateBps }) => (
              <tr key={name}>
                <td className={cls}>{name}</td>
                <td className="num">{fmt(d.c)}</td>
                <td className="num">{fmt(d.v)}</td>
                <td className="num">{fmt(d.s)}</td>
                <td className="num">{bpsToPercent(rateBps)}</td>
                <td className="num col-delta">{fmt(split.deltaC)}</td>
                <td className="num col-delta">{fmt(split.deltaV)}</td>
                <td className="num col-consumed">{fmt(split.consumed)}</td>
                <td className="num">{fmt(d.total)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <div className={`ch21-balance-badge ${year.balanced ? "balanced" : "imbalanced"}`}>
        <span className="ch21-balance-eq">
          I.v({fmt(dI.v)}) + Δv_I({fmt(year.splitI.deltaV)}) + consumed_I({fmt(year.splitI.consumed)}) = {fmt(year.offeredByI)}
          &nbsp;&nbsp;{year.balanced ? "==" : "≠"}&nbsp;&nbsp;
          II.c({fmt(dII.c)}) + Δc_II({fmt(year.splitII.deltaC)}) = {fmt(year.requiredByII)}
        </span>
        <span className="ch21-balance-verdict">
          {year.balanced ? "✓ Extended reproduction balance holds" : "✗ Balance fails"}
        </span>
      </div>
      <p className="ch21-turnover-note">
        Turnover (Ch. 14):&nbsp;Dept I{" "}
        {((scheme.department_i?.turnover_number_bp ?? 10000) / 10000).toLocaleString(undefined, { maximumFractionDigits: 2 })}× / yr
        &nbsp;·&nbsp;Dept II{" "}
        {((scheme.department_ii?.turnover_number_bp ?? 10000) / 10000).toLocaleString(undefined, { maximumFractionDigits: 2 })}× / yr
      </p>
    </div>
  );
}

// ── Widget 2 — Reinvestment Split ────────────────────────────────────────────

interface ReinvestmentSplitProps extends SchemeProps {
  onTick: (updated: ExtendedReproductionScheme) => void;
}

function SplitRows({ d, split }: { d: Department; split: Split }) {
  return (
    <>
      <div className="ch21-split-row">
        <span className="ch21-split-label">Surplus (s)</span>
        <span className="ch21-split-val">{fmt(d.s)}</span>
      </div>
      <div className="ch21-split-row">
        <span className="ch21-split-label">Δc (added to constant capital)</span>
        <span className="ch21-split-val delta-c">{fmt(split.deltaC)}</span>
      </div>
      <div className="ch21-split-row">
        <span className="ch21-split-label">Δv (added to variable capital)</span>
        <span className="ch21-split-val delta-v">{fmt(split.deltaV)}</span>
      </div>
      <div className="ch21-split-row">
        <span className="ch21-split-label">Consumed (capitalist revenue)</span>
        <span className="ch21-split-val consumed">{fmt(split.consumed)}</span>
      </div>
    </>
  );
}

function ReinvestmentSplitWidget({ scheme, onTick }: ReinvestmentSplitProps) {
  const [rateIBps,  setRateIBps]  = useState(scheme.accumulation_rate_i_bps);
  const [ticking,   setTicking]   = useState(false);
  const [tickError, setTickError] = useState<string | null>(null);

  const { dI, dII } = openingDepartments(scheme);
  const year = advanceExtendedYear(dI, dII, rateIBps);

  let verdict = "";
  if (!year.balanced) {
    verdict = year.offeredByI < year.requiredByII
      ? "Department I offers less than II needs to replace its constant capital, so II accumulates nothing."
      : "Department II accumulates its whole surplus-value and still cannot take all that Department I offers.";
  }

  async function handleTick() {
    setTicking(true);
    setTickError(null);
    try {
      onTick(await extendedReproductionApi.tickScheme(scheme.id));
    } catch {
      setTickError("Could not advance the scheme. Is the backend running?");
    } finally {
      setTicking(false);
    }
  }

  return (
    <div className="ch21-widget">
      <p className="ch21-section-title">How the Surplus-Value Is Divided</p>
      <p className="ch21-subtitle">
        Set the rate of accumulation in Department I. The rate of Department II follows from it.
        II must take the means of production that Department I exchanges for articles of
        consumption, and add variable capital in its own proportion.
        {` Years reckoned in the backend: ${scheme.tick_count}.`}
      </p>
      <div className="ch21-split-grid">
        <div className="ch21-split-card">
          <p className="ch21-split-card-title dept-i">Dept I — Means of Production</p>
          <div className="ch21-split-row">
            <label className="ch21-split-label" htmlFor="ch21-rate-i">Accumulation rate</label>
            <span>
              <input
                id="ch21-rate-i"
                type="range" min={0} max={10000} step={500}
                value={rateIBps}
                aria-valuetext={bpsToPercent(rateIBps)}
                onChange={(e) => setRateIBps(Number(e.target.value))}
                style={{ width: 80 }}
              />
              {" "}{bpsToPercent(rateIBps)}
            </span>
          </div>
          <SplitRows d={dI} split={year.splitI} />
        </div>

        <div className="ch21-split-card">
          <p className="ch21-split-card-title dept-ii">Dept II — Articles of Consumption</p>
          <div className="ch21-split-row">
            <span className="ch21-split-label">Accumulation rate, derived from I</span>
            <span className="ch21-split-val">{bpsToPercent(year.splitII.rateBps)}</span>
          </div>
          <SplitRows d={dII} split={year.splitII} />
        </div>
      </div>
      <div className={`ch21-balance-bar ${year.balanced ? "ok" : "fail"}`}>
        I.v({fmt(dI.v)}) + Δv_I({fmt(year.splitI.deltaV)}) + consumed_I({fmt(year.splitI.consumed)}) = {fmt(year.offeredByI)}
        &nbsp;{year.balanced ? "==" : "≠"}&nbsp;
        II.c({fmt(dII.c)}) + Δc_II({fmt(year.splitII.deltaC)}) = {fmt(year.requiredByII)}
        {year.balanced ? " ✓" : " ✗"}
      </div>
      {verdict && <p className="ch21-note">{verdict}</p>}
      <button
        className="ch21-tick-btn"
        onClick={handleTick}
        disabled={ticking}
      >
        {ticking ? "Advancing…" : "Advance the scheme by one year →"}
      </button>
      <p className="ch21-note">
        Advancing changes the scheme stored in the backend and uses its own rate for Department I,{" "}
        {bpsToPercent(scheme.accumulation_rate_i_bps)}. The slider only previews.
      </p>
      {tickError && <p className="ch21-tick-error" role="alert">{tickError}</p>}
    </div>
  );
}

// ── Widget 3 — 5-Year Growth Table ───────────────────────────────────────────

function GrowthTable({ scheme }: SchemeProps) {
  const years = projectYears(scheme, 5);

  return (
    <div className="ch21-widget">
      <p className="ch21-section-title">Growth of the Two Departments over Five Years</p>
      <p className="ch21-subtitle">
        The product of each department if Department I goes on accumulating{" "}
        {bpsToPercent(scheme.accumulation_rate_i_bps)} of its surplus-value. The last column is
        the growth of I less that of II, in percentage points.
      </p>
      <div className="ch21-table-wrap">
        <table className="ch21-growth-table">
          <thead>
            <tr>
              <th>Year</th>
              <th>Dept I total</th>
              <th>Dept I growth</th>
              <th>Dept II total</th>
              <th>Dept II growth</th>
              <th>Difference, I − II</th>
            </tr>
          </thead>
          <tbody>
            {years.map((y, i) => {
              const prev = years[i - 1];
              const gI  = prev && growthBps(prev.dI,  y.dI);
              const gII = prev && growthBps(prev.dII, y.dII);
              return (
                <tr key={y.year}>
                  <td className="year-col">{y.year}</td>
                  <td className="dept-i-val num">{fmt(y.dI.total)}</td>
                  <td className="dept-i-val num">{gI === undefined ? "—" : signedPercent(gI)}</td>
                  <td className="dept-ii-val num">{fmt(y.dII.total)}</td>
                  <td className="dept-ii-val num">{gII === undefined ? "—" : signedPercent(gII)}</td>
                  <td className="num">
                    {gI === undefined || gII === undefined ? "—" : signedPercent(difference(gI, gII), "")}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
      <p className="ch21-note">
        The difference is a result of the opening magnitudes, not a condition of the scheme. In
        the first year Department I grows faster in Marx's first illustration, and Department II
        in his second. After that both grow equally. Small differences come from rounding to
        whole units.
      </p>
    </div>
  );
}

// ── Widget 4 — Composition of capital ────────────────────────────────────────

function CompositionWidget({ scheme }: SchemeProps) {
  const compositionBps = (d: Department) => (d.v > 0 ? Math.round((d.c * 10000) / d.v) : 0);

  return (
    <div className="ch21-widget">
      <p className="ch21-section-title">Composition of Capital: Constant within the Scheme</p>
      <p className="ch21-subtitle">
        New capital is divided in the existing proportion of each department, so c/v stays the
        same from year to year. Small changes come from rounding to whole units.
      </p>
      <div className="ch21-table-wrap">
        <table className="ch21-comp-table">
          <thead>
            <tr>
              <th>Year</th>
              <th>Dept I c/v (bps)</th>
              <th>Dept II c/v (bps)</th>
              <th>Social capital c/v (bps)</th>
            </tr>
          </thead>
          <tbody>
            {projectYears(scheme, 5).map((y) => {
              const compI  = compositionBps(y.dI);
              const compII = compositionBps(y.dII);
              return (
                <tr key={y.year}>
                  <td className="cycle-col">{y.year}</td>
                  <td className="num">{compI.toLocaleString()}</td>
                  <td className="num">{compII.toLocaleString()}</td>
                  <td className="num">{compositionBps({ c: y.dI.c + y.dII.c, v: y.dI.v + y.dII.v, s: 0, total: 0 }).toLocaleString()}</td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
      <p className="ch21-note">
        10,000 bps is a composition of 1 : 1. A higher figure means more constant capital for
        each unit of variable capital.
      </p>
    </div>
  );
}

// ── Widget 5 — Money Requirement ─────────────────────────────────────────────

interface MoneyRequirementProps extends SchemeProps {
  moneyReq: ExtendedMoneyRequirement | null;
}

function MoneyRequirementWidget({ scheme, moneyReq }: MoneyRequirementProps) {
  const { dI, dII } = openingDepartments(scheme);
  const year = advanceExtendedYear(dI, dII, scheme.accumulation_rate_i_bps);

  // Use backend values when available; otherwise compute locally.
  const product         = dI.total + dII.total;
  const nextProduct     = year.nextI.total + year.nextII.total;
  const baseMoneyPence  = moneyReq?.base_money_pence ?? BASE_MONEY;
  const additionalMoney = moneyReq?.additional_money_pence
    ?? (product > 0 ? Math.round((baseMoneyPence * (nextProduct - product)) / product) : 0);
  const totalMoney      = moneyReq?.total_money_pence ?? baseMoneyPence + additionalMoney;

  return (
    <div className="ch21-widget">
      <p className="ch21-section-title">Money Required to Circulate the Extended Commodity Mass</p>
      <p className="ch21-subtitle">
        Accumulation increases the commodity mass in circulation. The additional money
        comes from the sources identified in Ch. 17: greater economy in the use of
        money, hoards turned into circulation and, when these do not suffice, new
        gold.
        {moneyReq ? " (from backend)" : " (local estimate)"}
      </p>
      <div className="ch21-money-table">
        <div className="ch21-money-row">
          <span className="ch21-money-label">Base money stock (illustrative)</span>
          <span className="ch21-money-val base">{fmt(baseMoneyPence)}</span>
        </div>
        <div className="ch21-money-row">
          <span className="ch21-money-label">Additional money for growing commodity mass</span>
          <span className="ch21-money-val additional">+{fmt(additionalMoney)}</span>
        </div>
        <div className="ch21-money-row">
          <span className="ch21-money-label">Total money required</span>
          <span className="ch21-money-val total">{fmt(totalMoney)}</span>
        </div>
      </div>
      <p className="ch21-note">
        At an unchanged velocity the money-stock grows in the same proportion as
        the product of both departments over the coming year: AdditionalMoney =
        base × (next product − product) ÷ product. Linked to Ch. 17: gold
        production is the only source of new money.
      </p>
    </div>
  );
}

// ── Widget 6 — Vol. III Preview ───────────────────────────────────────────────

function VolIIIPreview() {
  return (
    <div className="ch21-widget">
      <p className="ch21-section-title">Bridge to Volume III: When the Composition Rises</p>
      <div className="ch21-preview-box">
        <p className="ch21-preview-label">From Extended Reproduction to the Rate of Profit</p>
        <p>
          In both illustrations Marx holds the composition of capital constant. Accumulation
          enlarges c and v in the same proportion, and with a constant rate of surplus-value the
          rate of profit s / (c + v) of each department does not change.
        </p>
        <p style={{ marginTop: "0.5rem" }}>
          <strong>Vol. III, Part Three</strong> examines what follows when the composition
          rises. The same rate of surplus-value is then expressed in a falling rate of profit,
          even while the mass of profit grows. This is the{" "}
          <em>law of the tendency of the rate of profit to fall</em>, with its counteracting
          influences.
        </p>
      </div>
    </div>
  );
}

// ── Root export ───────────────────────────────────────────────────────────────

/** The two illustrations if the backend lists them, otherwise its first scheme. */
function pickSchemes(list: ExtendedReproductionScheme[]): ExtendedReproductionScheme[] {
  const known = ILLUSTRATIONS.flatMap(({ id }) => list.find((s) => s.id === id) ?? []);
  return known.length > 0 ? known : list.slice(0, 1);
}

export function Ch21ExtendedReproduction() {
  const [schemes,    setSchemes]    = useState<ExtendedReproductionScheme[]>([]);
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [moneyReq,   setMoneyReq]   = useState<ExtendedMoneyRequirement | null>(null);
  const [loading,    setLoading]    = useState(true);

  useEffect(() => {
    extendedReproductionApi
      .listSchemes()
      .then((list) => setSchemes(pickSchemes(list)))
      .catch(() => null)
      .finally(() => setLoading(false));
  }, []);

  const scheme = schemes.find((s) => s.id === selectedId) ?? schemes[0];
  const schemeId = scheme?.id;
  const tickCount = scheme?.tick_count;

  // The money requirement belongs to one scheme in one year.
  useEffect(() => {
    setMoneyReq(null);
    if (!schemeId) return;
    let current = true;
    extendedReproductionApi
      .getMoneyRequirement(schemeId, BASE_MONEY)
      .then((req) => { if (current) setMoneyReq(req); })
      .catch(() => null);
    return () => { current = false; };
  }, [schemeId, tickCount]);

  function handleTick(updated: ExtendedReproductionScheme) {
    setSchemes((list) => list.map((s) => (s.id === updated.id ? updated : s)));
  }

  if (loading) {
    return (
      <div className="ch21-root">
        <div className="ch21-widget">
          <p className="ch21-loading">Loading…</p>
        </div>
      </div>
    );
  }

  if (!scheme) {
    return (
      <div className="ch21-root">
        <div className="ch21-widget">
          <p className="ch21-section-title">Vol. II Ch. 21 — Extended Reproduction</p>
          <p className="ch21-empty">
            No seed data found. Run the database migrations to populate this panel.
          </p>
        </div>
      </div>
    );
  }

  return (
    <div className="ch21-root">
      {schemes.length > 1 && (
        <IllustrationSwitch schemes={schemes} selectedId={scheme.id} onSelect={setSelectedId} />
      )}
      <DepartmentsTable scheme={scheme} />
      <ReinvestmentSplitWidget key={scheme.id} scheme={scheme} onTick={handleTick} />
      <GrowthTable scheme={scheme} />
      <CompositionWidget scheme={scheme} />
      <MoneyRequirementWidget scheme={scheme} moneyReq={moneyReq} />
      <VolIIIPreview />
    </div>
  );
}
