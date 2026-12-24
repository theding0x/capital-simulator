import type { CirculationSnapshot, FieldCapital, MoneyYear } from "../types";
import { formatBP, formatPence, formatPenceShort } from "./animation";
import { accumulatedPence } from "./Reproduction";
import { YearPlot } from "./YearPlot";

const LAYERS: { key: "purchase_pence" | "wear_pence" | "awaiting_pence" | "hoard_pence"; tone: string; label: string }[] = [
  { key: "purchase_pence", tone: "mt-purchase", label: "purchase money" },
  { key: "wear_pence", tone: "mt-wear", label: "wear fund" },
  { key: "awaiting_pence", tone: "mt-awaiting", label: "waiting for plant" },
  { key: "hoard_pence", tone: "mt-hoard", label: "hoards" },
];
const held = (y: MoneyYear) => LAYERS.reduce((t, l) => t + y[l.key], 0);

/** Vol II · Ch. 2, 8, 15, 17: the money that capitals must hold, and who spends the surplus-value. */
export function MoneyTied({
  circulation: c,
  capitals,
  interest,
}: {
  circulation: CirculationSnapshot;
  capitals: FieldCapital[];
  /** The year's interest; without any, there is none to be lower. */
  interest: number;
}) {
  const years = c.money_series;
  if (years.length === 0 || capitals.length === 0) return null;

  const now = years[years.length - 1];
  const slots = Math.max(years.length, 12); // room for a run that has only begun
  const bar = 100 / slots;
  const top = Math.max(...years.map(held), 1) * 1.1;
  const crises = years.filter((y) => y.crisis);

  const profit = capitals.reduce((t, k) => t + k.profit_pence, 0);
  const rent = capitals.reduce((t, k) => t + k.rent_pence, 0);
  const accumulated = accumulatedPence(capitals, c.accumulation_rate_bp);
  const surplus = profit + rent;
  const uses = [
    { label: "consumed by capitalists", pence: profit - accumulated, tone: "mt-capitalists" },
    { label: "consumed by landlords", pence: rent, tone: "mt-landlords" },
    { label: "accumulated", pence: accumulated, tone: "mt-accumulated" },
  ];
  const reserve = now.wear_pence + now.awaiting_pence;

  return (
    <section className="gr-card" data-testid="money-tied">
      <div className="strat-eyebrow">Vol II &middot; Ch. 2, 8, 15, 17 &mdash; money tied up and set free</div>
      <h3 className="strat-h">Part of every capital must lie as money</h3>
      <p className="strat-gloss">
        Money to buy materials and labour-power must be at hand while buying goes on. The value that plant gives up is
        gathered in a wear fund until the plant is replaced, and accumulated profit waits in hoards until it is
        invested. While it waits, it is <em>&ldquo;latent money-capital&rdquo;</em> (Ch. 2).
      </p>

      <YearPlot
        label="The money held by all capitals, year by year"
        from={years[0].period - 0.5}
        to={years[0].period + slots - 0.5}
        max={top}
        periods={years.map((y) => y.period)}
        format={formatPenceShort}
        height={200}
        marks={crises.map((y) => ({ period: y.period, value: 0 }))}
        readout={(i) => (
          <>
            <span>year {years[i].period}</span>
            {LAYERS.map((l) => (
              <span key={l.key}>
                <i className={`gr-sw ${l.tone}`} /> {l.label} {formatPence(years[i][l.key])}
              </span>
            ))}
            {crises.length > 0 && (
              <span>
                <i className="yp-mark-key" /> {years[i].crisis ? "a year of crisis" : "marks a crisis"}
              </span>
            )}
          </>
        )}
      >
        {years.map((y, i) => {
          let under = 0;
          return (
            <g key={y.period}>
              {LAYERS.map((l) => {
                const size = (y[l.key] / top) * 100;
                under += size;
                return <rect key={l.key} className={l.tone} x={(i + 0.12) * bar} width={bar * 0.76} y={100 - under} height={size} />;
              })}
            </g>
          );
        })}
      </YearPlot>
      <p className="gr-note">
        The wear fund grows as the plant ages, and is spent when plant is replaced. After a crisis, what the scrapped
        plant had already given back waits for a year, and so does the money for plant that is not to be had. Now {formatPence(reserve)} waits to replace plant, and{" "}
        {formatPence(now.hoard_pence)} lies in hoards. On this page banks lend the hoards and the year&rsquo;s
        accumulation, but not the wear fund.{" "}
        {interest >= 50 &&
          `If they lent it too, interest would as a rule be ${reserve > 2 * (now.hoard_pence + accumulated) ? "much " : ""}lower.`}
      </p>

      <h4 className="pc-h">Set free</h4>
      <p className="gr-note mt-first">
        If every trade sold its goods ten days sooner, or at once where it now takes less,{" "}
        <b>{formatPence(c.freed_by_ten_days_pence)}</b> would leave the circuit as money, once and for all, with no
        less produced. Marx speaks of <em>&ldquo;a plethora brought about by the mere contraction of the period of
        turnover&rdquo;</em> (Ch. 15). Nothing new has been created: the same production needs a smaller advance.
      </p>

      <h4 className="pc-h">Where does the money come from that buys the surplus?</h4>
      <p className="gr-note mt-first">
        Capitalists draw more from circulation than they advanced to it. Yet <em>&ldquo;it is the capitalist class
        itself that throws the money into circulation&rdquo;</em> which realises the surplus-value (Ch. 17). This is
        how the year&rsquo;s {formatPence(surplus)} are used:
      </p>
      {surplus > 0 && (
        <div className="gr-bar mt-uses" aria-hidden="true">
          {uses.filter((u) => u.pence > 0).map((u) => (
            <div
              key={u.label}
              className={`gr-seg ${u.tone}`}
              style={{ width: `${(u.pence / surplus) * 100}%` }}
              title={`${u.label} ${formatPence(u.pence)}`}
            />
          ))}
        </div>
      )}
      <div className="gr-legend">
        {uses.map((u) => (
          <span key={u.label}>
            <i className={`gr-sw ${u.tone}`} /> {u.label} {formatPence(u.pence)}
            {surplus > 0 && `, ${formatBP((u.pence / surplus) * 10000)}`}
          </span>
        ))}
      </div>
      <p className="gr-note">
        {hoarding(accumulated, c.hoarded_pence, now.crisis)} Goods need the same money to circulate whether or not they
        contain surplus-value: <em>&ldquo;The problem itself therefore does not exist&rdquo;</em> (Ch. 17). What remains
        is the question where money as such comes from. It comes from the producers of gold, or is replaced by credit.
        The run shows neither.
      </p>
      <p className="gr-links">
        Work the examples: <a href="#/chapters/v2-ch15">Ch. 15, the effects of a change of prices</a>
        <a href="#/chapters/v2-ch17">Ch. 17, the circulation of surplus-value</a>
      </p>
    </section>
  );
}

/** What becomes of the year's accumulation: `hoarded` is net of what the hoards give out. */
function hoarding(accumulated: number, hoarded: number, crisis: boolean): string {
  if (crisis) return "This is a year of crisis, in which nothing is invested and all that is accumulated is hoarded.";
  if (hoarded >= 50)
    return `Of the sum accumulated ${formatPence(accumulated - hoarded)} is spent on means of production and labour-power, and ${formatPence(hoarded)} is added to the hoards on balance.`;
  if (hoarded <= -50)
    return `The hoards give out ${formatPence(-hoarded)} more this year than they take in, so more is spent on production than the year accumulates.`;
  return "The hoards take in as much this year as they give out.";
}
