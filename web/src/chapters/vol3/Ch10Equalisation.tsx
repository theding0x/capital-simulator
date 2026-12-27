import { useEffect, useState } from "react";
import { financeApi } from "../../api";
import type {
  EqualisationResponse,
  MarketValueResponse,
  SocialEqualisationResponse,
  SurplusProfitResponse,
} from "../../types";
import "./Ch10Equalisation.css";

function pct(bp: number): string {
  return `${(bp / 100).toLocaleString("en-GB", { maximumFractionDigits: 2 })}%`;
}

function money(n: number): string {
  return `£${n.toLocaleString("en-GB")}`;
}

function directionArrow(dir: string): string {
  if (dir === "inflow") return "→";
  if (dir === "outflow") return "←";
  return "–";
}

// Pre-seed inputs matching Marx's fixtures.
const COTTON_FLOW = {
  sphere_name: "cotton", current_sphere_rate: 3000, general_rate: 2200, market_price: 0, market_value: 0,
  sphere_capital: 100000, unit_cost_price: 100, flow_share_bp: 5000,
};
const FIRM_SURPLUS = { firm_name: "High-productivity firm", individual_value: 60, market_value: 100, output_qty: 1000, general_rate: 2200 };
// Marx gives the three cases without figures; these masses balance the
// extremes (case I). Raise the worst lot's mass for case II, the best's for III.
const COTTON_MV = {
  sphere_name: "cotton",
  bulk_condition_value: 100, bulk_qty: 1000,
  best_condition_value: 80, best_qty: 300,
  worst_condition_value: 130, worst_qty: 200,
};

// Illustrative capitals: the two spheres of the flow panel taken together.
const SOCIAL_SPHERES = [
  { sphere_name: "cotton", sphere_capital: 100000, initial_rate: 3000 },
  { sphere_name: "iron", sphere_capital: 100000, initial_rate: 1500 },
];

const CASE_LABEL: Record<MarketValueResponse["case"], string> = {
  average: "case I: extremes balance, the average lot regulates",
  worse: "case II: the worse lot is weighty and pulls market-value up",
  better: "case III: the better lot dominates and pulls market-value down",
};

function minutes(n: number): string {
  return `${n.toLocaleString("en-GB")} min`;
}

export function Ch10Equalisation() {
  const [equalisation, setEqualisation] = useState<EqualisationResponse | null>(null);
  const [surplusProfit, setSurplusProfit] = useState<SurplusProfitResponse | null>(null);
  const [marketValue, setMarketValue] = useState<MarketValueResponse | null>(null);
  const [social, setSocial] = useState<SocialEqualisationResponse | null>(null);
  const [error, setError] = useState<string | null>(null);

  // Capital-flow form state.
  const [flowInput, setFlowInput] = useState(COTTON_FLOW);
  // Surplus-profit form state.
  const [spInput, setSpInput] = useState(FIRM_SURPLUS);
  // Market-value form state.
  const [mvInput, setMvInput] = useState(COTTON_MV);

  // On mount, POST the pre-seed fixtures so the panel is populated.
  useEffect(() => {
    Promise.all([
      financeApi.createCapitalFlow(COTTON_FLOW),
      financeApi.computeSurplusProfit(FIRM_SURPLUS),
      financeApi.createMarketValue(COTTON_MV),
    ])
      .then(([eq, sp, mv]) => {
        setEqualisation(eq);
        setSurplusProfit(sp);
        setMarketValue(mv);
      })
      .catch(() => {});
    financeApi
      .computeSocialEqualisation({ spheres: SOCIAL_SPHERES })
      .then(setSocial)
      .catch(() => {});
  }, []);

  async function computeFlow() {
    setError(null);
    try {
      const eq = await financeApi.createCapitalFlow(flowInput);
      setEqualisation(eq);
    } catch (e) {
      setError(String(e));
    }
  }

  async function computeSurplus() {
    setError(null);
    try {
      const sp = await financeApi.computeSurplusProfit(spInput);
      setSurplusProfit(sp);
    } catch (e) {
      setError(String(e));
    }
  }

  async function computeMarketVal() {
    setError(null);
    try {
      const mv = await financeApi.createMarketValue(mvInput);
      setMarketValue(mv);
    } catch (e) {
      setError(String(e));
    }
  }

  return (
    <div className="v3-ch10">
      <section className="v3-ch10-intro">
        <p>
          Competition is the <em>mechanism</em> that forms the general rate.
          Capital flows <strong>into</strong> branches whose rate is above the
          general rate and <strong>out of</strong> those below it; supply shifts
          move market prices until each branch's rate converges. Within a
          branch, the <strong>market value</strong> is the average value of
          the whole mass, weighted by how much is produced under average,
          better and worse conditions (Marx's three cases). A firm
          producing below the market value (higher individual productivity)
          sells at the market value and pockets the difference as{" "}
          <strong>surplus-profit</strong>.
        </p>
      </section>

      {error && <p className="v3-ch10-error">{error}</p>}

      {/* Capital-flow visualiser */}
      <section className="v3-ch10-section" aria-label="Capital-flow visualiser">
        <h4>Capital-flow direction</h4>
        <div className="v3-ch10-form">
          <label>
            Sphere
            <input type="text" value={flowInput.sphere_name}
              onChange={(e) => setFlowInput({ ...flowInput, sphere_name: e.target.value })} />
          </label>
          <label>
            Current rate (bp)
            <input type="number" min={0} value={flowInput.current_sphere_rate}
              onChange={(e) => setFlowInput({ ...flowInput, current_sphere_rate: Number(e.target.value) })} />
          </label>
          <label>
            General rate (bp)
            <input type="number" min={0} value={flowInput.general_rate}
              onChange={(e) => setFlowInput({ ...flowInput, general_rate: Number(e.target.value) })} />
          </label>
          <label>
            Market price
            <input type="number" min={0} value={flowInput.market_price}
              onChange={(e) => setFlowInput({ ...flowInput, market_price: Number(e.target.value) })} />
          </label>
          <label>
            Market value
            <input type="number" min={0} value={flowInput.market_value}
              onChange={(e) => setFlowInput({ ...flowInput, market_value: Number(e.target.value) })} />
          </label>
          <label>
            Sphere capital
            <input type="number" min={1} value={flowInput.sphere_capital}
              onChange={(e) => setFlowInput({ ...flowInput, sphere_capital: Number(e.target.value) })} />
          </label>
          <label>
            Unit cost-price
            <input type="number" min={1} value={flowInput.unit_cost_price}
              onChange={(e) => setFlowInput({ ...flowInput, unit_cost_price: Number(e.target.value) })} />
          </label>
          <label>
            Share of gap moved per round (bp)
            <input type="number" min={1} max={10000} value={flowInput.flow_share_bp}
              onChange={(e) => setFlowInput({ ...flowInput, flow_share_bp: Number(e.target.value) })} />
          </label>
          <button type="button" className="v3-ch10-btn" onClick={computeFlow}>
            Compute flow
          </button>
        </div>

        {equalisation && (
          <div className={`v3-ch10-flow-result v3-ch10-flow-${equalisation.direction}`}>
            <span className="v3-ch10-flow-arrow">{directionArrow(equalisation.direction)}</span>
            <span className="v3-ch10-flow-label">{equalisation.direction.toUpperCase()}</span>
            <span className="v3-ch10-flow-detail">
              {equalisation.sphere_name}: {pct(equalisation.initial_rate)} vs general{" "}
              {pct(equalisation.target_rate)}
              {equalisation.is_converging
                ? equalisation.equalised
                  ? ` — equalised at ${pct(equalisation.final_rate)}`
                  : ` — converging, ${pct(equalisation.final_rate)} after ${equalisation.path.length - 1} rounds`
                : " — already at general rate (stable)"}
            </span>
          </div>
        )}

        {equalisation && equalisation.path.length > 0 && (
          <table className="v3-ch10-path" aria-label="Equalisation path">
            <thead>
              <tr>
                <th>Round</th>
                <th>Capital</th>
                <th>Supply</th>
                <th>Market price</th>
                <th>Rate</th>
                <th>Capital moved</th>
              </tr>
            </thead>
            <tbody>
              {equalisation.path.map((s) => (
                <tr key={s.step}>
                  <td>{s.step}</td>
                  <td>{s.sphere_capital.toLocaleString("en-GB")}</td>
                  <td>{s.supply.toLocaleString("en-GB")}</td>
                  <td>{s.market_price.toLocaleString("en-GB")}</td>
                  <td>{pct(s.rate)}</td>
                  <td>{s.capital_moved > 0 ? "+" : ""}{s.capital_moved.toLocaleString("en-GB")}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>

      {social && (
        <section className="v3-ch10-section" aria-label="Redistribution of the social capital">
          <h4>All spheres together (illustrative capitals)</h4>
          <p>
            The visualiser above follows one sphere toward a general rate given
            to it. Taken together, the capital that leaves one sphere enters
            another, and the general rate of {pct(social.general_rate)} is the
            result: capital stays {money(social.total_capital)} and total profit{" "}
            {money(social.total_profit)}.
          </p>
          <table className="v3-ch10-path">
            <thead>
              <tr>
                <th>Sphere</th>
                <th>Capital before</th>
                <th>Profit before</th>
                <th>Capital moved</th>
                <th>Capital after</th>
                <th>Profit after</th>
                <th>Rate after</th>
              </tr>
            </thead>
            <tbody>
              {social.spheres.map((s) => (
                <tr key={s.sphere_name}>
                  <td>{s.sphere_name}</td>
                  <td>{money(s.initial_capital)}</td>
                  <td>{money(s.initial_profit)}</td>
                  <td>{s.capital_moved > 0 ? "+" : ""}{s.capital_moved.toLocaleString("en-GB")}</td>
                  <td>{money(s.final_capital)}</td>
                  <td>{money(s.final_profit)}</td>
                  <td>{pct(s.final_rate)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      )}

      {/* Surplus-profit calculator */}
      <section className="v3-ch10-section" aria-label="Surplus-profit calculator">
        <h4>Surplus-profit calculator</h4>
        <div className="v3-ch10-form">
          <label>
            Firm name
            <input type="text" value={spInput.firm_name}
              onChange={(e) => setSpInput({ ...spInput, firm_name: e.target.value })} />
          </label>
          <label>
            Individual value
            <input type="number" min={0} value={spInput.individual_value}
              onChange={(e) => setSpInput({ ...spInput, individual_value: Number(e.target.value) })} />
          </label>
          <label>
            Market value
            <input type="number" min={0} value={spInput.market_value}
              onChange={(e) => setSpInput({ ...spInput, market_value: Number(e.target.value) })} />
          </label>
          <label>
            Output qty
            <input type="number" min={0} value={spInput.output_qty}
              onChange={(e) => setSpInput({ ...spInput, output_qty: Number(e.target.value) })} />
          </label>
          <label>
            General rate (bp)
            <input type="number" min={0} value={spInput.general_rate}
              onChange={(e) => setSpInput({ ...spInput, general_rate: Number(e.target.value) })} />
          </label>
          <button type="button" className="v3-ch10-btn" onClick={computeSurplus}>
            Compute surplus-profit
          </button>
        </div>

        {surplusProfit && (
          <div className={`v3-ch10-sp-result ${surplusProfit.amount >= 0 ? "v3-ch10-sp-positive" : "v3-ch10-sp-negative"}`}>
            <span className="v3-ch10-sp-label">{surplusProfit.firm_name}</span>
            <span className="v3-ch10-sp-amount">
              surplus-profit = {money(surplusProfit.amount)}
            </span>
            <span className="v3-ch10-sp-formula">
              ({money(surplusProfit.market_value)} &minus; {money(surplusProfit.individual_value)})
              &times; {surplusProfit.output_qty.toLocaleString("en-GB")} units
            </span>
          </div>
        )}
      </section>

      {/* Market-value panel */}
      <section className="v3-ch10-section" aria-label="Market-value panel">
        <h4>Market value (three cases)</h4>
        <div className="v3-ch10-form">
          <label>
            Sphere / commodity
            <input type="text" value={mvInput.sphere_name}
              onChange={(e) => setMvInput({ ...mvInput, sphere_name: e.target.value })} />
          </label>
          <label>
            Average-conditions unit value
            <input type="number" min={0} value={mvInput.bulk_condition_value}
              onChange={(e) => setMvInput({ ...mvInput, bulk_condition_value: Number(e.target.value) })} />
          </label>
          <label>
            Average-conditions mass
            <input type="number" min={0} value={mvInput.bulk_qty}
              onChange={(e) => setMvInput({ ...mvInput, bulk_qty: Number(e.target.value) })} />
          </label>
          <label>
            Best-conditions unit value
            <input type="number" min={0} value={mvInput.best_condition_value}
              onChange={(e) => setMvInput({ ...mvInput, best_condition_value: Number(e.target.value) })} />
          </label>
          <label>
            Best-conditions mass
            <input type="number" min={0} value={mvInput.best_qty}
              onChange={(e) => setMvInput({ ...mvInput, best_qty: Number(e.target.value) })} />
          </label>
          <label>
            Worst-conditions unit value
            <input type="number" min={0} value={mvInput.worst_condition_value}
              onChange={(e) => setMvInput({ ...mvInput, worst_condition_value: Number(e.target.value) })} />
          </label>
          <label>
            Worst-conditions mass
            <input type="number" min={0} value={mvInput.worst_qty}
              onChange={(e) => setMvInput({ ...mvInput, worst_qty: Number(e.target.value) })} />
          </label>
          <button type="button" className="v3-ch10-btn" onClick={computeMarketVal}>
            Set market value
          </button>
        </div>

        {marketValue && (
          <div className="v3-ch10-mv-result">
            <span className="v3-ch10-mv-label">{marketValue.sphere_name}</span>
            <span className="v3-ch10-mv-value">
              Market value = {minutes(marketValue.value)} per unit ({CASE_LABEL[marketValue.case]})
            </span>
            <span className="v3-ch10-mv-range">
              best {marketValue.best_qty.toLocaleString("en-GB")} × {minutes(marketValue.best_condition_value)} + average{" "}
              {marketValue.bulk_qty.toLocaleString("en-GB")} × {minutes(marketValue.bulk_condition_value)} + worst{" "}
              {marketValue.worst_qty.toLocaleString("en-GB")} × {minutes(marketValue.worst_condition_value)} ={" "}
              {minutes(marketValue.total_value)} for {marketValue.total_qty.toLocaleString("en-GB")} units
            </span>
          </div>
        )}
      </section>
    </div>
  );
}
