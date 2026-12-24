import { useEffect, useState } from "react";
import type { AggregateVitals, FieldCapital } from "../types";
import { api } from "../api";
import { formatBP, formatPence } from "./animation";
import { jumpTo } from "./jump";
import { Lever } from "./Levers";

/** One capital, or the total social capital, as both readings need it. */
interface Advance {
  name: string;
  c: number;
  v: number;
  s: number;
  advanced: number;
  received: number; // the profit drawn, after rent and equalisation
  rent: number; // paid out of its product to landowners
}

const ALL = "The total social capital";

const ratioBP = (part: number, whole: number) => (whole > 0 ? (part / whole) * 10000 : 0);
/** A difference in pounds with its sign; under half a pound it reads £0. */
const signed = (pence: number) =>
  Math.abs(pence) < 50 ? "£0" : (pence < 0 ? "−" : "+") + formatPence(Math.abs(pence));
const width = (part: number, whole: number) => `${whole > 0 ? (part / whole) * 100 : 0}%`;

/** Vol III · Ch. 1–12: surplus-value takes the form of profit, and the rates of
 *  profit of the several trades form a general rate. */
export function GeneralRate({ capitals, aggregate }: { capitals: FieldCapital[]; aggregate: AggregateVitals }) {
  const [selected, setSelected] = useState<string | null>(null);
  if (capitals.length === 0) return null;

  const one = capitals.find((k) => k.id === selected);
  const sum = (pick: (k: FieldCapital) => number) => capitals.reduce((total, k) => total + pick(k), 0);
  const shown: Advance = one
    ? { name: one.name, c: one.constant_pence, v: one.variable_pence, s: one.surplus_pence, advanced: one.total_pence, received: one.profit_pence, rent: one.rent_pence }
    : {
        name: ALL,
        c: sum((k) => k.constant_pence),
        v: sum((k) => k.variable_pence),
        s: aggregate.surplus_pence,
        advanced: aggregate.total_social_capital_pence,
        received: sum((k) => k.profit_pence),
        rent: sum((k) => k.rent_pence),
      };

  return (
    <>
      <ProfitForm shown={shown} afterRentBP={aggregate.avg_rate_of_profit_bp} onClear={one ? () => setSelected(null) : undefined} />
      <Equalisation
        capitals={capitals}
        aggregate={aggregate}
        selected={selected}
        onSelect={(id) => setSelected((was) => (was === id ? null : id))}
      />
    </>
  );
}

/** Ch. 1–7: one bar read twice. */
function ProfitForm({ shown, afterRentBP, onClear }: { shown: Advance; afterRentBP: number; onClear?: () => void }) {
  const { c, v, s, advanced, received, rent } = shown;
  const value = c + v + s;
  return (
    <section className="gr-card" data-testid="profit-form">
      <div className="strat-eyebrow">Vol III &middot; Ch. 1&ndash;7 &mdash; from surplus-value to profit</div>
      <h3 className="strat-h">One product, read twice</h3>
      <p className="strat-gloss">
        The value of the product does not change. In the second reading constant and variable capital
        merge into the cost-price, and the surplus-value, measured against the whole capital advanced,
        appears as its offspring: profit. Surplus-value and its rate are{" "}
        <em>&ldquo;the invisible and unknown essence that wants investigating&rdquo;</em> (Ch. 2).
      </p>
      <div className="gr-subject">
        <b>{shown.name}</b>
        {onClear && (
          <button type="button" className="gr-clear" onClick={onClear}>
            show all capitals
          </button>
        )}
      </div>

      <Reading
        title="As produced"
        rate="s ÷ v, the rate of surplus-value"
        rateBP={ratioBP(s, v)}
        parts={[
          { label: "constant capital", pence: c, tone: "c" },
          { label: "variable capital", pence: v, tone: "v" },
          { label: "surplus-value", pence: s, tone: "s" },
        ]}
        value={value}
      />
      <Reading
        title="As it appears"
        rate={`profit ÷ ${formatPence(advanced)} advanced, the rate of profit`}
        rateBP={ratioBP(s, advanced)}
        parts={[
          { label: "cost-price", pence: c + v, tone: "k" },
          { label: "profit", pence: s, tone: "s" },
        ]}
        value={value}
      />
      {Math.abs(received - s) >= 50 && (
        <p className="gr-note">
          {onClear ? (
            <>
              This is the product at its value, with its surplus-value not yet divided. At the price it
              fetches, this capital draws {formatPence(received)} of profit
              {rent > 0 && <>, and {formatPence(rent)} goes to landowners as rent</>}, as the table below shows.
            </>
          ) : (
            <>
              The surplus-value is not yet divided here. Landowners receive {formatPence(rent)} of it as rent.
              Capitals draw the remaining {formatPence(received)}, which is {formatBP(afterRentBP)} of what they advanced.
            </>
          )}
        </p>
      )}
    </section>
  );
}

interface Part {
  label: string;
  pence: number;
  tone: "c" | "v" | "s" | "k" | "m" | "r" | "i" | "e";
}

/** One bar divided into its parts, with a rate; a null rate is absent. */
export function Reading(props: { title: string; rate: string; rateBP: number | null; parts: Part[]; value: number }) {
  return (
    <div className="gr-reading">
      <div className="gr-reading-head">
        <span>{props.title}</span>
        <span className="gr-rate">
          <b>{props.rateBP === null ? "–" : formatBP(props.rateBP)}</b> {props.rate}
        </span>
      </div>
      <div className="gr-bar" aria-hidden="true">
        {props.parts.filter((p) => p.pence > 0).map((p) => (
          <div
            key={p.label}
            className={`gr-seg ${p.tone}`}
            style={{ width: width(p.pence, props.value) }}
            title={`${p.label} ${formatPence(p.pence)}`}
          />
        ))}
      </div>
      <div className="gr-legend">
        {props.parts.map((p) => (
          <span key={p.label}>
            <i className={`gr-sw ${p.tone}`} /> {p.label} {formatPence(p.pence)}
          </span>
        ))}
      </div>
    </div>
  );
}

interface EqualisationProps {
  capitals: FieldCapital[];
  aggregate: AggregateVitals;
  selected: string | null;
  onSelect: (id: string) => void;
}

/** Ch. 8–12: each trade's own rate of profit, and the rate it receives. */
function Equalisation({ capitals, aggregate, selected, onSelect }: EqualisationProps) {
  const applied = aggregate.capital_mobility_bp;
  const [mobility, setMobility] = useState(applied);
  // Follow the server, whose run may have started afresh.
  useEffect(() => setMobility(applied), [applied]);
  const general = aggregate.avg_rate_of_profit_bp;
  const full = applied >= 10000;
  const rows = capitals
    .map((k) => ({
      ...k,
      composition: k.variable_pence > 0 ? k.constant_pence / k.variable_pence : Infinity,
      own: ratioBP(k.surplus_pence, k.total_pence),
      received: ratioBP(k.profit_pence, k.total_pence),
      value: k.cost_price_pence + k.surplus_pence,
      price: k.cost_price_pence + k.profit_pence + k.rent_pence,
    }))
    .sort((a, b) => a.composition - b.composition || a.id.localeCompare(b.id));
  const top = Math.max(...rows.map((r) => Math.max(r.own, r.received)), general, 1) * 1.04;
  const values = rows.reduce((t, r) => t + r.value, 0);
  const prices = rows.reduce((t, r) => t + r.price, 0);
  const profits = rows.reduce((t, r) => t + r.profit_pence, 0);
  const rents = rows.reduce((t, r) => t + r.rent_pence, 0);

  return (
    <section className="gr-card" data-testid="general-rate">
      <div className="strat-eyebrow">Vol III &middot; Ch. 8&ndash;12 &mdash; the general rate forms</div>
      <h3 className="strat-h">Unequal rates, one average</h3>
      <p className="strat-gloss">
        Each trade produces surplus-value at its own rate on its capital.{" "}
        {full ? (
          <>
            Competition redistributes what rent leaves of the total, so that equal capitals draw equal
            profits, whatever they produced. The commodities then sell not at their values but at{" "}
            <span className="g">prices of production</span>: cost-price plus the general rate on the
            capital advanced. The price of the farm&rsquo;s product also contains the rent, which goes to landowners.
          </>
        ) : applied > 0 ? (
          <>
            Competition redistributes what rent leaves of the total only in part, so that the rates received
            stop short of the general rate, and prices go only part of the way to{" "}
            <span className="g">prices of production</span>. The price of the farm&rsquo;s product also
            contains the rent, which goes to landowners.
          </>
        ) : (
          <>
            Competition redistributes nothing: each capital keeps the surplus-value it produced, less its part of
            the rent, and equal capitals draw unequal profits. Only differential rent, which
            all trades bear, still parts the prices from the values.
          </>
        )}
      </p>

      <div className="gr-legend">
        <span>
          <i className="gr-dot own" /> own rate, s &divide; capital advanced
        </span>
        <span>
          <i className="gr-dot got" /> rate received, after rent
        </span>
        <span>
          <i className="gr-rule" /> general rate after rent, {formatBP(general)}
        </span>
      </div>

      <div className="gr-scroll">
        <table className="gr-table">
          <thead>
            <tr>
              <th scope="col">Trade</th>
              <th scope="col">c/v</th>
              <th scope="col">Own rate</th>
              <th scope="col">Received</th>
              <th scope="col" className="gr-plot-h">
                <span>0%</span>
                <span>{formatBP(top)}</span>
              </th>
              <th scope="col">Value</th>
              <th scope="col">Rent</th>
              <th scope="col">Price</th>
              <th scope="col">Difference</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((r) => (
              <tr key={r.id} className={r.id === selected ? "on" : ""} onClick={() => onSelect(r.id)}>
                <th scope="row">
                  <button type="button" aria-pressed={r.id === selected}>
                    {r.name}
                  </button>
                </th>
                <td>{Number.isFinite(r.composition) ? r.composition.toFixed(1) : "—"}</td>
                <td>{formatBP(r.own)}</td>
                <td>{formatBP(r.received)}</td>
                <td className="gr-plot" title={`${r.name}: own rate ${formatBP(r.own)}, receives ${formatBP(r.received)}`}>
                  <div className="gr-track">
                    <i className="gr-general" style={{ left: width(general, top) }} />
                    <i
                      className="gr-link"
                      style={{
                        left: width(Math.min(r.own, r.received), top),
                        width: width(Math.abs(r.own - r.received), top),
                      }}
                    />
                    <i className="gr-dot own" style={{ left: width(r.own, top) }} />
                    <i className="gr-dot got" style={{ left: width(r.received, top) }} />
                  </div>
                </td>
                <td>{formatPence(r.value)}</td>
                <td>{r.rent_pence > 0 ? formatPence(r.rent_pence) : "–"}</td>
                <td>{formatPence(r.price)}</td>
                <td>{signed(r.price - r.value)}</td>
              </tr>
            ))}
          </tbody>
          <tfoot>
            <tr>
              <th scope="row">All {rows.length}</th>
              <td>{(sumOf(rows, "constant_pence") / Math.max(sumOf(rows, "variable_pence"), 1)).toFixed(1)}</td>
              <td>{formatBP(aggregate.surplus_rate_on_capital_bp)}</td>
              <td>{formatBP(ratioBP(profits, aggregate.total_social_capital_pence))}</td>
              <td />
              <td>{formatPence(values)}</td>
              <td>{formatPence(rents)}</td>
              <td>{formatPence(prices)}</td>
              <td>{signed(prices - values)}</td>
            </tr>
          </tfoot>
        </table>
      </div>

      <p className="gr-note">
        Price = cost-price + profit + rent. &Sigma; prices {prices === values ? "=" : "≠"} &Sigma; values, and &Sigma;
        profit {formatPence(profits)} + &Sigma; rent {formatPence(rents)}{" "}
        {profits + rents === aggregate.surplus_pence ? "=" : "≠"} &Sigma; surplus-value {formatPence(aggregate.surplus_pence)}.
        The trades&rsquo; own rates differ with the composition of the capitals, with their turnover, and with each
        trade&rsquo;s own rate of surplus-value, which Ch. 9 assumes to be equal. Choose a trade to read its product in the bars
        above. Figures are rounded to the pound.
      </p>

      <div className="gr-lever">
        <Lever
          label="Mobility of capital"
          sub="0%: each trade keeps its own · 100%: sale at prices of production"
          value={mobility}
          display={`${mobility / 100}%`}
          min={0}
          max={10000}
          step={500}
          testId="lever-mobility"
          onChange={(v) => {
            setMobility(v);
            void api.setObservatoryLevers({ capital_mobility_bp: v }).catch(() => setMobility(applied));
          }}
        />
        <p>
          Capital succeeds in this equalisation{" "}
          <em>
            &ldquo;to a greater or lesser degree, depending on the extent of capitalist development&rdquo;
          </em>{" "}
          (Ch. 10). The lever sets that degree. It also sets how far new capital leaves the department
          that earned it and follows sales instead: see <button type="button" className="rp-jump" onClick={jumpTo("trades-drift")}>The trades drift apart</button>{" "}
          in Volume II. Profits are equalised by the lever directly, not through that movement.
        </p>
      </div>

      <p className="gr-links">
        Work the examples: <a href="#/chapters/v3-ch08">Ch. 8, compositions</a>
        <a href="#/chapters/v3-ch09">Ch. 9, prices of production</a>
        <a href="#/chapters/v3-ch10">Ch. 10, equalisation</a>
      </p>
    </section>
  );
}

function sumOf(rows: FieldCapital[], key: "constant_pence" | "variable_pence"): number {
  return rows.reduce((t, r) => t + r[key], 0);
}
