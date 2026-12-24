import { useEffect, useState } from "react";
import type {
  CirculationSpeedImprovement,
  DistanceLagRelation,
  MoneyCapitalAdvanceResult,
  MoneyCapitalChange,
} from "../../types";
import { circulationTimeV2Api } from "../../api";
import "./Ch14TimeOfCirculation.css";

// Vol. II Ch. 14 — The Time of Circulation (refined).
//
// Marx's figures (Ch. 14): a commodity shipped to India takes "say, four
// months"; with the selling time proper zero (made to order, paid on
// delivery), "the return of the money ... requires another four months", so
// eight months pass "before a capital can again function as productive
// capital". The sub-span split of each phase is this simulation's device,
// not Marx's (#526, R-8328ae, R-ee9ff6).
//
// Seed fixtures (00008, corrected by 00018):
//   1850: 120-day selling phase, all transit; 120-day buying phase (money's return), all transit
//   1870: 30-day selling phase on its own turnover, illustrative (00034)
//   DistanceLagRelations / SpeedImprovements: illustrative, not from the text;
//   00025 closes the rates the seeded improvements replaced (#526, R-f03bc3)

function fmtMin(m: number): string {
  const days = m / 1440;
  if (days >= 365) return `${(days / 365).toFixed(1)} yr`;
  if (days >= 1) return `${Math.round(days)} d`;
  return `${m} min`;
}

// ---- IndiaTransitWidget ----------------------------------------------------

const MONTH_MIN = 30 * 1440;

function IndiaTransitWidget() {
  // Marx: "This requires, say, four months." The slider varies the voyage.
  const [months, setMonths] = useState(4);
  const transit = months * MONTH_MIN;
  const total = 2 * transit;
  const pct = (v: number) => `${((v / total) * 100).toFixed(1)}%`;

  return (
    <div className="ch14-slider-wrapper">
      <div className="ch14-era-label">
        <span>Voyage each way: {months} months</span>
      </div>
      <input type="range" className="ch14-slider" min={1} max={8}
        value={months} onChange={(e) => setMonths(Number(e.target.value))} />
      <div className="ch14-bars">
        {[
          { label: "Transit to India (C′—M′)", value: transit, cls: "ch14-bar-comm" },
          { label: "Selling time proper", value: 0, cls: "ch14-bar-search" },
          { label: "Return of the money", value: transit, cls: "ch14-bar-legal" },
        ].map(({ label, value, cls }) => (
          <div className="ch14-bar-group" key={label}>
            <label>{label}</label>
            <div className="ch14-bar-outer">
              <div className={`ch14-bar-inner ${cls}`} style={{ width: pct(value) }} />
            </div>
            <div className="ch14-bar-val">{value === 0 ? "0" : `${value / MONTH_MIN} mo`}</div>
          </div>
        ))}
      </div>
      <div style={{ fontSize: "0.75rem", color: "#64748b" }}>
        Before the capital can again function as productive capital: <strong>{2 * months} months</strong>
      </div>
    </div>
  );
}

// ---- PhaseBreakdownWidget --------------------------------------------------

function PhaseBreakdownWidget() {
  const segs = [
    { label: "Search 5d", minutes: 7200, color: "#f59e0b" },
    { label: "Bargain 5d", minutes: 7200, color: "#3b82f6" },
    { label: "Comm-lag 15d", minutes: 21600, color: "#ef4444" },
    { label: "Legal 5d", minutes: 7200, color: "#10b981" },
  ];
  const total = segs.reduce((s, x) => s + x.minutes, 0);
  return (
    <div>
      <div style={{ fontSize: "0.8rem", color: "#475569", marginBottom: "0.5rem" }}>
        Typical 30-day selling phase sub-span breakdown
      </div>
      <div className="ch14-breakdown">
        {segs.map(({ label, minutes, color }) => (
          <div key={label} className="ch14-seg"
            style={{ flex: minutes, background: color, padding: "0 4px" }}
            title={`${label} — ${fmtMin(minutes)}`}>
            {minutes / total > 0.15 ? label : ""}
          </div>
        ))}
      </div>
      <div style={{ display: "flex", gap: "0.75rem", marginTop: "0.5rem", flexWrap: "wrap" }}>
        {segs.map(({ label, color, minutes }) => (
          <div key={label} style={{ display: "flex", alignItems: "center", gap: "4px", fontSize: "0.72rem" }}>
            <span style={{ width: 10, height: 10, borderRadius: 2, background: color, display: "inline-block" }} />
            {label} ({fmtMin(minutes)})
          </div>
        ))}
      </div>
    </div>
  );
}

// ---- SpeedTimeline ---------------------------------------------------------

const SEED_IMPROVEMENTS: CirculationSpeedImprovement[] = [
  { id: "s1", market_id: "london-manchester", old_lag_minutes_per_km: 10, new_lag_minutes_per_km: 3, reason: "railway", effective_at: "1840-01-01T00:00:00Z", created_at: "" },
  { id: "s2", market_id: "london-bombay", old_lag_minutes_per_km: 90, new_lag_minutes_per_km: 58, reason: "steamship", effective_at: "1845-01-01T00:00:00Z", created_at: "" },
  { id: "s3", market_id: "london-bombay", old_lag_minutes_per_km: 58, new_lag_minutes_per_km: 1, reason: "telegraph", effective_at: "1870-01-01T00:00:00Z", created_at: "" },
  { id: "s4", market_id: "london-manchester", old_lag_minutes_per_km: 3, new_lag_minutes_per_km: 0, reason: "telephone", effective_at: "1876-01-01T00:00:00Z", created_at: "" },
];

const REASON_LABEL: Record<string, string> = {
  railway: "Railway", steamship: "Steamship", telegraph: "Telegraph", telephone: "Telephone", other: "Other",
};

function SpeedTimeline({ items }: { items: CirculationSpeedImprovement[] }) {
  const sorted = [...items].sort(
    (a, b) => new Date(a.effective_at).getTime() - new Date(b.effective_at).getTime()
  );
  return (
    <div className="ch14-timeline">
      {sorted.map((csi) => (
        <div key={csi.id} className="ch14-event">
          <div className="ch14-event-year">
            {new Date(csi.effective_at).getFullYear()} — {REASON_LABEL[csi.reason] ?? csi.reason}
          </div>
          <div className="ch14-event-desc">{csi.market_id.replace("-", " → ")}</div>
          <div className="ch14-event-lag">
            {csi.old_lag_minutes_per_km} min/km → {csi.new_lag_minutes_per_km} min/km
            {" "}(−{csi.old_lag_minutes_per_km - csi.new_lag_minutes_per_km} min/km)
          </div>
        </div>
      ))}
    </div>
  );
}

// ---- PenaltyCalculator -----------------------------------------------------

function PenaltyCalculator() {
  const [ctPct, setCtPct] = useState(50);
  const actual = Math.round(10000 * (1 - ctPct / 100));
  const penalty = Math.max(0, 10000 - actual);
  return (
    <div className="ch14-calc">
      <div className="ch14-calc-input">
        <label>Circulation time as % of the whole turnover: {ctPct}%</label>
        <input type="range" min={0} max={80} value={ctPct}
          onChange={(e) => setCtPct(Number(e.target.value))} />
        <div style={{ fontSize: "0.72rem", color: "#475569" }}>
          Ideal rate: <strong>10 000 bp</strong> (zero CT)<br />
          Actual rate: <strong>{actual} bp</strong>
        </div>
      </div>
      <div className="ch14-penalty-display">
        <div className="ch14-penalty-bp">{penalty.toLocaleString()}</div>
        <div className="ch14-penalty-label">basis-point penalty vs zero-CT ideal</div>
        <div style={{ fontSize: "0.7rem", color: "#64748b", marginTop: "0.5rem" }}>
          Annual rate = production time / turnover time, against the zero-circulation ideal
        </div>
      </div>
    </div>
  );
}

// ---- MoneyCapitalWidget ----------------------------------------------------
//
// Ch. 14: "What must also be considered, and primarily so, is the amount of
// that part of the advanced capital which is always to be available in the
// form of money" (#526, R-87a02c). The daily outlays and intervals below are
// illustrative; the India return of eight months is Marx's.

const PENCE_PER_POUND = 240;

function fmtPounds(pence: number): string {
  return `£${Math.round(pence / PENCE_PER_POUND).toLocaleString()}`;
}

function NumberField({ label, value, onChange, min = 0, max }: {
  label: string; value: number; onChange: (v: number) => void; min?: number; max?: number;
}) {
  return (
    <label className="ch14-field">
      <span>{label}</span>
      <input type="number" min={min} max={max} value={value}
        onChange={(e) => onChange(Math.max(min, Math.floor(Number(e.target.value) || 0)))} />
    </label>
  );
}

function MoneyCapitalWidget() {
  const [wages, setWages] = useState(20);
  const [materials, setMaterials] = useState(100);
  const [wageInterval, setWageInterval] = useState(7);
  const [renewal, setRenewal] = useState(30);
  const [returnDays, setReturnDays] = useState(240);
  const [result, setResult] = useState<MoneyCapitalAdvanceResult | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    circulationTimeV2Api.moneyCapitalAdvance({
      wages_pence_per_day: wages * PENCE_PER_POUND,
      materials_pence_per_day: materials * PENCE_PER_POUND,
      wage_interval_days: wageInterval,
      supply_renewal_days: renewal,
      return_days: returnDays,
    })
      .then((r) => { setResult(r); setError(null); })
      .catch((e: Error) => { setResult(null); setError(e.message); });
  }, [wages, materials, wageInterval, renewal, returnDays]);

  return (
    <div>
      <div className="ch14-fields">
        <NumberField label="Wages (v), £ a day" value={wages} onChange={setWages} />
        <NumberField label="Raw material (c), £ a day" value={materials} onChange={setMaterials} />
        <NumberField label="Wages paid every (days)" value={wageInterval} onChange={setWageInterval} min={1} />
        <NumberField label="Supply renewed every (days)" value={renewal} onChange={setRenewal} min={1} />
        <NumberField label="Money returns after (days)" value={returnDays} onChange={setReturnDays} />
      </div>
      {error && <div className="ch14-error">{error}</div>}
      {result && (
        <table className="ch14-table">
          <tbody>
            <tr><td>Wage fund (v, "continually expended again at short intervals")</td><td>{fmtPounds(result.wage_fund_pence)}</td></tr>
            <tr><td>Raw-material reserve (c, "accumulated for rather long periods")</td><td>{fmtPounds(result.material_reserve_pence)}</td></tr>
            <tr><td><strong>Money-capital always held</strong></td><td><strong>{fmtPounds(result.money_capital_held_pence)}</strong></td></tr>
            <tr><td>Advanced until the money returns</td><td>{fmtPounds(result.advance_against_return_pence)}</td></tr>
            <tr><td><strong>Total advance</strong></td><td><strong>{fmtPounds(result.total_advance_pence)}</strong></td></tr>
          </tbody>
        </table>
      )}
    </div>
  );
}

// ---- SpeedEffectWidget -----------------------------------------------------
//
// A faster route sets money-capital free, a slower one ties it up (#526,
// R-f03bc3). The change counts both legs, out and back, as in Marx's India
// case. All figures are illustrative.

function SpeedEffectWidget() {
  const [oldLag, setOldLag] = useState(20);
  const [newLag, setNewLag] = useState(12);
  const [km, setKm] = useState(9000);
  const [outlay, setOutlay] = useState(100);
  const [result, setResult] = useState<MoneyCapitalChange | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    circulationTimeV2Api.circulationSpeedEffect({
      old_lag_minutes_per_km: oldLag,
      new_lag_minutes_per_km: newLag,
      distance_meters: km * 1000,
      outlay_pence_per_day: outlay * PENCE_PER_POUND,
    })
      .then((r) => { setResult(r); setError(null); })
      .catch((e: Error) => { setResult(null); setError(e.message); });
  }, [oldLag, newLag, km, outlay]);

  const label = result?.kind === "set_free" ? "set free" : result?.kind === "tied_up" ? "tied up" : "unchanged";
  return (
    <div>
      <div className="ch14-fields">
        <NumberField label="Old lag (min/km)" value={oldLag} onChange={setOldLag} />
        <NumberField label="New lag (min/km)" value={newLag} onChange={setNewLag} />
        <NumberField label="Route (km)" value={km} onChange={setKm} />
        <NumberField label="Outlay, £ a day" value={outlay} onChange={setOutlay} />
      </div>
      {error && <div className="ch14-error">{error}</div>}
      {result && (
        <div className="ch14-effect">
          {result.kind === "unchanged" ? (
            <>Circulation time unchanged: no money-capital set free or tied up.</>
          ) : (
            <>
              Circulation time {result.circulation_minutes_change < 0 ? "shortened" : "lengthened"} by{" "}
              {fmtMin(Math.abs(result.circulation_minutes_change))} over both legs: money-capital{" "}
              <strong>{label}</strong> of <strong>{fmtPounds(result.amount_pence)}</strong>.
            </>
          )}
        </div>
      )}
    </div>
  );
}

// ---- DistanceLagTable ------------------------------------------------------

function DistanceLagTable({ rows }: { rows: DistanceLagRelation[] }) {
  if (rows.length === 0) {
    return <div style={{ fontSize: "0.8rem", color: "#64748b" }}>No distance-lag relations recorded yet.</div>;
  }
  return (
    <table className="ch14-table">
      <thead>
        <tr><th>Market</th><th>Distance (km)</th><th>Lag (min/km)</th><th>Max lag</th><th>In force</th></tr>
      </thead>
      <tbody>
        {rows.map((r) => (
          <tr key={r.id}>
            <td>{r.market_id}</td>
            <td>{(r.distance_meters / 1000).toLocaleString()}</td>
            <td>{r.lag_minutes_per_km}</td>
            <td>{fmtMin((r.lag_minutes_per_km * r.distance_meters) / 1000)}</td>
            <td>
              {r.created_at.slice(0, 4)}–{r.superseded_at ? r.superseded_at.slice(0, 4) : "now"}
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

// ---- Main panel ------------------------------------------------------------

export default function Ch14TimeOfCirculation() {
  const [lagRelations, setLagRelations] = useState<DistanceLagRelation[]>([]);
  const [improvements, setImprovements] = useState<CirculationSpeedImprovement[]>(SEED_IMPROVEMENTS);

  useEffect(() => {
    circulationTimeV2Api.listDistanceLagRelations()
      .then((r) => { if (r.items?.length) setLagRelations(r.items); })
      .catch(() => {});
    circulationTimeV2Api.listSpeedImprovements()
      .then((r) => { if (r.items?.length) setImprovements(r.items); })
      .catch(() => {});
  }, []);

  return (
    <div className="ch14-root">
      <div className="ch14-section">
        <h3>§1 — England–India: four months out, four months back</h3>
        <p style={{ fontSize: "0.8rem", color: "#475569", marginBottom: "0.75rem" }}>
          <em>"Suppose a commodity is shipped to India. This requires, say, four months. Let us
          assume that the selling time is equal to zero … The return of the money (no matter in
          what form) requires another four months. Thus it takes altogether eight months before a
          capital can again function as productive capital."</em> During the voyage, capital is
          "fettered in the state of commodity-capital".
        </p>
        <IndiaTransitWidget />
      </div>

      <div className="ch14-section">
        <h3>§2 — 30-day SellingPhase sub-span breakdown</h3>
        <PhaseBreakdownWidget />
      </div>

      <div className="ch14-section">
        <h3>§3 — Speed-improvement timeline</h3>
        <p style={{ fontSize: "0.8rem", color: "#475569", marginBottom: "0.75rem" }}>
          Illustrative figures (not from the text). Marx: improved communication "cuts down absolutely
          the wandering period of the commodities but does not eliminate the relative difference".
        </p>
        <SpeedTimeline items={improvements} />
      </div>

      <div className="ch14-section">
        <h3>§4 — AnnualSurplusPenalty calculator</h3>
        <p style={{ fontSize: "0.8rem", color: "#475569", marginBottom: "0.75rem" }}>
          Drag to see how increasing circulation time penalises the annual rate of surplus-value
          relative to the zero-CT ideal.
        </p>
        <PenaltyCalculator />
      </div>

      <div className="ch14-section">
        <h3>§5 — The money-capital held for M—C</h3>
        <p style={{ fontSize: "0.8rem", color: "#475569", marginBottom: "0.75rem" }}>
          <em>"Of the total capital advanced in a certain business, n times £100 must be available
          in the form of money-capital."</em> The wage money "is just as continually expended again
          at short intervals"; the money for raw material "must be accumulated for rather long
          periods, as a reserve fund for either buying or paying". The daily outlays are
          illustrative; the eight-month India return is Marx's. Adding the money held to the
          outlay advanced over the return time is this simulation's construction, not a formula
          Marx gives.
        </p>
        <MoneyCapitalWidget />
      </div>

      <div className="ch14-section">
        <h3>§6 — Money-capital set free or tied up by a change in speed</h3>
        <p style={{ fontSize: "0.8rem", color: "#475569", marginBottom: "0.75rem" }}>
          A recorded speed improvement now replaces the market's lag rate from its date; the old
          rate is kept for earlier phases. Illustrative figures.
        </p>
        <SpeedEffectWidget />
      </div>

      <div className="ch14-section">
        <h3>Distance-lag relations</h3>
        <DistanceLagTable rows={lagRelations} />
      </div>
    </div>
  );
}
