import { useState } from "react";
import type { FormEvent } from "react";
import { api } from "../../api";
import { usePounds } from "../../CurrencyContext";
import { PENCE_PER_POUND } from "../../format";
import type { AccumulationPeriod, ExtendedReproductionResult, SplitSurplusResult } from "../../types";
import { CapitalCompositionForm } from "../CapitalCompositionForm";
import type { CapitalCompositionValues } from "../CapitalCompositionForm";

export function Ch24AccumulationOfCapital() {
  const fmt = usePounds(PENCE_PER_POUND.POUNDS);

  // Extended reproduction inputs — shared (c, v, s′, periods)
  const [cv, setCv] = useState<CapitalCompositionValues>({ constant: 8000, variable: 2000, surplusRate: 1.0, periods: 3 });
  const [accumRate, setAccumRate] = useState(1.0);
  const [compositionRatio, setCompositionRatio] = useState(0.8);
  const [result, setResult] = useState<ExtendedReproductionResult | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  // Split-surplus inputs
  const [splitSurplus, setSplitSurplus] = useState(2000);
  const [splitAccumRate, setSplitAccumRate] = useState(1.0);
  const [splitCompositionRatio, setSplitCompositionRatio] = useState(0.8);
  const [splitResult, setSplitResult] = useState<SplitSurplusResult | null>(null);
  const [splitLoading, setSplitLoading] = useState(false);
  const [splitError, setSplitError] = useState("");

  function handleCvChange(next: CapitalCompositionValues) {
    setCv(next);
    setResult(null);
    setError("");
  }

  function applySpinnerExample() {
    setCv({ constant: 8000, variable: 2000, surplusRate: 1.0, periods: 3 });
    setAccumRate(1.0);
    setCompositionRatio(0.8);
    setResult(null);
    setError("");
  }

  function applyPartialAccumulationExample() {
    setCv({ constant: 8000, variable: 2000, surplusRate: 1.0, periods: 3 });
    setAccumRate(0.5);
    setCompositionRatio(0.8);
    setResult(null);
    setError("");
  }

  // §4: 80% capitalised. The 4/5 composition is carried over from §1.
  function applyEightyPercentSplit(surplus: number) {
    setSplitSurplus(surplus);
    setSplitAccumRate(0.8);
    setSplitCompositionRatio(0.8);
    setSplitResult(null);
    setSplitError("");
  }

  async function handleExtendedSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");
    setResult(null);
    setLoading(true);
    try {
      const r = await api.runExtendedReproduction({
        constant_capital: cv.constant,
        variable_capital: cv.variable,
        surplus_rate: cv.surplusRate,
        accum_rate: accumRate,
        composition_ratio: compositionRatio,
        periods: cv.periods,
      });
      setResult(r);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setLoading(false);
    }
  }

  async function handleSplitSubmit(e: FormEvent) {
    e.preventDefault();
    setSplitError("");
    setSplitResult(null);
    setSplitLoading(true);
    try {
      const r = await api.splitSurplus({
        surplus: splitSurplus,
        accum_rate: splitAccumRate,
        composition_ratio: splitCompositionRatio,
      });
      setSplitResult(r);
    } catch (err) {
      setSplitError(err instanceof Error ? err.message : String(err));
    } finally {
      setSplitLoading(false);
    }
  }

  const totalNewCapital = (c: AccumulationPeriod) => c.new_constant + c.new_variable;

  return (
    <div className="ch-panel">
      {/* Extended Reproduction Section */}
      <section className="ch-section">
        <h2 className="ch-section-title">Extended Reproduction — Genealogy of Accumulated Capital</h2>
        <p className="ch-description">
          In extended reproduction a fraction of each period&apos;s surplus-value is
          converted back into capital — new constant capital (machinery, raw materials)
          and new variable capital (wages). Each layer of accumulated capital in turn
          begets further surplus-value: the &ldquo;Abraham begat Isaac&rdquo; sequence.
        </p>

        <div className="preset-row">
          <button type="button" className="preset-btn" onClick={applySpinnerExample}>
            § Spinner §1 — £8,000c + £2,000v, s′=100%, full accumulation
          </button>
          <button type="button" className="preset-btn" onClick={applyPartialAccumulationExample}>
            Illustrative — accumulation rate 50%
          </button>
        </div>

        <form className="ch-form" onSubmit={handleExtendedSubmit}>
          <CapitalCompositionForm values={cv} maxPeriods={10} presets={[]} onChange={handleCvChange} />
          <div className="form-row">
            <label className="form-label">
              Accumulation rate (0–1)
              <input
                type="number"
                min={0}
                max={1}
                step={0.01}
                className="form-input"
                value={accumRate}
                onChange={(e) => setAccumRate(Number(e.target.value))}
                required
              />
            </label>
            <label className="form-label">
              Composition ratio (c-share of new capital)
              <input
                type="number"
                min={0}
                max={1}
                step={0.01}
                className="form-input"
                value={compositionRatio}
                onChange={(e) => setCompositionRatio(Number(e.target.value))}
                required
              />
            </label>
          </div>
          <button type="submit" className="ch-btn" disabled={loading}>
            {loading ? "Running..." : "Run simulation"}
          </button>
        </form>

        {error && <p className="ch-error">{error}</p>}
      </section>

      {result && (
        <section className="ch-section">
          <h2 className="ch-section-title">Results — The Accumulating Capital</h2>
          <p className="ch-description">
            Each row shows the whole capital entering that period, the surplus it
            produces, and how that surplus is divided. The &ldquo;new capital&rdquo; is
            added to the capital already functioning. The last two columns follow the
            youngest layer alone: the original capital, then what its surplus begot.
          </p>

          <table className="ch-table">
            <thead>
              <tr>
                <th>Period</th>
                <th>c entering</th>
                <th>v entering</th>
                <th>s produced</th>
                <th>New c</th>
                <th>New v</th>
                <th>New capital</th>
                <th>Revenue consumed</th>
                <th>Youngest layer</th>
                <th>Its surplus</th>
              </tr>
            </thead>
            <tbody>
              {result.cycles.map((c) => (
                <tr key={c.period}>
                  <td>{c.period}</td>
                  <td>{fmt(c.constant_capital)}</td>
                  <td>{fmt(c.variable_capital)}</td>
                  <td>{fmt(c.surplus_produced)}</td>
                  <td>{fmt(c.new_constant)}</td>
                  <td>{fmt(c.new_variable)}</td>
                  <td>{fmt(totalNewCapital(c))}</td>
                  <td>{fmt(c.revenue)}</td>
                  <td>{fmt(c.layer_constant_capital + c.layer_variable_capital)}</td>
                  <td>{fmt(c.layer_surplus)}</td>
                </tr>
              ))}
            </tbody>
          </table>

          {result.accum_rate === 1.0 && (
            <p className="ch-description" style={{ marginTop: "1rem" }}>
              Under full accumulation the entire surplus-value is converted to capital
              — revenue = 0 each period.
            </p>
          )}
        </section>
      )}

      {/* Split Surplus Section */}
      <section className="ch-section">
        <h2 className="ch-section-title">Split Surplus — Stateless Calculator</h2>
        <p className="ch-description">
          Given a surplus-value amount, an accumulation rate, and the organic
          composition ratio, compute the division into new constant capital, new
          variable capital, and revenue consumed by the capitalist.
        </p>

        <div className="preset-row">
          <button type="button" className="preset-btn" onClick={() => applyEightyPercentSplit(3000)}>
            §4 — 80% of £3,000 capitalised
          </button>
          <button type="button" className="preset-btn" onClick={() => applyEightyPercentSplit(1500)}>
            §4 — 80% of £1,500 capitalised
          </button>
        </div>

        <form className="ch-form" onSubmit={handleSplitSubmit}>
          <div className="form-row">
            <label className="form-label">
              Surplus-value (£)
              <input
                type="number"
                min={0}
                className="form-input"
                value={splitSurplus}
                onChange={(e) => setSplitSurplus(Number(e.target.value))}
                required
              />
            </label>
            <label className="form-label">
              Accumulation rate (0–1)
              <input
                type="number"
                min={0}
                max={1}
                step={0.01}
                className="form-input"
                value={splitAccumRate}
                onChange={(e) => setSplitAccumRate(Number(e.target.value))}
                required
              />
            </label>
            <label className="form-label">
              Composition ratio (c-share)
              <input
                type="number"
                min={0}
                max={1}
                step={0.01}
                className="form-input"
                value={splitCompositionRatio}
                onChange={(e) => setSplitCompositionRatio(Number(e.target.value))}
                required
              />
            </label>
          </div>
          <button type="submit" className="ch-btn" disabled={splitLoading}>
            {splitLoading ? "Computing..." : "Split surplus"}
          </button>
        </form>

        {splitError && <p className="ch-error">{splitError}</p>}

        {splitResult && (
          <div className="rates-grid" style={{ marginTop: "1rem" }}>
            <div className="rates-card">
              <div className="rates-label">New constant capital</div>
              <div className="rates-value">{fmt(splitResult.new_constant)}</div>
              <div className="rates-note">
                {(splitResult.composition_ratio * 100).toFixed(0)}% of accumulated portion
              </div>
            </div>
            <div className="rates-card">
              <div className="rates-label">New variable capital</div>
              <div className="rates-value">{fmt(splitResult.new_variable)}</div>
              <div className="rates-note">
                {((1 - splitResult.composition_ratio) * 100).toFixed(0)}% of accumulated portion
              </div>
            </div>
            <div className="rates-card">
              <div className="rates-label">Revenue consumed</div>
              <div className="rates-value">{fmt(splitResult.revenue)}</div>
              <div className="rates-note">
                {((1 - splitResult.accum_rate) * 100).toFixed(0)}% of total surplus — capitalist&apos;s fund of consumption
              </div>
            </div>
          </div>
        )}
      </section>
    </div>
  );
}
