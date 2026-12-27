import { useEffect, useState } from "react";
import { financeApi } from "../../api";
import type {
  ContradictionKind,
  CrisisResponse,
  CrisisSignalKind,
  InternalContradictionResponse,
  PartIIISummaryResponse,
} from "../../types";
import "./Ch15InternalContradictions.css";

const BASIS_POINTS = 10000;
const MAX_PERIODS = 500; // bounds the rows the concentration table draws

// whole reads a typed magnitude as a non-negative integer no greater than max,
// as the Go value object takes it.
function whole(value: string, max = Number.MAX_SAFE_INTEGER): number {
  return Math.min(max, Math.max(0, Math.trunc(Number(value) || 0)));
}

function pct(bp: number): string {
  return `${(bp / 100).toLocaleString("en-GB", { maximumFractionDigits: 2 })}%`;
}

function num(n: number): string {
  return n.toLocaleString("en-GB");
}

interface KindMeta {
  kind: ContradictionKind;
  section: string;
  label: string;
  description: string;
}

const SIGNAL_LABELS: Record<CrisisSignalKind, string> = {
  "": "stated writedown",
  realisation_failure: "unsold commodities",
  relative_overaccumulation: "relative over-accumulation",
  absolute_overaccumulation: "absolute over-accumulation",
};

// The four faces of the law's internal contradiction, §I–§IV, in Marx's order.
const KINDS: KindMeta[] = [
  {
    kind: "falling_rate_rising_mass",
    section: "§I",
    label: "Falling rate, rising mass",
    description:
      "The falling rate and the rising mass of profit are two sides of the same movement: both express the tendential fall in the rate of profit.",
  },
  {
    kind: "overproduction_underconsumption",
    section: "§II",
    label: "Over-production / under-consumption",
    description:
      "Rising productivity expands the mass of commodities beyond the limits of consumption, producing periodic crises of over-production.",
  },
  {
    kind: "overaccumulation_relative_overpopulation",
    section: "§III",
    label: "Over-accumulation / relative over-population",
    description:
      "Excess capital cannot be deployed at the average rate of profit; the surplus population grows as the organic composition rises.",
  },
  {
    kind: "concentration_centralisation",
    section: "§IV",
    label: "Concentration & centralisation",
    description:
      "The fall in the rate of profit accelerates the concentration and centralisation of capital: small capitals are squeezed out and swallowed by large ones.",
  },
];

// profitRateAfterWritedown mirrors tendency.profitRateAfterWritedown
// (round-half-up): w percent is written off c alone, so p′ = s/((1−w)c + v).
// Returns null when no capital is advanced.
function profitRateAfterWritedown(w: number, c: number, v: number, s: number): number | null {
  const denom = (100 - w) * c + 100 * v;
  if (denom <= 0) return null;
  return Math.floor((100 * s * BASIS_POINTS) / denom + 0.5);
}

// concentrationPath mirrors tendency.CapitalConcentration.Path / FinalC:
// each period the capital adds its profit p′·C less the revenue consumed, both
// truncated. Row 0 is the initial capital, before any profit.
interface ConcentrationStep {
  capital: number;
  profit: number;
  revenue: number;
}

function concentrationPath(
  initialC: number,
  profitRate: number,
  revenueShare: number,
  periods: number,
): ConcentrationStep[] {
  const path: ConcentrationStep[] = [{ capital: initialC, profit: 0, revenue: 0 }];
  let capital = initialC;
  for (let i = 0; i < periods; i++) {
    const profit = Math.floor((capital * profitRate) / BASIS_POINTS);
    const accumulated = Math.floor((profit * (BASIS_POINTS - revenueShare)) / BASIS_POINTS);
    capital += accumulated;
    path.push({ capital, profit, revenue: profit - accumulated });
  }
  return path;
}

export function Ch15InternalContradictions() {
  // §I–§IV taxonomy + persisted contradictions.
  const [contradictions, setContradictions] = useState<InternalContradictionResponse[]>([]);
  const [contradictionError, setContradictionError] = useState<string | null>(null);

  // §II/§III crisis events.
  const [writedown, setWritedown] = useState(30);
  const [crisisC, setCrisisC] = useState(80);
  const [crisisV, setCrisisV] = useState(20);
  const [crisisS, setCrisisS] = useState(10);
  // Derive the writedown from the contradiction figures (default: §III's
  // capital of 1,000 increased to 1,500 and yielding no more).
  const [derive, setDerive] = useState(false);
  const [commodityValue, setCommodityValue] = useState(0);
  const [realisableValue, setRealisableValue] = useState(0);
  const [excessCapital, setExcessCapital] = useState(500);
  const [avgRate, setAvgRate] = useState(1000);
  // Kept as text so a leading minus can be typed: the rate on the excess may be negative.
  const [excessRate, setExcessRate] = useState("0");
  const [crises, setCrises] = useState<CrisisResponse[]>([]);
  const [crisisError, setCrisisError] = useState<string | null>(null);

  // §IV concentration calculator (client-side; value object not persisted).
  const [initialC, setInitialC] = useState(1_000_000);
  const [concProfitRate, setConcProfitRate] = useState(2000);
  const [revenueShare, setRevenueShare] = useState(5000);
  const [periods, setPeriods] = useState(3);

  // §IV centralisation calculator (client-side).
  const [absorbedCapitals, setAbsorbedCapitals] = useState(10);
  const [absorbedSize, setAbsorbedSize] = useState(100_000);

  // Part III summary.
  const [summary, setSummary] = useState<PartIIISummaryResponse | null>(null);

  async function refreshCrises() {
    const items = await financeApi.listCrises();
    setCrises(items);
  }

  async function refreshSummary() {
    const s = await financeApi.getPartIIISummary();
    setSummary(s);
  }

  useEffect(() => {
    refreshCrises().catch(() => {});
    refreshSummary().catch(() => {});
  }, []);

  async function recordContradiction(kind: ContradictionKind) {
    setContradictionError(null);
    try {
      const c = await financeApi.createContradiction({ kind });
      setContradictions((prev) => [c, ...prev]);
      await refreshSummary();
    } catch (e) {
      setContradictionError(String(e));
    }
  }

  async function recordCrisis() {
    setCrisisError(null);
    try {
      await financeApi.createCrisis({
        ...(derive
          ? {
              overproduction: { excess_commodity_value: commodityValue, realisable_value: realisableValue },
              overaccumulation: {
                excess_capital: excessCapital,
                average_profit_rate: avgRate,
                actual_profit_rate: Math.trunc(Number(excessRate) || 0),
              },
            }
          : { constant_capital_writedown: writedown }),
        constant_capital: crisisC,
        variable_capital: crisisV,
        surplus_value: crisisS,
      });
      await refreshCrises();
      await refreshSummary();
    } catch (e) {
      setCrisisError(String(e));
    }
  }

  const previewPre = profitRateAfterWritedown(0, crisisC, crisisV, crisisS);
  const previewPost = profitRateAfterWritedown(writedown, crisisC, crisisV, crisisS);
  const path = concentrationPath(initialC, concProfitRate, revenueShare, periods);
  const finalC = path[path.length - 1].capital;
  const resultingCapital = absorbedCapitals * absorbedSize;

  return (
    <div className="v3-ch15">
      <section className="v3-ch15-intro">
        <p>
          The law of the falling rate of profit is no smooth curve — it is a{" "}
          <strong>contradiction in motion</strong>. The same rising composition
          that lowers the rate also swells the mass of profit (§I), floods the
          market with commodities that cannot be realised (§II), piles up capital
          that finds no profitable employment (§III), and drives the{" "}
          <strong>concentration and centralisation</strong> of capital into ever
          fewer hands (§IV). The contradiction is resolved only violently, in{" "}
          <strong>crisis</strong>: a mass devaluation of capital that, by writing
          down <code>c</code>, momentarily restores the rate of profit and clears
          the ground for a fresh cycle of accumulation.
        </p>
      </section>

      <section className="v3-ch15-section" aria-label="Contradiction taxonomy">
        <h4>The four internal contradictions (§I–§IV)</h4>
        <p className="v3-ch15-subintro">
          Each is a <strong>coexistent</strong> pairing — not a sequence of
          causes, but one tendency seen from four sides. Record any face below to
          add it to the Part III ledger.
        </p>
        <ul className="v3-ch15-kinds">
          {KINDS.map((k) => (
            <li key={k.kind} className="v3-ch15-kind">
              <div className="v3-ch15-kind-text">
                <span className="v3-ch15-kind-label">
                  <span className="v3-ch15-kind-section">{k.section} </span>
                  {k.label}
                  <span className="v3-ch15-kind-coexist"> · coexistent</span>
                </span>
                <span className="v3-ch15-kind-desc">{k.description}</span>
              </div>
              <button
                type="button"
                className="v3-ch15-btn"
                onClick={() => recordContradiction(k.kind)}
              >
                Record
              </button>
            </li>
          ))}
        </ul>
        {contradictionError && <p className="v3-ch15-error">{contradictionError}</p>}
        {contradictions.length > 0 && (
          <ul className="v3-ch15-recorded">
            {contradictions.map((c) => (
              <li key={c.id}>
                <span className="v3-ch15-recorded-kind">{c.kind}</span>
                <span className="v3-ch15-recorded-flag">
                  {c.is_coexistent ? "coexistent" : "—"}
                </span>
              </li>
            ))}
          </ul>
        )}
      </section>

      <section className="v3-ch15-section" aria-label="Crisis events">
        <h4>Crisis: violent resolution restores the rate</h4>
        <p className="v3-ch15-subintro">
          A crisis writes down a fraction <code>w</code> of constant capital, and
          of constant capital alone: <code>v</code> and <code>s</code> are held as
          they were. The rate rises from <code>s/(c+v)</code> to{" "}
          <code>s/((1−w)c+v)</code> — the harsher the devaluation, the greater the
          restoration.
        </p>
        <div className="v3-ch15-form">
          <label>
            <input type="checkbox" checked={derive} onChange={(e) => setDerive(e.target.checked)} />{" "}
            Derive the writedown from over-production / over-accumulation
          </label>
          {derive ? (
            <>
              <label>
                Commodity value
                <input type="number" min={0} value={commodityValue} onChange={(e) => setCommodityValue(whole(e.target.value))} />
              </label>
              <label>
                Realisable value
                <input type="number" min={0} value={realisableValue} onChange={(e) => setRealisableValue(whole(e.target.value))} />
              </label>
              <label>
                Excess capital ΔC
                <input type="number" min={0} value={excessCapital} onChange={(e) => setExcessCapital(whole(e.target.value))} />
              </label>
              <label>
                Average rate of profit (bp)
                <input type="number" min={0} value={avgRate} onChange={(e) => setAvgRate(whole(e.target.value))} />
              </label>
              <label>
                Rate on the excess capital (bp)
                <input type="number" value={excessRate} onChange={(e) => setExcessRate(e.target.value)} />
              </label>
            </>
          ) : (
          <label>
            Constant-capital writedown (%)
            <input
              type="number"
              min={1}
              max={99}
              value={writedown}
              onChange={(e) => setWritedown(Number(e.target.value))}
            />
          </label>
          )}
          <label>
            Constant capital c
            <input
              type="number"
              min={0}
              value={crisisC}
              onChange={(e) => setCrisisC(Number(e.target.value))}
            />
          </label>
          <label>
            Variable capital v
            <input
              type="number"
              min={0}
              value={crisisV}
              onChange={(e) => setCrisisV(Number(e.target.value))}
            />
          </label>
          <label>
            Surplus-value s
            <input
              type="number"
              min={0}
              value={crisisS}
              onChange={(e) => setCrisisS(Number(e.target.value))}
            />
          </label>
          <div className="v3-ch15-preview">
            <span className="v3-ch15-preview-label">Restored p′</span>
            <span className="v3-ch15-preview-figure">
              {derive
                ? "derived on recording"
                : previewPre === null || previewPost === null
                ? "—"
                : `${pct(previewPre)} → ${pct(previewPost)}`}
            </span>
          </div>
          <button type="button" className="v3-ch15-btn" onClick={recordCrisis}>
            Record crisis
          </button>
        </div>
        {derive && (
          <p className="v3-ch15-subintro">
            The chapter gives no formula or threshold. This model&rsquo;s own
            assumptions: any unsold value signals a failure of realisation;
            excess capital earning below the average rate signals relative
            over-accumulation, earning nothing or less absolute; the larger of the two
            amounts is written off constant capital, from 1% to 99%.
          </p>
        )}
        {crisisError && <p className="v3-ch15-error">{crisisError}</p>}

        {crises.length > 0 && (
          <table className="v3-ch15-table">
            <thead>
              <tr>
                <th>Capital struck</th>
                <th>Derived from</th>
                <th>Writedown of c</th>
                <th>Pre-crisis p′</th>
                <th>Post-crisis p′</th>
                <th>Δ</th>
              </tr>
            </thead>
            <tbody>
              {crises.map((c) => (
                <tr key={c.id}>
                  <td>
                    {num(c.constant_capital)}c + {num(c.variable_capital)}v + {num(c.surplus_value)}s
                  </td>
                  <td>{SIGNAL_LABELS[c.signal]}</td>
                  <td>{c.constant_capital_writedown}%</td>
                  <td className="v3-ch15-rate-base">{pct(c.pre_crisis_profit_rate)}</td>
                  <td className="v3-ch15-rate">{pct(c.post_crisis_profit_rate)}</td>
                  <td className="v3-ch15-uplift">
                    +{pct(c.post_crisis_profit_rate - c.pre_crisis_profit_rate)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>

      <section className="v3-ch15-section" aria-label="Concentration calculator">
        <h4>§IV — Concentration: a single capital grows out of its own profit</h4>
        <p className="v3-ch15-subintro">
          Concentration <strong>creates</strong> new capital: each period the
          capital adds its profit <code>p′·C</code> less the revenue the
          capitalist consumes. The rate of its increment depends on the rate of
          profit <code>p′</code>, not on <code>s′</code>: as <code>p′</code>{" "}
          falls, accumulation slows, though a larger capital may still
          accumulate a larger mass.
        </p>
        <div className="v3-ch15-form">
          <label>
            Initial capital C
            <input
              type="number"
              min={0}
              value={initialC}
              onChange={(e) => setInitialC(whole(e.target.value))}
            />
          </label>
          <label>
            Rate of profit p′ (bp)
            <input
              type="number"
              min={0}
              value={concProfitRate}
              onChange={(e) => setConcProfitRate(whole(e.target.value))}
            />
          </label>
          <label>
            Consumed as revenue (bp of profit)
            <input
              type="number"
              min={0}
              max={10000}
              value={revenueShare}
              onChange={(e) => setRevenueShare(whole(e.target.value, BASIS_POINTS))}
            />
          </label>
          <label>
            Periods
            <input
              type="number"
              min={1}
              value={periods}
              onChange={(e) => setPeriods(whole(e.target.value, MAX_PERIODS))}
            />
          </label>
          <div className="v3-ch15-preview">
            <span className="v3-ch15-preview-label">Final C</span>
            <span className="v3-ch15-preview-figure">{num(finalC)}</span>
          </div>
        </div>
        <table className="v3-ch15-table">
          <thead>
            <tr>
              <th>Period</th>
              <th>Profit</th>
              <th>Revenue consumed</th>
              <th>Capital</th>
            </tr>
          </thead>
          <tbody>
            {path.map((step, i) => (
              <tr key={i}>
                <td>{i === 0 ? "initial" : i}</td>
                <td>{i === 0 ? "—" : num(step.profit)}</td>
                <td>{i === 0 ? "—" : num(step.revenue)}</td>
                <td className="v3-ch15-rate">{num(step.capital)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </section>

      <section className="v3-ch15-section" aria-label="Centralisation calculator">
        <h4>§IV — Centralisation: many capitals fused into one</h4>
        <p className="v3-ch15-subintro">
          Centralisation creates <strong>no new</strong> capital — it merely
          redistributes the existing mass. Absorbing many capitals yields one of
          their combined size, <code>AbsorbedCapitals · AbsorbedSize</code>.
        </p>
        <div className="v3-ch15-form">
          <label>
            Capitals absorbed
            <input
              type="number"
              min={0}
              value={absorbedCapitals}
              onChange={(e) => setAbsorbedCapitals(Number(e.target.value))}
            />
          </label>
          <label>
            Average size each
            <input
              type="number"
              min={0}
              value={absorbedSize}
              onChange={(e) => setAbsorbedSize(Number(e.target.value))}
            />
          </label>
          <div className="v3-ch15-preview">
            <span className="v3-ch15-preview-label">Resulting capital</span>
            <span className="v3-ch15-preview-figure">{num(resultingCapital)}</span>
          </div>
        </div>
      </section>

      {summary && (
        <section className="v3-ch15-section v3-ch15-summary" aria-label="Part III summary">
          <h4>Part III Complete — The Law of the Tendential Fall in the Rate of Profit</h4>
          <p className="v3-ch15-subintro">
            Chapters 13–15 close Part III: the law as such, its counteracting
            influences, and the internal contradictions that drive it to crisis.{" "}
            <strong>The real barrier of capitalist production is capital itself.</strong>
          </p>
          <div className="v3-ch15-counts">
            <div className="v3-ch15-count">
              <span className="v3-ch15-count-figure">{summary.trajectory_count}</span>
              <span className="v3-ch15-count-label">Trajectories (Ch. 13)</span>
            </div>
            <div className="v3-ch15-count">
              <span className="v3-ch15-count-figure">{summary.scenario_count}</span>
              <span className="v3-ch15-count-label">Scenarios (Ch. 14)</span>
            </div>
            <div className="v3-ch15-count">
              <span className="v3-ch15-count-figure">{summary.crisis_count}</span>
              <span className="v3-ch15-count-label">Crises (Ch. 15)</span>
            </div>
            <div className="v3-ch15-count">
              <span className="v3-ch15-count-figure">{summary.contradiction_count}</span>
              <span className="v3-ch15-count-label">Contradictions (Ch. 15)</span>
            </div>
          </div>
          <ul className="v3-ch15-latest">
            {summary.latest_trajectory && (
              <li>
                <span className="v3-ch15-latest-label">Latest trajectory</span>
                <span>{summary.latest_trajectory.label}</span>
              </li>
            )}
            {summary.latest_scenario && (
              <li>
                <span className="v3-ch15-latest-label">Latest scenario</span>
                <span>{summary.latest_scenario.label}</span>
              </li>
            )}
            {summary.latest_crisis && (
              <li>
                <span className="v3-ch15-latest-label">Latest crisis</span>
                <span>
                  {summary.latest_crisis.constant_capital_writedown}% of c written down ·{" "}
                  {pct(summary.latest_crisis.pre_crisis_profit_rate)} →{" "}
                  {pct(summary.latest_crisis.post_crisis_profit_rate)}
                </span>
              </li>
            )}
            {summary.latest_contradiction && (
              <li>
                <span className="v3-ch15-latest-label">Latest contradiction</span>
                <span>{summary.latest_contradiction.kind}</span>
              </li>
            )}
          </ul>
        </section>
      )}
    </div>
  );
}
