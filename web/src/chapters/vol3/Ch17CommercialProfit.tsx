import { useEffect, useState } from "react";
import { financeApi } from "../../api";
import type { CommercialPriceFormationResponse, CommercialProfitResponse } from "../../types";
import "./Ch17CommercialProfit.css";

function pence(n: number): string {
  const pounds = n / 100;
  return `£${pounds.toLocaleString("en-GB", { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
}

function bp(n: number): string {
  return `${(n / 100).toFixed(2)}%`;
}

// Marx Ch. 17: industrial capital 720c + 180v = 900, s = 180, plus £100 of
// merchant's capital → 180/900 = 20% becomes 180/1,000 = 18%. Decimal pence.
const FIXTURE = {
  productive: 90000,
  commercial: 10000,
  surplus: 18000,
  unadjusted_bp: 2000,
  adjusted_bp: 1800,
};

// Ch. 17 gives the clerk no hours; this is illustrative (Vol. I Ch. 9's 6 of 12 hours).
const CLERK = {
  necessary: 360,
  workday: 720,
  unpaid: 360,
};

export function Ch17CommercialProfit() {
  const [items, setItems] = useState<CommercialProfitResponse[]>([]);
  const [listError, setListError] = useState<string | null>(null);

  // Create-form state.
  const [productiveCapital, setProductiveCapital] = useState(90000);
  const [commercialCapital, setCommercialCapital] = useState(10000);
  const [surplusValue, setSurplusValue] = useState(18000);
  const [createError, setCreateError] = useState<string | null>(null);

  // Price formation (720c + 180v + 180s, merchant's capital 100).
  const [pfC, setPfC] = useState(72000);
  const [pfV, setPfV] = useState(18000);
  const [pfS, setPfS] = useState(18000);
  const [pfB, setPfB] = useState(10000);
  const [pfK, setPfK] = useState(0);
  const [formation, setFormation] = useState<CommercialPriceFormationResponse | null>(null);
  const [formationError, setFormationError] = useState<string | null>(null);

  async function handleFormation() {
    setFormationError(null);
    try {
      setFormation(
        await financeApi.computeCommercialPriceFormation({
          constant_capital: pfC,
          variable_capital: pfV,
          surplus_value: pfS,
          merchant_capital: pfB,
          circulation_costs: pfK,
        }),
      );
    } catch (e) {
      setFormation(null);
      setFormationError(String(e));
    }
  }

  async function refreshItems() {
    try {
      const data = await financeApi.listCommercialProfits();
      setItems(data);
    } catch (e) {
      setListError(String(e));
    }
  }

  useEffect(() => {
    refreshItems().catch(() => {});
  }, []);

  async function handleCreate() {
    setCreateError(null);
    try {
      await financeApi.createCommercialProfit({
        productive_capital: productiveCapital,
        commercial_capital: commercialCapital,
        surplus_value: surplusValue,
      });
      await refreshItems();
    } catch (e) {
      setCreateError(String(e));
    }
  }

  // Client-side preview of both rates (mirrors the Go round-half-up idiom).
  function previewRate(sv: number, denom: number): number {
    if (denom <= 0) return 0;
    return Math.floor((sv * 10000 + denom / 2) / denom);
  }
  const previewUnadj = previewRate(surplusValue, productiveCapital);
  const previewAdj = previewRate(surplusValue, productiveCapital + commercialCapital);

  return (
    <div className="v3-ch17">
      <section className="v3-ch17-intro">
        <p>
          Commercial profit is not new value — it is a portion of the surplus-value
          produced by <strong>industrial capital</strong>. The merchant&apos;s{" "}
          <strong>commercial capital</strong> produces none, but shares in it pro rata,
          so the general rate is s over both: 180/900 = 20% becomes 180/1,000 = 18%.
          The industrial capitalists sell to the merchant below value (1,062); he sells
          at value (1,080). If he advances another 50 for circulation costs, the rate
          sinks to 17 1/7%, he buys at 1,054 2/7, and he recovers the 50 on top of the
          value, selling at 1,130.
        </p>
      </section>

      {/* Marx Ch. 17 fixture */}
      <section className="v3-ch17-section" aria-label="Marx Ch. 17 fixture">
        <h4>Marx Ch. 17 fixture</h4>
        <p className="v3-ch17-subintro">
          Industrial capital {pence(FIXTURE.productive)} · Merchant&apos;s capital{" "}
          {pence(FIXTURE.commercial)} · Surplus-value {pence(FIXTURE.surplus)}
        </p>
        <div className="v3-ch17-fixture-grid">
          <div className="v3-ch17-fixture-cell">
            <span className="v3-ch17-fixture-label">Unadjusted p′</span>
            <span className="v3-ch17-fixture-value">{bp(FIXTURE.unadjusted_bp)}</span>
          </div>
          <div className="v3-ch17-fixture-cell v3-ch17-fixture-cell--adj">
            <span className="v3-ch17-fixture-label">Adjusted p′</span>
            <span className="v3-ch17-fixture-value">{bp(FIXTURE.adjusted_bp)}</span>
          </div>
          <div className="v3-ch17-fixture-cell v3-ch17-fixture-cell--gap">
            <span className="v3-ch17-fixture-label">Rate dilution</span>
            <span className="v3-ch17-fixture-value">
              −{bp(FIXTURE.unadjusted_bp - FIXTURE.adjusted_bp)}
            </span>
          </div>
        </div>
      </section>

      {/* Commercial clerk — unpaid labour panel */}
      <section className="v3-ch17-section" aria-label="Commercial clerk">
        <h4>Commercial clerk — unpaid labour creates no new value</h4>
        <p className="v3-ch17-subintro">
          The commercial wage-worker performs unpaid labour for the merchant, enabling
          a larger profit share. But no new value is produced: NewValueCreated = 0.
          Ch. 17 gives no hours; the figures are illustrative.
        </p>
        <div className="v3-ch17-fixture-grid">
          <div className="v3-ch17-fixture-cell">
            <span className="v3-ch17-fixture-label">Necessary labour</span>
            <span className="v3-ch17-fixture-value">{CLERK.necessary.toLocaleString("en-GB")} min</span>
          </div>
          <div className="v3-ch17-fixture-cell">
            <span className="v3-ch17-fixture-label">Workday</span>
            <span className="v3-ch17-fixture-value">{CLERK.workday.toLocaleString("en-GB")} min</span>
          </div>
          <div className="v3-ch17-fixture-cell v3-ch17-fixture-cell--adj">
            <span className="v3-ch17-fixture-label">Unpaid labour</span>
            <span className="v3-ch17-fixture-value">{CLERK.unpaid.toLocaleString("en-GB")} min</span>
          </div>
          <div className="v3-ch17-fixture-cell v3-ch17-fixture-cell--zero">
            <span className="v3-ch17-fixture-label">New value created</span>
            <span className="v3-ch17-fixture-value">0</span>
          </div>
        </div>
      </section>

      {/* Price formation — how the merchant's profit comes out of s */}
      <section className="v3-ch17-section" aria-label="Price formation">
        <h4>Price formation — the merchant buys below value, sells at value</h4>
        <p className="v3-ch17-subintro">
          Capital advanced for circulation costs (offices, clerks) shares in the profit
          but creates no value; the merchant recovers it in his price. Marx&apos;s second
          case: enter 5,000 for costs of £50.
        </p>
        <div className="v3-ch17-form">
          <label>
            c (pence)
            <input type="number" min={0} value={pfC} onChange={(e) => setPfC(Number(e.target.value))} />
          </label>
          <label>
            v (pence)
            <input type="number" min={0} value={pfV} onChange={(e) => setPfV(Number(e.target.value))} />
          </label>
          <label>
            s (pence)
            <input type="number" min={0} value={pfS} onChange={(e) => setPfS(Number(e.target.value))} />
          </label>
          <label>
            Merchant&apos;s capital (pence)
            <input type="number" min={1} value={pfB} onChange={(e) => setPfB(Number(e.target.value))} />
          </label>
          <label>
            Circulation costs (pence)
            <input type="number" min={0} value={pfK} onChange={(e) => setPfK(Number(e.target.value))} />
          </label>
          <button type="button" className="v3-ch17-btn" onClick={handleFormation}>
            Compute
          </button>
        </div>
        {formationError && <p className="v3-ch17-error">{formationError}</p>}
        {formation && (
          <div className="v3-ch17-fixture-grid" aria-label="Price formation result">
            <div className="v3-ch17-fixture-cell v3-ch17-fixture-cell--adj">
              <span className="v3-ch17-fixture-label">General rate</span>
              <span className="v3-ch17-fixture-value">{bp(formation.rates.adjusted_rate_bp)}</span>
            </div>
            <div className="v3-ch17-fixture-cell">
              <span className="v3-ch17-fixture-label">s split (industrial + merchant)</span>
              <span className="v3-ch17-fixture-value">
                {pence(formation.deduction.productive_capitalist_share)} +{" "}
                {pence(formation.deduction.merchant_share)}
              </span>
            </div>
            <div className="v3-ch17-fixture-cell">
              <span className="v3-ch17-fixture-label">Industrial price (below value)</span>
              <span className="v3-ch17-fixture-value">{pence(formation.industrial_price)}</span>
            </div>
            <div className="v3-ch17-fixture-cell">
              <span className="v3-ch17-fixture-label">
                {formation.circulation_costs > 0
                  ? `Merchant's price (= value + ${pence(formation.circulation_costs)} costs)`
                  : "Merchant's price (= value)"}
              </span>
              <span className="v3-ch17-fixture-value">{pence(formation.merchant_price)}</span>
            </div>
          </div>
        )}
      </section>

      {/* Create commercial profit */}
      <section className="v3-ch17-section" aria-label="Record commercial profit">
        <h4>Record a commercial-profit computation</h4>
        <div className="v3-ch17-form">
          <label>
            Industrial capital (pence)
            <input
              type="number"
              min={1}
              value={productiveCapital}
              onChange={(e) => setProductiveCapital(Number(e.target.value))}
            />
          </label>
          <label>
            Merchant&apos;s capital (pence)
            <input
              type="number"
              min={1}
              value={commercialCapital}
              onChange={(e) => setCommercialCapital(Number(e.target.value))}
            />
          </label>
          <label>
            Surplus-value (pence)
            <input
              type="number"
              min={0}
              value={surplusValue}
              onChange={(e) => setSurplusValue(Number(e.target.value))}
            />
          </label>
          <div className="v3-ch17-preview-pair">
            <div className="v3-ch17-preview">
              <span className="v3-ch17-preview-label">Unadjusted p′</span>
              <span className="v3-ch17-preview-figure">{bp(previewUnadj)}</span>
            </div>
            <div className="v3-ch17-preview v3-ch17-preview--adj">
              <span className="v3-ch17-preview-label">Adjusted p′</span>
              <span className="v3-ch17-preview-figure">{bp(previewAdj)}</span>
            </div>
          </div>
          <button type="button" className="v3-ch17-btn" onClick={handleCreate}>
            Record
          </button>
        </div>
        {createError && <p className="v3-ch17-error">{createError}</p>}
      </section>

      {/* List */}
      {listError && <p className="v3-ch17-error">{listError}</p>}
      {items.length > 0 && (
        <section className="v3-ch17-section" aria-label="Commercial profit records">
          <h4>Commercial-profit records ({items.length})</h4>
          <table className="v3-ch17-table">
            <thead>
              <tr>
                <th>Productive C</th>
                <th>Commercial C</th>
                <th>Surplus-value</th>
                <th>Unadj. p′</th>
                <th>Adj. p′</th>
                <th>New value</th>
              </tr>
            </thead>
            <tbody>
              {items.map((cp) => (
                <tr key={cp.id}>
                  <td className="v3-ch17-money">{pence(cp.productive_capital)}</td>
                  <td className="v3-ch17-money">{pence(cp.commercial_capital)}</td>
                  <td className="v3-ch17-money">{pence(cp.surplus_value)}</td>
                  <td className="v3-ch17-rate">{bp(cp.unadjusted_rate_bp)}</td>
                  <td className="v3-ch17-rate v3-ch17-rate--adj">{bp(cp.adjusted_rate_bp)}</td>
                  <td className="v3-ch17-zero">{cp.new_value_created}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      )}
    </div>
  );
}
