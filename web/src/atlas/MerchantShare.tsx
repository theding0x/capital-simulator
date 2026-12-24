import type { AggregateVitals, DistributionSnapshot, FieldCapital } from "../types";
import { formatBP, formatPence } from "./animation";
import { Reading } from "./GeneralRate";

const ratioBP = (part: number, whole: number) => (whole > 0 ? (part / whole) * 10000 : 0);
/** A share too small for one decimal. */
const fine = (bp: number) => `${(bp / 100).toFixed(2)}%`;

interface MerchantShareProps {
  distribution: DistributionSnapshot;
  capitals: FieldCapital[];
  aggregate: AggregateVitals;
}

/** Vol III · Ch. 16–18: the merchant's part of the capital, of the profit and of the price. */
export function MerchantShare({ distribution: d, capitals, aggregate }: MerchantShareProps) {
  if (capitals.length === 0) return null;
  const advanced = aggregate.total_social_capital_pence;
  const rent = d.trinity.rent_pence;
  const profit = aggregate.surplus_pence - rent;
  const price = aggregate.cost_price_pence + aggregate.surplus_pence;
  const merchants = { capital: d.merchant_capital_pence, profit: d.merchant_profit_pence };
  const producers = { capital: advanced - merchants.capital, profit: profit - merchants.profit };
  const full = aggregate.capital_mobility_bp >= 10000;
  const rows = capitals
    .map((k) => {
      const days = k.turnover_days.sell;
      return {
        id: k.id,
        name: k.name,
        days,
        turnovers: days > 0 ? 360 / days : Infinity,
        capital: k.merchant_capital_pence,
        profit: k.merchant_profit_pence,
        // On what the merchant pays: the cost-price, the producer's profit and the farm's rent.
        added: ratioBP(k.merchant_profit_pence, k.cost_price_pence + k.profit_pence + k.rent_pence - k.merchant_profit_pence),
      };
    })
    .sort((a, b) => b.turnovers - a.turnovers || a.name.localeCompare(b.name));
  const top = Math.max(...rows.map((r) => r.added), 0.01);

  return (
    <section className="gr-card" data-testid="merchant-share">
      <div className="strat-eyebrow">Vol III &middot; Ch. 16&ndash;18 &mdash; merchant&rsquo;s capital</div>
      <h3 className="strat-h">The merchant sells, and draws a share</h3>
      <p className="strat-gloss">
        In pure buying and selling, merchant&rsquo;s capital <em>&ldquo;creates neither value nor surplus-value, but acts as middleman in their
        realisation&rdquo;</em> (Ch. 17). It takes its share of the profit all the same. The producers sell to the merchants below
        value, and the merchants&rsquo; profit is the part of the surplus-value which they give up.
        {profit <= 0 && " This year no profit is left to share."}
      </p>
      <Reading
        title="The price of the year’s product"
        rate="of it is merchant’s profit"
        rateBP={ratioBP(merchants.profit, price)}
        parts={[
          { label: "cost-price", pence: aggregate.cost_price_pence, tone: "k" },
          { label: "producers’ profit", pence: producers.profit, tone: "s" },
          { label: "merchants’ profit", pence: merchants.profit, tone: "m" },
          { label: "rent", pence: rent, tone: "r" },
        ]}
        value={price}
      />

      <div className="gr-scroll">
        <table className="gr-table">
          <thead>
            <tr>
              <th scope="col">Capital</th>
              <th scope="col">Advanced</th>
              <th scope="col">Profit after rent</th>
              <th scope="col">Rate of profit</th>
            </tr>
          </thead>
          <tbody className="tl-body">
            <tr>
              <th scope="row">Producers</th>
              <td>{formatPence(producers.capital)}</td>
              <td>{formatPence(producers.profit)}</td>
              <td>{formatBP(ratioBP(producers.profit, producers.capital))}</td>
            </tr>
            <tr>
              <th scope="row">Merchants</th>
              <td>{formatPence(merchants.capital)}</td>
              <td>{formatPence(merchants.profit)}</td>
              <td>{formatBP(ratioBP(merchants.profit, merchants.capital))}</td>
            </tr>
          </tbody>
          <tfoot>
            <tr>
              <th scope="row">Together</th>
              <td>{formatPence(advanced)}</td>
              <td>{formatPence(profit)}</td>
              <td>{formatBP(aggregate.avg_rate_of_profit_bp)}</td>
            </tr>
          </tfoot>
        </table>
      </div>
      <p className="gr-note">
        On the producers&rsquo; capital alone, the same profit after rent would be {formatBP(d.producers_rate_bp)}. This does not
        mean that the merchant lowers the rate by existing. In Marx&rsquo;s example 180 on 900 is 20%, and with a
        merchant&rsquo;s 100 it is 18%; but without the merchant the producers would need 1,100 to do the selling
        themselves, and would earn 16 4/11%.
        {!full &&
          " While capital is not fully mobile, each merchant shares the rate of the trade served, so merchants and producers as a whole draw unequal rates."}
      </p>

      <h4 className="pc-h">What the merchant adds to the price, by trade</h4>
      <div className="gr-scroll" tabIndex={0} role="region" aria-label="What the merchant adds to the price, by trade">
        <table className="gr-table">
          <thead>
            <tr>
              <th scope="col">Trade</th>
              <th scope="col">Added to the price paid</th>
              <th scope="col">Days to sell</th>
              <th scope="col">Merchant&rsquo;s turnovers a year</th>
              <th scope="col">Merchant&rsquo;s capital</th>
              <th scope="col">Profit</th>
              <th scope="col" className="gr-plot-h">
                <span>0%</span>
                <span>{fine(top)}</span>
              </th>
            </tr>
          </thead>
          <tbody className="tl-body">
            {rows.map((r) => (
              <tr key={r.id}>
                <th scope="row">{r.name}</th>
                <td>{fine(r.added)}</td>
                <td>{r.days}</td>
                <td>{Number.isFinite(r.turnovers) ? r.turnovers.toFixed(r.turnovers < 10 ? 1 : 0) : "–"}</td>
                <td>{formatPence(r.capital)}</td>
                <td>{formatPence(r.profit)}</td>
                <td className="gr-plot">
                  <div className="tl-track">
                    <i className="cr-merchant" style={{ width: `${(r.added / top) * 100}%` }} />
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="gr-note">
        The oftener the merchant&rsquo;s capital turns over, the less each sale must add for the same
        yearly rate of profit (Ch. 18). {!full && "Here the rates still differ from trade to trade, and that breaks the order. "}
        Marx reckons that capital at the purchase price;
        here it is counted at the cost of materials and wages, which makes the additions somewhat smaller. The merchant who
        buys from the farm also pays its rent in the price. The days to sell are assumptions.
      </p>
      <p className="gr-note">
        The merchant&rsquo;s clerks add no value either, but their unpaid labour enables the merchant{" "}
        <em>&ldquo;to appropriate surplus-value&rdquo;</em> (Ch. 17). Their wages and the merchant&rsquo;s other costs are not
        simulated.
      </p>
      <p className="gr-links">
        Work the examples: <a href="#/chapters/v3-ch16">Ch. 16, commercial capital</a>
        <a href="#/chapters/v3-ch17">Ch. 17, commercial profit</a>
        <a href="#/chapters/v3-ch18">Ch. 18, the merchant&rsquo;s turnover</a>
      </p>
    </section>
  );
}
