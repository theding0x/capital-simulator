import { useEffect, useState } from "react";
import { financeApi } from "../../api";
import type {
  PriceFluctuationAnalysisResponse,
  VariableCapitalRevaluationInput,
  VariableCapitalRevaluationResult,
} from "../../types";
import "./Ch06PriceFluctuation.css";

// Rates arrive in basis points (10000 bp = 100%); render as percent.
function pct(bp: number): string {
  return `${(bp / 100).toLocaleString("en-GB", { maximumFractionDigits: 2 })}%`;
}

// Capital magnitudes are LabourMinutes; Marx denominates them in £.
function money(n: number): string {
  return `£${n.toLocaleString("en-GB")}`;
}

// Client-side mirror of the Go profitRateBP: s / (c + v) in basis points,
// rounded half-up like the server's roundHalfUp.
function profitRateBp(s: number, c: number, v: number): number {
  const total = c + v;
  return total > 0 ? Math.floor((s * 10000 + Math.floor(total / 2)) / total) : 0;
}

interface FluctuationPreset {
  label: string;
  note: string;
  fixed: number;
  material: number;
  factor: number;
  v: number;
  s: number;
}

// The seeded fluctuations (#526, R-b8d68d). §I is algebraic — the price of raw
// material moves by d, and s/(c + v) becomes s/((c ± d) + v) — so both start
// from the chapter's only figures, §II's 2,000c + 400v + 600s (p′ = 25%). The
// £800 raw-material share and d = £400 are illustrative.
const PRESETS: FluctuationPreset[] = [
  {
    label: "Raw material rises by d (§I)",
    note: "£1,200 fixed + £800 raw material; d = £400 lifts c to £2,400; p′ falls 25% → 21.43%.",
    fixed: 1200,
    material: 800,
    factor: 150,
    v: 400,
    s: 600,
  },
  {
    label: "Raw material falls by d (§I)",
    note: "£1,200 fixed + £800 raw material; d = £400 drops c to £1,600; p′ rises 25% → 30%.",
    fixed: 1200,
    material: 800,
    factor: 50,
    v: 400,
    s: 600,
  },
];

// §II's two cases of the variable capital, in Marx's own figures: 500 labourers
// producing £1,000 a week, with c = £2,000. The old-outlay figures of the
// depreciation case (625 labourers) extend his reasoning; he gives them only
// for the appreciation case (400 labourers, £400, £1,600).
const REVALUATIONS: { label: string; input: VariableCapitalRevaluationInput }[] = [
  {
    label: "Labour-power depreciates: £500 → £400",
    input: { labourers: 500, constant_capital: 2000, value_product: 1000, original_variable_capital: 500, new_variable_capital: 400 },
  },
  {
    label: "Labour-power appreciates: £400 → £500",
    input: { labourers: 500, constant_capital: 2000, value_product: 1000, original_variable_capital: 400, new_variable_capital: 500 },
  },
];

export function Ch06PriceFluctuation() {
  const [fixed, setFixed] = useState(1200);
  const [material, setMaterial] = useState(800);
  const [factor, setFactor] = useState(150);
  const [v, setV] = useState(400);
  const [s, setS] = useState(600);
  const [revaluations, setRevaluations] = useState<VariableCapitalRevaluationResult[]>([]);

  // §II — the capital tied up in a stock of raw material, released by a fall and
  // absorbed by a rise. The two are one magnitude with opposite sign.
  const [stockMonths, setStockMonths] = useState(3);
  const [stockUnits, setStockUnits] = useState(1000);
  const [oldPrice, setOldPrice] = useState(10);
  const [newPrice, setNewPrice] = useState(7);

  // Only the circulating raw-material component is re-priced; the fixed component
  // and v and s stay put. p' = s / (c + v) before and after the movement.
  const newMaterial = Math.floor((material * factor) / 100);
  const oldC = fixed + material;
  const newC = fixed + newMaterial;
  const oldP = profitRateBp(s, oldC, v);
  const newP = profitRateBp(s, newC, v);
  const kind: "rise" | "fall" = factor > 100 ? "rise" : "fall";

  // §II release (price fall, positive) / tie-up (price rise, negative).
  const released = stockMonths * stockUnits * (oldPrice - newPrice);

  const [result, setResult] = useState<PriceFluctuationAnalysisResponse | null>(null);
  const [recorded, setRecorded] = useState<PriceFluctuationAnalysisResponse[]>([]);
  const [error, setError] = useState<string | null>(null);

  async function refreshRecorded() {
    try {
      setRecorded(await financeApi.listPriceFluctuationAnalyses());
    } catch {
      // the seed list is best-effort; the panel still works without it
    }
  }

  useEffect(() => {
    refreshRecorded();
    Promise.all(REVALUATIONS.map((r) => financeApi.variableCapitalRevaluation(r.input)))
      .then(setRevaluations)
      .catch(() => {});
  }, []);

  function applyPreset(p: FluctuationPreset) {
    setFixed(p.fixed);
    setMaterial(p.material);
    setFactor(p.factor);
    setV(p.v);
    setS(p.s);
  }

  async function record() {
    setError(null);
    try {
      const a = await financeApi.createPriceFluctuationAnalysis({
        fixed,
        original_material: material,
        price_factor: factor,
        variable: v,
        surplus_value: s,
      });
      setResult(a);
      await refreshRecorded();
    } catch (e) {
      setError(String(e));
    }
  }

  return (
    <div className="v3-ch06">
      <section className="v3-ch06-intro">
        <p>
          The rate of profit <strong>p′ = s / (c + v)</strong> moves with the price
          of the raw materials that make up the circulating part of the constant
          capital — though that price-movement adds not a farthing of surplus-value.
          The surplus <strong>s</strong> is wrung from living labour and is
          indifferent to what the cotton cost; but it is <em>measured</em> against
          the whole capital advanced.
        </p>
        <p className="v3-ch06-equation">price of cotton ↑ → c ↑ → p′ ↓</p>
        <p>
          A rise in the price of the raw material swells <strong>c</strong> and the
          rate of profit falls; a fall shrinks <strong>c</strong> and the rate rises.
          The fixed capital is not re-priced by the day's market, so only the
          circulating raw-material component fluctuates.
        </p>
      </section>

      <section className="v3-ch06-calc" aria-label="Price fluctuation in the raw material">
        <h4>Re-price the raw material, watch p′ move</h4>

        <div className="v3-ch06-controls">
          <label className="v3-ch06-control">
            <span>Fixed capital (machinery, buildings) — {money(fixed)}</span>
            <input type="range" min={0} max={3000} step={10} value={fixed}
              onChange={(e) => setFixed(Number(e.target.value))} />
          </label>
          <label className="v3-ch06-control">
            <span>Raw-material capital (circulating) — {money(material)}</span>
            <input type="range" min={0} max={3000} step={10} value={material}
              onChange={(e) => setMaterial(Number(e.target.value))} />
          </label>
          <label className="v3-ch06-control">
            <span>Raw-material price — {factor}% of original ({factor > 100 ? "risen" : factor < 100 ? "fallen" : "unchanged"})</span>
            <input type="range" min={25} max={300} step={5} value={factor}
              onChange={(e) => setFactor(Number(e.target.value))} />
          </label>
          <label className="v3-ch06-control">
            <span>Variable capital v — {money(v)}</span>
            <input type="range" min={0} max={3000} step={10} value={v}
              onChange={(e) => setV(Number(e.target.value))} />
          </label>
          <label className="v3-ch06-control">
            <span>Surplus-value s — {money(s)}</span>
            <input type="range" min={0} max={3000} step={10} value={s}
              onChange={(e) => setS(Number(e.target.value))} />
          </label>
        </div>

        <div className="v3-ch06-readout">
          <div className="v3-ch06-stat">
            <span className="v3-ch06-stat-label">c before → after</span>
            <span className="v3-ch06-stat-value">{money(oldC)} → {money(newC)}</span>
          </div>
          <div className="v3-ch06-stat">
            <span className="v3-ch06-stat-label">Old p′ = s/(c+v)</span>
            <span className="v3-ch06-stat-value">{pct(oldP)}</span>
          </div>
          <div className={`v3-ch06-stat v3-ch06-stat-headline v3-ch06-${kind}`}>
            <span className="v3-ch06-stat-label">New p′ ({kind})</span>
            <span className="v3-ch06-stat-value">{pct(newP)}</span>
          </div>
          <div className="v3-ch06-stat">
            <span className="v3-ch06-stat-label">Movement</span>
            <span className="v3-ch06-stat-value">{newP >= oldP ? "+" : ""}{pct(newP - oldP)}</span>
          </div>
        </div>

        <p className="v3-ch06-calc-note">
          Re-pricing the raw material to <strong>{factor}%</strong> of its original
          level moves the circulating component to <strong>{money(newMaterial)}</strong>,
          so <strong>c</strong> goes from {money(oldC)} to {money(newC)} and the rate
          of profit {newP >= oldP ? "rises" : "falls"} from{" "}
          <strong>{pct(oldP)}</strong> to <strong>{pct(newP)}</strong> — with{" "}
          <strong>s</strong> and <strong>v</strong> untouched.
        </p>

        <button type="button" className="v3-ch06-record" onClick={record}>
          Record this fluctuation
        </button>
      </section>

      <section className="v3-ch06-release" aria-label="Capital release and tie-up">
        <h4>§II — capital released and tied up</h4>
        <p className="v3-ch06-sub-title">
          A stock of raw material ties up capital. When the price falls, the capital
          advanced to hold the stock is <em>released</em>; when it rises, more must
          be <em>tied up</em>. The two are one magnitude with opposite sign.
        </p>
        <div className="v3-ch06-controls">
          <label className="v3-ch06-control">
            <span>Months of stock held — {stockMonths}</span>
            <input type="range" min={1} max={12} step={1} value={stockMonths}
              onChange={(e) => setStockMonths(Number(e.target.value))} />
          </label>
          <label className="v3-ch06-control">
            <span>Units consumed per month — {stockUnits.toLocaleString("en-GB")}</span>
            <input type="range" min={0} max={5000} step={100} value={stockUnits}
              onChange={(e) => setStockUnits(Number(e.target.value))} />
          </label>
          <label className="v3-ch06-control">
            <span>Old price per unit — {money(oldPrice)}</span>
            <input type="range" min={0} max={20} step={1} value={oldPrice}
              onChange={(e) => setOldPrice(Number(e.target.value))} />
          </label>
          <label className="v3-ch06-control">
            <span>New price per unit — {money(newPrice)}</span>
            <input type="range" min={0} max={20} step={1} value={newPrice}
              onChange={(e) => setNewPrice(Number(e.target.value))} />
          </label>
        </div>
        <div className={`v3-ch06-release-card ${released >= 0 ? "v3-ch06-fall" : "v3-ch06-rise"}`}>
          <span className="v3-ch06-stat-label">
            {released >= 0 ? "Capital released (price fell)" : "Capital tied up (price rose)"}
          </span>
          <span className="v3-ch06-stat-value">{money(Math.abs(released))}</span>
        </div>
      </section>

      <section className="v3-ch06-release" aria-label="Variable capital released and tied up">
        <h4>§II — variable capital released and tied up</h4>
        <p className="v3-ch06-sub-title">
          A change in the value of labour-power alters the wage for the same labourers. New
          capital feels only the new rate of surplus-value; capital already engaged also has
          variable capital <em>released</em> (depreciation) or <em>tied up</em> (appreciation).
        </p>
        {revaluations.map((r, i) => (
          <div key={REVALUATIONS[i].label} className={`v3-ch06-release-card ${r.released >= 0 ? "v3-ch06-fall" : "v3-ch06-rise"}`}>
            <span className="v3-ch06-stat-label">{REVALUATIONS[i].label}</span>
            <span className="v3-ch06-stat-value">
              {r.released >= 0 ? "released " : "tied up "}
              {money(Math.abs(r.released))}
            </span>
            <span className="v3-ch06-result-detail">
              s′ {pct(r.old_rate_of_surplus_value_bp)} → {pct(r.new_rate_of_surplus_value_bp)}; p′{" "}
              {pct(r.old_profit_rate_bp)} → {pct(r.new_profit_rate_bp)}. At the old outlay:{" "}
              {r.labourers_at_old_outlay} labourers, {money(r.surplus_value_at_old_outlay)} surplus-value,{" "}
              {money(r.constant_capital_for_labourers)} constant capital set in motion
              {r.kind === "depreciation" ? " (illustrative: Marx gives these only for the appreciation case)." : "."}
            </span>
          </div>
        ))}
      </section>

      <section className="v3-ch06-presets-section" aria-label="Marx's worked fluctuations">
        <h4>Marx's worked fluctuations</h4>
        <div className="v3-ch06-presets">
          {PRESETS.map((p) => (
            <button key={p.label} type="button" className="v3-ch06-preset" onClick={() => applyPreset(p)}
              title={p.note}>
              {p.label}
            </button>
          ))}
        </div>
        {result && (
          <div className="v3-ch06-result">
            <div className="v3-ch06-shift">
              <span className="v3-ch06-shift-old">{pct(result.old_profit_rate)}</span>
              <span className="v3-ch06-shift-arrow">→</span>
              <span className={`v3-ch06-shift-new v3-ch06-${result.kind}`}>{pct(result.new_profit_rate)}</span>
              <span className="v3-ch06-shift-word">p′ ({result.kind})</span>
            </div>
            <p className="v3-ch06-result-detail">
              {money(result.effect.fixed_capital)} fixed + {money(result.effect.original_material_capital)} raw material,
              re-priced to {result.effect.price_factor}%, with {money(result.effect.variable_capital)}v +{" "}
              {money(result.effect.surplus_value)}s.
            </p>
          </div>
        )}
      </section>

      {error && <p className="v3-ch06-error">{error}</p>}

      {recorded.length > 0 && (
        <section className="v3-ch06-recorded" aria-label="Recorded fluctuations">
          <h4>Recorded fluctuations</h4>
          <table className="v3-ch06-table">
            <thead>
              <tr>
                <th>Direction</th>
                <th>fixed</th>
                <th>material</th>
                <th>price</th>
                <th>v</th>
                <th>s</th>
                <th>old p′</th>
                <th>new p′</th>
              </tr>
            </thead>
            <tbody>
              {recorded.map((a) => (
                <tr key={a.id}>
                  <td>{a.kind}</td>
                  <td>{money(a.effect.fixed_capital)}</td>
                  <td>{money(a.effect.original_material_capital)}</td>
                  <td>{a.effect.price_factor}%</td>
                  <td>{money(a.effect.variable_capital)}</td>
                  <td>{money(a.effect.surplus_value)}</td>
                  <td>{pct(a.old_profit_rate)}</td>
                  <td>{pct(a.new_profit_rate)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      )}
    </div>
  );
}
