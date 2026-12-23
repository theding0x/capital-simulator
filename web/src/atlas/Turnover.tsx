import type { FieldCapital, TurnoverDays } from "../types";
import { formatBP } from "./animation";

const PHASES: { key: keyof TurnoverDays; label: string }[] = [
  { key: "work", label: "labour at work" },
  { key: "nature", label: "natural processes" },
  { key: "stock", label: "materials in stock" },
  { key: "sell", label: "selling" },
  { key: "buy", label: "buying" },
];

const daysOf = (k: FieldCapital) => PHASES.reduce((t, p) => t + k.turnover_days[p.key], 0);

/** Vol II · Ch. 5–16: how long a capital is on its way, and what its speed does to
 *  the annual rate of surplus-value. */
export function Turnover({ capitals }: { capitals: FieldCapital[] }) {
  if (capitals.length === 0) return null;
  return (
    <>
      <TimeOfCapital capitals={capitals} />
      <TurnoverLadder capitals={capitals} />
    </>
  );
}

function TimeOfCapital({ capitals }: { capitals: FieldCapital[] }) {
  const rows = [...capitals].sort((a, b) => daysOf(a) - daysOf(b) || a.id.localeCompare(b.id));
  const longest = Math.max(...rows.map(daysOf), 1);
  return (
    <section className="gr-card" data-testid="time-of-capital">
      <div className="strat-eyebrow">Vol II &middot; Ch. 5, 12&ndash;14 &mdash; time of production, time of circulation</div>
      <h3 className="strat-h">The time of a capital</h3>
      <p className="strat-gloss">
        Each bar is one turnover of the circulating capital, in days. Only while{" "}
        <span className="g">labour is at work</span> does it create value. While hides tan, beer ferments
        or materials lie in stock, it is <span className="l">in production without producing value</span>;
        while the product is sold and new means are bought, it is in circulation.{" "}
        <em>&ldquo;Time of circulation and time of production mutually exclude each other&rdquo;</em> (Ch. 5).
      </p>
      <div className="gr-legend">
        {PHASES.map((p) => (
          <span key={p.key}>
            <i className={`gr-sw tm-${p.key}`} /> {p.label}
          </span>
        ))}
      </div>
      <ul className="tm-rows">
        {rows.map((k) => {
          const total = daysOf(k);
          const parts = PHASES.filter((p) => k.turnover_days[p.key] > 0);
          const text = parts.map((p) => `${p.label} ${k.turnover_days[p.key]}`).join(", ");
          return (
            <li key={k.id} title={`${k.name}, ${total} days: ${text}`}>
              <span className="tm-name">{k.name}</span>
              <span className="tm-total">{total} days</span>
              <div className="tm-track" role="img" aria-label={`${k.name}, ${total} days: ${text}`}>
                <div className="tm-bar" style={{ width: `${(total / longest) * 100}%` }}>
                  {parts.map((p) => {
                    const days = k.turnover_days[p.key];
                    return (
                      <div key={p.key} className={`tm-seg tm-${p.key}`} style={{ flexGrow: days }}>
                        {days / longest >= 0.045 ? days : ""}
                      </div>
                    );
                  })}
                </div>
              </div>
            </li>
          );
        })}
      </ul>
      <p className="gr-note">
        How each turnover divides is an assumption. The selling days fix how much capital the merchants hold
        and how many bills fall due; the other days enter no calculation. Marx gives two of
        the figures: a locomotive takes three months to build (Ch. 12), and tanning by the newer method one
        and a half to two months (Ch. 13). The length of the turnover does count: it settles how much
        capital must be advanced.
      </p>
      <p className="gr-links">
        Work the examples: <a href="#/chapters/v2-ch05">Ch. 5, time of circulation</a>
        <a href="#/chapters/v2-ch12">Ch. 12, the working period</a>
        <a href="#/chapters/v2-ch13">Ch. 13, time of production</a>
      </p>
    </section>
  );
}

function TurnoverLadder({ capitals }: { capitals: FieldCapital[] }) {
  const rows = [...capitals].sort((a, b) => b.turnover_number - a.turnover_number || a.id.localeCompare(b.id));
  const top = Math.max(...rows.map((k) => k.annual_surplus_rate_bp), 1);
  const byRate = [...rows].sort((a, b) => a.surplus_rate_bp - b.surplus_rate_bp);
  const least = byRate[0];
  const outrun = rows.filter(
    (k) => k.surplus_rate_bp > least.surplus_rate_bp && k.annual_surplus_rate_bp < least.annual_surplus_rate_bp,
  );
  const slow = outrun[outrun.length - 1];
  return (
    <section className="gr-card" data-testid="turnover-ladder">
      <div className="strat-eyebrow">Vol II &middot; Ch. 9, 16 &mdash; the turnover of variable capital</div>
      <h3 className="strat-h">The same wages, advanced again and again</h3>
      <p className="strat-gloss">
        The quicker a capital turns over, the less it must advance to pay the year&rsquo;s wages, and the
        higher its <span className="g">annual rate of surplus-value</span>, s&prime; &times; n. It is as if
        circulation itself were <em>&ldquo;a mystic source of self-expansion&rdquo;</em> (Ch. 5). Read beside
        it s&prime;, the degree to which the workers are exploited, which the speed of turnover does not
        change.
      </p>
      <div className="gr-scroll">
        <table className="gr-table">
          <thead>
            <tr>
              <th scope="col">Trade</th>
              <th scope="col">Turnovers a year, n</th>
              <th scope="col">s&prime;</th>
              <th scope="col">s&prime; &times; n</th>
              <th scope="col" className="gr-plot-h">
                <span>0%</span>
                <span>{formatBP(top)}</span>
              </th>
              <th scope="col">Whole capital, plant included</th>
            </tr>
          </thead>
          <tbody className="tl-body">
            {rows.map((k) => (
              <tr key={k.id}>
                <th scope="row">{k.name}</th>
                <td>{k.turnover_number}</td>
                <td>{formatBP(k.surplus_rate_bp)}</td>
                <td>{formatBP(k.annual_surplus_rate_bp)}</td>
                <td className="gr-plot" title={`${k.name}: s′ ${formatBP(k.surplus_rate_bp)}, over the year ${formatBP(k.annual_surplus_rate_bp)}`}>
                  <div className="tl-track">
                    <i className="tl-year" style={{ width: `${(k.annual_surplus_rate_bp / top) * 100}%` }} />
                    <i className="tl-once" style={{ width: `${(k.surplus_rate_bp / top) * 100}%` }} />
                  </div>
                </td>
                <td>{k.total_pence > 0 ? (k.cost_price_pence / k.total_pence).toFixed(2) : "0.00"} a year</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <div className="gr-legend">
        <span>
          <i className="gr-sw tl-once" /> s&prime;, in one turnover
        </span>
        <span>
          <i className="gr-sw tl-year" /> added by the other turnovers of the year
        </span>
      </div>
      <p className="gr-note">
        {slow && (
          <>
            Of these trades {least.name} has the lowest s&prime;, {formatBP(least.surplus_rate_bp)}, yet over
            the year it shows {formatBP(least.annual_surplus_rate_bp)}, against{" "}
            {formatBP(slow.annual_surplus_rate_bp)} for {slow.name}.{" "}
          </>
        )}
        Counted with its plant, which lasts ten years, no capital turns over so quickly: the last column is
        the year&rsquo;s cost-price over the whole capital advanced (Ch. 9).
      </p>
      <p className="gr-links">
        Work the examples: <a href="#/chapters/v2-ch09">Ch. 9, the aggregate turnover</a>
        <a href="#/chapters/v2-ch16">Ch. 16, the turnover of variable capital</a>
      </p>
    </section>
  );
}
