import { useState } from "react";
import type { FormEvent } from "react";
import { api } from "../../api";
import type {
  SurplusValueSnapshot,
  SurplusLimitsResponse,
  ThirdLawResult,
} from "../../types";
import "./Ch11RateAndMassOfSurplusValue.css";

interface Ch11Props {
  onSharedChanged: () => void;
}

export function Ch11RateAndMassOfSurplusValue({ onSharedChanged: _unused }: Ch11Props) {
  return (
    <>
      <CompensationInsight />
      <MassCalculatorPanel />
      <ThirdLawPanel />
      <CompensationPanel />
      <LimitsPanel />
      <ExhaustionCoda />
    </>
  );
}

function CompensationInsight() {
  return (
    <section className="v1-ch11-insight">
      <h2 className="v1-ch11-insight-h2">S = rate × V (and S = v × rate × n)</h2>
      <div className="v1-ch11-formulas">
        <div className="v1-ch11-formula">
          <span className="v1-ch11-formula-tag">Rate formula</span>
          <span className="v1-ch11-formula-eqn">S = (s / v) × V</span>
        </div>
        <div className="v1-ch11-formula">
          <span className="v1-ch11-formula-tag">Worker formula</span>
          <span className="v1-ch11-formula-eqn">S = v × (s / v) × n</span>
        </div>
      </div>
      <p className="v1-ch11-insight-prose">
        The two formulations agree when <code>V == v × n</code>. The
        compensation law shows that raising the rate of exploitation can
        offset a fall in the variable capital advanced — the mass S stays
        constant as the path changes.
      </p>
    </section>
  );
}

interface CompensationCase {
  id: string;
  label: string;
  rate: number;
  V: number;
}

const COMPENSATION_CASES: CompensationCase[] = [
  // Marx: necessary labour 6 h; a 9-hour day (50%) on 300s., then a 12-hour
  // day (100%) on 150s. Both yield 150s.
  { id: "low-rate-large-v", label: "Case A — rate 50%, V = 300s. (9 h day)", rate: 0.5, V: 300 },
  { id: "high-rate-small-v", label: "Case B — rate 100%, V = 150s. (12 h day)", rate: 1.0, V: 150 },
];

function CompensationPanel() {
  const total = Math.max(
    ...COMPENSATION_CASES.map((c) => c.V * (1 + c.rate)),
  );
  return (
    <section className="card">
      <h2>Compensation Law</h2>
      <p className="description">
        Two paths to the same surplus. Each bar shows variable capital (v,
        lead) followed by surplus-value (s, gold). Total length is{" "}
        <code>V + S = V × (1 + rate)</code>; the gold area is{" "}
        <code>S = rate × V</code>.
      </p>
      <div className="v1-ch11-compensation">
        {COMPENSATION_CASES.map((c, idx) => {
          const S = c.rate * c.V;
          const span = c.V + S;
          const pct = (n: number) => `${(n / total) * 100}%`;
          return (
            <div key={c.id} className="v1-ch11-case">
              <span className="v1-ch11-case-tag">
                {idx === 0 ? "Path A" : "Path B"}
              </span>
              <h3 className="v1-ch11-case-h3">{c.label}</h3>
              <div
                className="v1-ch11-case-track"
                role="img"
                aria-label={`v=${c.V}, S=${S}`}
              >
                <div
                  className="v1-ch11-case-seg v1-ch11-case-seg--v"
                  style={{ width: pct(c.V) }}
                  title={`V = ${c.V}`}
                >
                  V
                </div>
                <div
                  className="v1-ch11-case-seg v1-ch11-case-seg--s"
                  style={{ width: pct(S) }}
                  title={`S = ${S}`}
                >
                  S
                </div>
              </div>
              <span className="v1-ch11-case-meta">
                S = rate × V = <strong>{S}</strong>{" "}
                <span className="v1-ch11-case-meta-muted">
                  · V + S = {span}
                </span>
              </span>
            </div>
          );
        })}
      </div>
      <div className="v1-ch11-invariant">
        <span className="v1-ch11-invariant-label">Invariant S</span>
        <span className="v1-ch11-invariant-value">
          {COMPENSATION_CASES[0].rate * COMPENSATION_CASES[0].V}
        </span>
      </div>
    </section>
  );
}

function ExhaustionCoda() {
  return (
    <aside className="v1-ch11-coda">
      <p className="v1-ch11-coda-quote">
        “The absolute limit of the average working day — this being by nature
        always less than 24 hours — sets an absolute limit to the compensation
        of a reduction of variable capital by a higher rate of surplus-value,
        or of the decrease of the number of labourers exploited by a higher
        degree of exploitation of labour-power.”
        <span className="v1-ch11-coda-cite">
          — Marx, Capital Vol. I, Ch. 11
        </span>
      </p>
    </aside>
  );
}

type Fixture = {
  label: string;
  surplusLabour: number;
  necessaryLabour: number;
  variableCapital?: number;
  labourPowerValue?: number;
  workerCount?: number;
};

const FIXTURES: Fixture[] = [
  {
    label: "§1 Rate 100%, V=3s (1 worker)",
    surplusLabour: 6,
    necessaryLabour: 6,
    variableCapital: 3,
  },
  {
    label: "§1 100 workers, v=3s, rate 100%",
    surplusLabour: 6,
    necessaryLabour: 6,
    labourPowerValue: 3,
    workerCount: 100,
  },
  {
    label: "§1 Compensation: rate 50%, V=300s",
    surplusLabour: 3,
    necessaryLabour: 6,
    variableCapital: 300,
  },
  {
    label: "§1 Compensation: rate 100%, V=150s",
    surplusLabour: 6,
    necessaryLabour: 6,
    variableCapital: 150,
  },
  {
    label: "§1 V=1500s, rate 100%",
    surplusLabour: 6,
    necessaryLabour: 6,
    variableCapital: 1500,
  },
  {
    label: "§1 V=300s, rate 200%",
    surplusLabour: 12,
    necessaryLabour: 6,
    variableCapital: 300,
  },
];

function MassCalculatorPanel() {
  const [sl, setSl] = useState(6);
  const [nl, setNl] = useState(6);
  const [vc, setVc] = useState<number | "">("");
  const [lpv, setLpv] = useState<number | "">("");
  const [wc, setWc] = useState<number | "">("");
  const [result, setResult] = useState<SurplusValueSnapshot | null>(null);
  const [err, setErr] = useState<string | null>(null);

  function loadFixture(f: Fixture) {
    setSl(f.surplusLabour);
    setNl(f.necessaryLabour);
    setVc(f.variableCapital ?? "");
    setLpv(f.labourPowerValue ?? "");
    setWc(f.workerCount ?? "");
    setResult(null);
    setErr(null);
  }

  async function submit(e: FormEvent) {
    e.preventDefault();
    setErr(null);
    try {
      const input = {
        surplus_labour: sl,
        necessary_labour: nl,
        ...(vc !== "" ? { variable_capital: Number(vc) } : {}),
        ...(lpv !== "" ? { labour_power_value: Number(lpv) } : {}),
        ...(wc !== "" ? { worker_count: Number(wc) } : {}),
      };
      const r = await api.computeSurplusMass(input);
      setResult(r);
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e));
    }
  }

  const rate = nl > 0 ? ((sl / nl) * 100).toFixed(1) : "—";

  return (
    <section className="card">
      <h2>Mass of Surplus-Value</h2>
      <p className="description">
        Computes S via two formulas: S = (s/v) × V [rate formula] and S = v × (s/v) × n
        [worker formula]. When V = v × n both must agree — the compensation law shows that
        raising the rate can offset a fall in the number of workers.
      </p>
      <div className="v1-ch11-presets">
        <span className="v1-ch11-presets-label">Marx fixture</span>
        {FIXTURES.map((f) => (
          <button
            key={f.label}
            type="button"
            className="v1-ch11-preset-button"
            onClick={() => loadFixture(f)}
          >
            {f.label}
          </button>
        ))}
      </div>
      <form className="form-grid" onSubmit={submit}>
        <label>
          <span>Surplus Labour a′ (min)</span>
          <input type="number" min={0} value={sl} onChange={(e) => setSl(Number(e.target.value))} />
        </label>
        <label>
          <span>Necessary Labour a (min)</span>
          <input type="number" min={1} value={nl} onChange={(e) => setNl(Number(e.target.value))} />
        </label>
        <label>
          <span>Rate s/v</span>
          <input type="text" readOnly value={`${rate}%`} />
        </label>
        <label>
          <span>Variable Capital V (optional)</span>
          <input
            type="number"
            min={0}
            value={vc}
            placeholder="e.g. 300"
            onChange={(e) => setVc(e.target.value === "" ? "" : Number(e.target.value))}
          />
        </label>
        <label>
          <span>Labour-Power Value v per worker (optional)</span>
          <input
            type="number"
            min={0}
            value={lpv}
            placeholder="e.g. 3"
            onChange={(e) => setLpv(e.target.value === "" ? "" : Number(e.target.value))}
          />
        </label>
        <label>
          <span>Worker Count n (optional)</span>
          <input
            type="number"
            min={1}
            value={wc}
            placeholder="e.g. 100"
            onChange={(e) => setWc(e.target.value === "" ? "" : Number(e.target.value))}
          />
        </label>
        <div className="form-actions span2">
          <button type="submit" className="primary">Compute</button>
          {err && <span className="error">{err}</span>}
        </div>
      </form>
      {result && (
        <table className="data-table">
          <tbody>
            <tr>
              <td>Rate (a′/a)</td>
              <td><strong>{(result.rate.surplus_labour / result.rate.necessary_labour * 100).toFixed(1)}%</strong></td>
            </tr>
            <tr><td>Variable Capital V</td><td>{result.variable_capital}</td></tr>
            <tr><td>Worker Count n</td><td>{result.worker_count ?? "—"}</td></tr>
            <tr>
              <td>Mass by Rate formula  S = (s/v)×V</td>
              <td>{result.mass_by_rate}</td>
            </tr>
            <tr>
              <td>Mass by Workers formula  S = v×(s/v)×n</td>
              <td>{result.mass_by_workers ?? "—"}</td>
            </tr>
            <tr>
              <td><strong>Total Surplus-Value S</strong></td>
              <td><strong>{result.mass}</strong></td>
            </tr>
            {result.mass_by_workers !== undefined && (
              <tr>
                <td>Formulas agree?</td>
                <td>
                  {result.mass_by_rate === result.mass_by_workers
                    ? "Yes"
                    : <span className="error">No — inputs inconsistent (V ≠ v×n)</span>}
                </td>
              </tr>
            )}
          </tbody>
        </table>
      )}
    </section>
  );
}

interface CapitalRow {
  label: string;
  constant: number | "";
  variable: number | "";
}

interface ThirdLawPreset {
  label: string;
  note: string;
  surplusLabour: number;
  necessaryLabour: number;
  capitals: { label: string; constant: number; variable: number }[];
}

// Marx states the law and the proportions (1:2, 1:10, 100 against 1,000) but
// gives no constant capital for them, so the constants here are illustrative.
const THIRD_LAW_PRESETS: ThirdLawPreset[] = [
  {
    label: "§3 100 against 1,000 spinners",
    note: "Ten times the variable capital, ten times the surplus-value, however the constant capital moves. Constants illustrative.",
    surplusLabour: 6,
    necessaryLabour: 6,
    capitals: [
      { label: "100 spinners", constant: 150, variable: 300 },
      { label: "1,000 spinners", constant: 9000, variable: 3000 },
    ],
  },
  {
    label: "§3 c : v of 2 : 1 and 10 : 1",
    note: "Whether the constant part is to the variable as 1 : 2 or 1 : 10 or 1 : x, \"the law just laid down is not affected\". Same v, same s; outlays of 300 and 1,100.",
    surplusLabour: 6,
    necessaryLabour: 6,
    capitals: [
      { label: "c : v = 2 : 1", constant: 200, variable: 100 },
      { label: "c : v = 10 : 1", constant: 1000, variable: 100 },
    ],
  },
  {
    label: "§3 Spinner against baker",
    note: "Equal outlays of 1,100; the baker, with the larger variable part, produces nine times the surplus-value. The law contradicts appearances. Figures illustrative.",
    surplusLabour: 6,
    necessaryLabour: 6,
    capitals: [
      { label: "cotton spinner", constant: 1000, variable: 100 },
      { label: "baker", constant: 200, variable: 900 },
    ],
  },
];

function ThirdLawPanel() {
  const [sl, setSl] = useState<number | "">(6);
  const [nl, setNl] = useState<number | "">(6);
  const [rows, setRows] = useState<CapitalRow[]>(
    THIRD_LAW_PRESETS[0].capitals.map((c) => ({ ...c })),
  );
  const [note, setNote] = useState<string>(THIRD_LAW_PRESETS[0].note);
  const [result, setResult] = useState<ThirdLawResult | null>(null);
  const [err, setErr] = useState<string | null>(null);

  function loadPreset(p: ThirdLawPreset) {
    setSl(p.surplusLabour);
    setNl(p.necessaryLabour);
    setRows(p.capitals.map((c) => ({ ...c })));
    setNote(p.note);
    setResult(null);
    setErr(null);
  }

  function updateRow(i: number, patch: Partial<CapitalRow>) {
    setRows((prev) => prev.map((r, j) => (j === i ? { ...r, ...patch } : r)));
  }

  async function submit(e: FormEvent) {
    e.preventDefault();
    setErr(null);
    if (sl === "" || nl === "") {
      setResult(null);
      setErr("Both labour times of the rate are required.");
      return;
    }
    if (rows.some((r) => r.constant === "" || r.variable === "")) {
      setResult(null);
      setErr("Every capital needs both a constant and a variable part (0 is allowed).");
      return;
    }
    try {
      const r = await api.produceByCapitals({
        rate: { surplus_labour: sl, necessary_labour: nl },
        capitals: rows.map((c) => ({
          label: c.label,
          constant: Number(c.constant),
          variable: Number(c.variable),
        })),
      });
      setResult(r);
    } catch (e) {
      setResult(null);
      setErr(e instanceof Error ? e.message : String(e));
    }
  }

  const rateText =
    sl !== "" && nl !== "" && nl > 0 ? `${((sl / nl) * 100).toFixed(1)}%` : "—";

  return (
    <section className="card">
      <h2>Third Law — Surplus-Value Varies with the Variable Capital</h2>
      <p className="description">
        At a common rate of surplus-value, the masses of value and of
        surplus-value that different capitals produce vary directly as their
        variable parts, whatever their constant parts. The constant capital
        re-appears in the product but adds no new value, so it never enters the
        calculation: change a constant and the surplus does not move.
      </p>
      <div className="v1-ch11-presets">
        <span className="v1-ch11-presets-label">Marx fixture</span>
        {THIRD_LAW_PRESETS.map((p) => (
          <button
            key={p.label}
            type="button"
            className="v1-ch11-preset-button"
            onClick={() => loadPreset(p)}
          >
            {p.label}
          </button>
        ))}
      </div>
      {note && <p className="description">{note}</p>}
      <form className="form-grid" onSubmit={submit}>
        <label>
          <span>Surplus Labour a′ (min)</span>
          <input
            type="number"
            min={0}
            value={sl}
            onChange={(e) => setSl(e.target.value === "" ? "" : Number(e.target.value))}
          />
        </label>
        <label>
          <span>Necessary Labour a (min)</span>
          <input
            type="number"
            min={1}
            value={nl}
            onChange={(e) => setNl(e.target.value === "" ? "" : Number(e.target.value))}
          />
        </label>
        <label>
          <span>Rate s/v</span>
          <input type="text" readOnly value={rateText} />
        </label>
        <div className="span2 v1-ch11-capitals">
          {rows.map((r, i) => (
            <div key={i} className="v1-ch11-capital-row">
              <label>
                <span>Capital {i + 1}</span>
                <input
                  type="text"
                  value={r.label}
                  onChange={(e) => updateRow(i, { label: e.target.value })}
                />
              </label>
              <label>
                <span>Constant c</span>
                <input
                  type="number"
                  min={0}
                  value={r.constant}
                  onChange={(e) =>
                    updateRow(i, { constant: e.target.value === "" ? "" : Number(e.target.value) })
                  }
                />
              </label>
              <label>
                <span>Variable v</span>
                <input
                  type="number"
                  min={0}
                  value={r.variable}
                  onChange={(e) =>
                    updateRow(i, { variable: e.target.value === "" ? "" : Number(e.target.value) })
                  }
                />
              </label>
              <button
                type="button"
                className="secondary"
                disabled={rows.length <= 1}
                aria-label={`Remove capital ${i + 1}`}
                onClick={() => setRows((prev) => prev.filter((_, j) => j !== i))}
              >
                Remove
              </button>
            </div>
          ))}
        </div>
        <div className="form-actions span2">
          <button
            type="button"
            className="secondary"
            onClick={() =>
              setRows((prev) => [...prev, { label: `Capital ${prev.length + 1}`, constant: 0, variable: 0 }])
            }
          >
            Add capital
          </button>
          <button type="submit" className="primary">Apply the law</button>
          {err && <span className="error" role="alert">{err}</span>}
        </div>
      </form>
      {result && (
        <div className="v1-ch11-table-scroll">
        <table className="data-table">
          <thead>
            <tr>
              <th>Capital</th>
              <th>c</th>
              <th>v</th>
              <th>s</th>
              <th>New value v + s</th>
              <th>Share of S</th>
            </tr>
          </thead>
          <tbody>
            {result.capitals.map((c, i) => (
              <tr key={i}>
                <td>{c.label}</td>
                <td>{c.constant}</td>
                <td>{c.variable}</td>
                <td><strong>{c.surplus}</strong></td>
                <td>{c.new_value}</td>
                <td>
                  {result.total_surplus > 0
                    ? `${((c.surplus / result.total_surplus) * 100).toFixed(1)}%`
                    : "—"}
                </td>
              </tr>
            ))}
            <tr>
              <td><strong>Total</strong></td>
              <td>—</td>
              <td><strong>{result.total_variable}</strong></td>
              <td><strong>{result.total_surplus}</strong></td>
              <td><strong>{result.total_new_value}</strong></td>
              <td>—</td>
            </tr>
          </tbody>
        </table>
        </div>
      )}
    </section>
  );
}

function LimitsPanel() {
  const [lpv, setLpv] = useState<number | "">("");
  const [wc, setWc] = useState<number | "">("");
  const [result, setResult] = useState<SurplusLimitsResponse | null>(null);
  const [err, setErr] = useState<string | null>(null);

  async function submit(e: FormEvent) {
    e.preventDefault();
    setErr(null);
    try {
      const r = await api.getSurplusLimits(
        lpv !== "" ? Number(lpv) : undefined,
        wc !== "" ? Number(wc) : undefined,
      );
      setResult(r);
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e));
    }
  }

  return (
    <section className="card">
      <h2>Surplus-Value Limits</h2>
      <p className="description">
        Returns the absolute physical limit of the working day (24 h = 1440 min) and,
        optionally, the minimum variable capital required to employ n workers at daily
        reproduction cost v.
      </p>
      <form className="form-grid" onSubmit={submit}>
        <label>
          <span>Labour-Power Value v (optional)</span>
          <input
            type="number"
            min={1}
            value={lpv}
            placeholder="e.g. 3"
            onChange={(e) => setLpv(e.target.value === "" ? "" : Number(e.target.value))}
          />
        </label>
        <label>
          <span>Worker Count n (optional)</span>
          <input
            type="number"
            min={1}
            value={wc}
            placeholder="e.g. 2"
            onChange={(e) => setWc(e.target.value === "" ? "" : Number(e.target.value))}
          />
        </label>
        <div className="form-actions span2">
          <button type="submit" className="primary">Get Limits</button>
          {err && <span className="error">{err}</span>}
        </div>
      </form>
      {result && (
        <table className="data-table">
          <tbody>
            <tr>
              <td>Absolute Workday Limit</td>
              <td>{result.absolute_workday_limit} min ({result.absolute_workday_limit / 60} h)</td>
            </tr>
            {result.minimum_capital !== undefined && (
              <>
                <tr>
                  <td>Labour-Power Value v</td>
                  <td>{result.labour_power_value}</td>
                </tr>
                <tr>
                  <td>Worker Count n</td>
                  <td>{result.worker_count}</td>
                </tr>
                <tr>
                  <td><strong>Minimum Capital V_min = v × n</strong></td>
                  <td><strong>{result.minimum_capital}</strong></td>
                </tr>
              </>
            )}
          </tbody>
        </table>
      )}
    </section>
  );
}
