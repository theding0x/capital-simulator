import { useState } from "react";
import type { AggregateVitals, DistributionSnapshot } from "../types";
import { formatBP, formatPence } from "./animation";

type Tone = "v" | "i" | "e" | "r";

interface Revenue {
  label: string;
  pence: number;
  tone: Tone;
  holder: number; // index into HOLDERS
}

/** Who receives, and the "source" from which the revenue seems to grow. */
const HOLDERS = [
  { class: "Wage-labourers", property: "their labour-power", source: "Labour" },
  { class: "Capitalists", property: "capital", source: "Capital" },
  { class: "Landowners", property: "land", source: "Land" },
];

const share = (part: number, whole: number) => (whole > 0 ? (part / whole) * 100 : 0);

/** Vol III · Ch. 48–52: the new value of the year, its revenues and their classes. */
export function Revenues({ distribution: d, aggregate }: { distribution: DistributionSnapshot; aggregate: AggregateVitals }) {
  const [appears, setAppears] = useState(false);
  const t = d.trinity;
  const created = t.wages_pence + aggregate.surplus_pence;
  const constant = aggregate.cost_price_pence - t.wages_pence;
  const product = constant + created;
  const revenues: Revenue[] = [
    { label: "wages", pence: t.wages_pence, tone: "v", holder: 0 },
    { label: "interest", pence: t.interest_pence, tone: "i", holder: 1 },
    { label: "profit of enterprise", pence: t.enterprise_pence, tone: "e", holder: 1 },
    { label: "rent", pence: t.rent_pence, tone: "r", holder: 2 },
  ];

  return (
    <section className="gr-card" data-testid="revenues">
      <div className="strat-eyebrow">Vol III &middot; Ch. 48&ndash;52 &mdash; revenues and their sources</div>
      <h3 className="strat-h">The same four sums, read in two directions</h3>
      <p className="strat-gloss">
        Every part of the new value of the year now has an owner. In the trinity formula each part appears to
        spring from a source of its own. Marx calls this{" "}
        <em>&ldquo;an enchanted, perverted, topsy-turvy world&rdquo;</em> (Ch. 48).
      </p>

      <div className="rv-switch" role="group" aria-label="Read the revenues">
        <button type="button" aria-pressed={!appears} onClick={() => setAppears(false)}>
          as it is
        </button>
        <button type="button" aria-pressed={appears} onClick={() => setAppears(true)}>
          as it appears
        </button>
      </div>

      <Picture revenues={revenues} created={created} appears={appears} />

      <div aria-live="polite">
        {appears ? <AsItAppears /> : <AsItIs surplus={aggregate.surplus_pence} />}
      </div>
      <Exception distribution={d} surplus={aggregate.surplus_pence} />

      <h4 className="pc-h">Constant capital stands apart</h4>
      <div className="gr-bar" aria-hidden="true">
        <div className="gr-seg c" style={{ width: `${share(constant, product)}%` }} title={`constant capital ${formatPence(constant)}`} />
        <div className="gr-seg s" style={{ width: `${share(created, product)}%` }} title={`new value ${formatPence(created)}`} />
      </div>
      <div className="gr-legend">
        <span>
          <i className="gr-sw c" /> constant capital {formatPence(constant)}
        </span>
        <span>
          <i className="gr-sw s" /> new value {formatPence(created)}
        </span>
      </div>
      <p className="gr-note">
        The year&rsquo;s product is worth {formatPence(product)}. Of this, {formatPence(constant)} is the value of
        the materials and plant used up. Labour preserves it in the product but did not create it this year. It is
        nobody&rsquo;s income: it <em>&ldquo;forms no part of their revenues, but must be replaced in kind&rdquo;</em>{" "}
        (Ch. 49). So wages, profit and rent together cannot make up the value of the whole product.
        Figures are rounded to the pound.
      </p>

      <p className="gr-links">
        Work the examples: <a href="#/chapters/v3-ch48">Ch. 48, the trinity formula</a>
        <a href="#/chapters/v3-ch49">Ch. 49, the year&rsquo;s value</a>
        <a href="#/chapters/v3-ch50">Ch. 50, illusions of competition</a>
        <a href="#/chapters/v3-ch51">Ch. 51, distribution and production</a>
        <a href="#/chapters/v3-ch52">Ch. 52, classes</a>
      </p>

      <Classes revenues={revenues} created={created} />
    </section>
  );
}

/** The new value above, its four parts as a bar, and the classes or "sources" below. */
function Picture({ revenues, created, appears }: { revenues: Revenue[]; created: number; appears: boolean }) {
  let start = 0;
  const parts = revenues.map((r) => {
    const width = share(r.pence, created);
    const at = start + width / 2;
    start += width;
    return { ...r, width, at };
  });
  const drawn = parts.filter((p) => p.pence > 0);
  return (
    <div className="rv">
      <div className="rv-top">
        <span>{appears ? "The revenues seem to make up the value" : "The year’s living labour creates new value, v + s"}</span>
        <b>{formatPence(created)}</b>
      </div>
      <Arrows up={appears} lines={drawn.map((p) => ({ key: p.label, tone: p.tone, from: p.at, to: p.at }))} />
      <div className="gr-bar" aria-hidden="true">
        {drawn.map((p) => (
          <div key={p.label} className={`gr-seg ${p.tone}`} style={{ width: `${p.width}%` }} title={`${p.label} ${formatPence(p.pence)}`} />
        ))}
      </div>
      <Arrows
        up={appears}
        tall
        lines={drawn.map((p) => ({ key: p.label, tone: p.tone, from: p.at, to: arrival(p) }))}
      />
      <div className="rv-holders">
        {HOLDERS.map((h, i) => (
          <div key={h.class}>
            <b>{appears ? h.source : h.class}</b>
            <small>{appears ? "seems to yield" : `own ${h.property}`}</small>
            {revenues
              .filter((r) => r.holder === i)
              .map((r) => (
                <span key={r.label}>
                  <i className={`gr-sw ${r.tone}`} /> {r.label} <b>{formatPence(r.pence)}</b>
                </span>
              ))}
          </div>
        ))}
      </div>
    </div>
  );
}

/** Where the arrow of a revenue meets its box, in percent: capital has two. */
function arrival(r: Revenue): number {
  const middle = ((r.holder + 0.5) / HOLDERS.length) * 100;
  return middle + (r.tone === "i" ? -4 : r.tone === "e" ? 4 : 0);
}

interface Line {
  key: string;
  tone: Tone;
  from: number; // percent across, at the top
  to: number; // and at the bottom
}

/** Arrows between two rows, all downwards or all upwards. */
function Arrows({ lines, up, tall }: { lines: Line[]; up: boolean; tall?: boolean }) {
  return (
    <div className={"rv-arrows" + (tall ? " tall" : "") + (up ? " up" : "")} aria-hidden="true">
      <svg viewBox="0 0 100 100" preserveAspectRatio="none">
        {lines.map((l) => (
          <path key={l.key} className={l.tone} d={`M${l.from} 0C${l.from} 55 ${l.to} 45 ${l.to} 100`} />
        ))}
      </svg>
      {lines.map((l) => (
        <i key={l.key} className={l.tone} style={{ left: `${up ? l.from : l.to}%` }} />
      ))}
    </div>
  );
}

function AsItIs({ surplus }: { surplus: number }) {
  return (
    <p className="gr-note">
      Read downwards. Labour alone creates the new value. Wages return to the labourers a part of what they
      made; the rest, {formatPence(surplus)}, is surplus-value. Property in capital and in land creates
      none of it, but decides who receives it, as interest, profit of enterprise and rent. These relations of
      distribution are the <em>&ldquo;opposite side&rdquo;</em> of the relations of production (Ch. 51).
    </p>
  );
}

function AsItAppears() {
  return (
    <>
      <p className="gr-note">
        Read upwards. Labour bears wages, capital profit, land rent, and the value of the product seems put
        together from the three. No sum has changed, only the direction of the arrows.
      </p>
      <p className="gr-note">
        The formula has a second, purer form. Interest already counts as the fruit of capital as such, so profit of
        enterprise appears instead as the capitalist&rsquo;s own wage, <em>&ldquo;wages of superintendence of
        labour&rdquo;</em> (Ch. 23). What remains is capital &ndash; interest, land &ndash; ground-rent, labour &ndash; wages,
        and profit, the form of surplus-value that belongs to this mode of production,{" "}
        <em>&ldquo;is fortunately eliminated&rdquo;</em> (Ch. 48).
      </p>
    </>
  );
}

/** The years in which a part is missing. */
function Exception({ distribution: d, surplus }: { distribution: DistributionSnapshot; surplus: number }) {
  const { profit_pence: profit, enterprise_pence: enterprise } = d.trinity;
  let text = "";
  if (surplus <= 0) text = "This year the labourers add no more than their wages, and there is no surplus-value to divide.";
  else if (profit <= 0) text = "This year rent takes the whole surplus-value, and no profit is left.";
  else if (enterprise <= 0) text = "This year interest takes all the profit left after rent, and nothing remains as profit of enterprise.";
  else if (d.interest_pence <= 0) text = "This year there is no interest, and the whole profit counts as profit of enterprise.";
  return text ? <p className="gr-note">{text}</p> : null;
}

/** Ch. 52, as far as it goes. */
function Classes({ revenues, created }: { revenues: Revenue[]; created: number }) {
  return (
    <>
      <h4 className="pc-h">Classes</h4>
      <div className="gr-scroll" tabIndex={0} role="region" aria-label="The three classes and their revenues">
        <table className="gr-table">
          <thead>
            <tr>
              <th scope="col">Class</th>
              <th scope="col">Revenue</th>
              <th scope="col">Sum</th>
              <th scope="col">Share</th>
            </tr>
          </thead>
          <tbody className="tl-body">
            {HOLDERS.map((h, i) => {
              const own = revenues.filter((r) => r.holder === i);
              const sum = own.reduce((total, r) => total + r.pence, 0);
              return (
                <tr key={h.class}>
                  <th scope="row">{h.class}</th>
                  <td>{i === 1 ? "profit" : own[0].label}</td>
                  <td>{formatPence(sum)}</td>
                  <td>{formatBP(share(sum, created) * 100)}</td>
                </tr>
              );
            })}
          </tbody>
          <tfoot>
            <tr>
              <th scope="row">Together</th>
              <td />
              <td>{formatPence(created)}</td>
              <td>{formatBP(created > 0 ? 10000 : 0)}</td>
            </tr>
          </tfoot>
        </table>
      </div>
      <p className="gr-note">
        These are the <em>&ldquo;three big classes of modern society&rdquo;</em> (Ch. 52). Marx asks what makes them
        classes. At first glance it is <em>&ldquo;the identity of revenues and sources of revenue&rdquo;</em>. But then
        physicians and officials <em>&ldquo;would also constitute two classes&rdquo;</em>, and landowners would divide
        into owners of vineyards, farms, forests, mines and fisheries. His own answer is not given.
      </p>
      <p className="gr-note rv-end">[Here the manuscript breaks off.]</p>
    </>
  );
}
