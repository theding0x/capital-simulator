import type { CirculationSnapshot, DeptCVS, Department, FieldCapital, MarketYear } from "../types";
import { formatBP, formatPence, formatPenceShort, seriesArea, lineWithGaps } from "./animation";
import { jumpTo } from "./jump";
import { YearPlot, type YearMark } from "./YearPlot";

const DEPARTMENTS: { key: Department; makes: string }[] = [
  { key: "I", makes: "means of production" },
  { key: "II", makes: "means of consumption" },
];
const PARTS: { key: keyof DeptCVS; tone: string; label: string }[] = [
  { key: "c", tone: "c", label: "constant capital used up" },
  { key: "v", tone: "v", label: "wages" },
  { key: "s", tone: "s", label: "profit and rent" },
];
const FULL_PPM = 1_000_000;

const productOf = (k: FieldCapital) => k.cost_price_pence + k.profit_pence + k.rent_pence;
const inDepartment = (capitals: FieldCapital[], d: Department) => capitals.filter((k) => k.department === d);
const times = (ppm: number) => `${(ppm / FULL_PPM).toFixed(ppm < 9_950_000 ? 1 : 0)}×`;

interface Props {
  circulation: CirculationSnapshot;
  capitals: FieldCapital[];
}

/** Vol II · Ch. 20–21: the two departments, what they buy from each other, and how both keep pace. */
export function Reproduction({ circulation, capitals }: Props) {
  if (DEPARTMENTS.some((d) => inDepartment(capitals, d.key).length === 0)) return null;
  return (
    <>
      <TwoDepartments circulation={circulation} capitals={capitals} />
      <MadeAndBought circulation={circulation} />
      <TradesDrift circulation={circulation} capitals={capitals} />
    </>
  );
}

function TwoDepartments({ circulation: c, capitals }: Props) {
  const products = DEPARTMENTS.map((d) => ({ ...d, cvs: c.departments[d.key] }));
  const total = (p: DeptCVS) => p.c + p.v + p.s;
  const largest = Math.max(...products.map((p) => total(p.cvs)), 1);
  const sides = [
    { from: "I", to: "II", label: "Workers, capitalists and landlords of I buy consumption goods", pence: c.keystone_exchange_pence },
    { from: "II", to: "I", label: "Department II buys means of production", pence: c.dept_ii_constant_pence },
  ];
  const widest = Math.max(...sides.map((s) => s.pence), 1);
  const gap = c.dept_ii_constant_pence - c.keystone_exchange_pence;
  const opening = c.market_series.length === 1 && c.market_series[0].period === 0;
  const lead = c.called_for_share_bp - c.standing_share_bp;

  // The scale spans at least ten points, so that a small gap is not made to look large.
  const low = Math.max(0, Math.floor(Math.min(c.standing_share_bp, c.called_for_share_bp) / 500) * 500 - 500);
  const high = Math.min(10000, Math.ceil(Math.max(c.standing_share_bp, c.called_for_share_bp) / 500) * 500 + 500);
  const at = (bp: number) => `${((bp - low) / (high - low)) * 100}%`;

  return (
    <section className="gr-card" data-testid="two-departments">
      <div className="strat-eyebrow">
        Vol II &middot; Ch. 20&ndash;21 &mdash; reproduction of the total social capital
      </div>
      <h3 className="strat-h">Two departments, each the other&rsquo;s market</h3>
      <p className="strat-gloss">
        Department I makes means of production, Department II means of consumption. Each must sell to the other what
        its own people cannot use. Nobody sees to it that the two sides agree: <em>&ldquo;a balance is itself an
        accident owing to the spontaneous nature of this production&rdquo;</em> (Ch. 21).
      </p>

      {products.map(({ key, makes, cvs }) => (
        <div key={key} className="rp-dept">
          <div className="gr-reading-head">
            <span>
              <b>Department {key}</b>, {makes}
            </span>
            <span className="rp-sum">{formatPence(total(cvs))} a year</span>
          </div>
          <div
            className="gr-bar"
            style={{ width: `${(total(cvs) / largest) * 100}%` }}
            role="img"
            aria-label={PARTS.map((p) => `${p.label} ${formatPence(cvs[p.key])}`).join(", ")}
          >
            {PARTS.filter((p) => cvs[p.key] > 0).map((p) => (
              <div
                key={p.key}
                className={`gr-seg ${p.tone}`}
                style={{ width: `${(cvs[p.key] / total(cvs)) * 100}%` }}
                title={`${p.label} ${formatPence(cvs[p.key])}`}
              />
            ))}
          </div>
          <ul className="rp-trades" aria-label={`Trades of Department ${key}, by yearly product`}>
            {inDepartment(capitals, key)
              .sort((a, b) => productOf(b) - productOf(a) || a.id.localeCompare(b.id))
              .map((k) => (
                <li key={k.id}>
                  {k.name} <span>{formatPenceShort(productOf(k))}</span>
                </li>
              ))}
          </ul>
        </div>
      ))}
      <div className="gr-legend">
        {PARTS.map((p) => (
          <span key={p.key}>
            <i className={`gr-sw ${p.tone}`} /> {p.label}
          </span>
        ))}
      </div>

      <h4 className="pc-h">What they buy from each other this year</h4>
      <ul className="rp-sides">
        {sides.map((s) => (
          <li key={s.from}>
            <span>{s.label}</span>
            <b>{formatPence(s.pence)}</b>
            <div className="rp-side-track" aria-hidden="true">
              <i className={`rp-side to-${s.to}`} style={{ width: `${(s.pence / widest) * 100}%` }} />
            </div>
          </li>
        ))}
      </ul>
      <p className="gr-note">{exchangeText(gap, c.extended)}</p>

      {c.standing_share_bp > 0 && (
        <>
          <h4 className="pc-h">The share of the whole product that Department I makes</h4>
          <div
            className="rp-scale"
            role="img"
            aria-label={`Department I makes ${formatBP(c.standing_share_bp)} of the product; sales call for ${formatBP(c.called_for_share_bp)}`}
          >
            <div className="gr-track">
              <i className="rp-axis" />
              <i
                className="rp-gap"
                style={{
                  left: at(Math.min(c.standing_share_bp, c.called_for_share_bp)),
                  width: `${(Math.abs(lead) / (high - low)) * 100}%`,
                }}
              />
              <i className="gr-dot own" style={{ left: at(c.standing_share_bp) }} />
              <i className="gr-dot got" style={{ left: at(c.called_for_share_bp) }} />
            </div>
            <div className="rp-ends">
              <span>{formatBP(low)}</span>
              <span>{formatBP(high)}</span>
            </div>
          </div>
          <div className="gr-legend">
            <span>
              <i className="gr-dot own" /> stands at {formatBP(c.standing_share_bp)}
            </span>
            <span>
              <i className="gr-dot got" /> sales call for {formatBP(c.called_for_share_bp)}
            </span>
          </div>
          <p className="gr-note">
            {lead >= 50
              ? "Sales call for more means of production than Department I is built to make."
              : lead <= -50
                ? "Sales call for more means of consumption than Department II is built to make."
                : "The departments stand nearly in the proportion that sales call for."}{" "}
            {opening
              ? "Nothing has been sold yet, so the second mark is what replacement and accumulation require."
              : "The second mark follows what each department sold on average in the last ten years, less a tenth of its unsold goods."}
          </p>
        </>
      )}
      <p className="gr-links">
        Work the examples: <a href="#/chapters/v2-ch20">Ch. 20, simple reproduction</a>
        <a href="#/chapters/v2-ch21">Ch. 21, accumulation on an extended scale</a>
      </p>
    </section>
  );
}

/** What the difference between the two sides means; `gap` is what II buys less what I buys. */
function exchangeText(gap: number, extended: boolean): string {
  const rule = `In Marx’s schemes the two sides are equal${extended ? ", also when capital is accumulated" : ""}.`;
  if (Math.abs(gap) < 100) return `${rule} This year they are.`;
  const [buyer, seller] = gap > 0 ? ["II", "I"] : ["I", "II"];
  return `${rule} Here Department ${buyer} buys ${formatPence(Math.abs(gap))} more from ${seller} than it sells to ${seller}. The difference must be paid in money or on credit. Plant is not renewed evenly, so the difference changes from year to year.`;
}

const SERIES: { key: "made_pence" | "bought_pence" | "unsold_pence"; line: string; label: string }[] = [
  { key: "made_pence", line: "mass", label: "made" },
  { key: "bought_pence", line: "rate", label: "bought" },
  { key: "unsold_pence", line: "interest", label: "unsold at the end of the year" },
];

function MadeAndBought({ circulation: c }: { circulation: CirculationSnapshot }) {
  const years = c.market_series;
  if (years.length === 0) return null;
  const now = years[years.length - 1];
  const unsold = now.I.unsold_pence + now.II.unsold_pence;
  const unspent = c.unspent_pence >= 100; // less is a remainder of rounding
  const crash = years.filter((y) => y.crashed_departments.length > 0).pop();

  return (
    <section className="gr-card" data-testid="made-and-bought" tabIndex={-1}>
      <div className="strat-eyebrow">Vol II &middot; Ch. 2, 20 &mdash; realisation</div>
      <h3 className="strat-h">What was made, and what was bought</h3>
      <p className="strat-gloss">
        Goods that find no buyer stay with their sellers. Production goes on meanwhile, until <em>&ldquo;it is
        discovered that the previous streams had been absorbed only apparently by consumption&rdquo;</em> (Ch. 2).
        Goods that do not exist cannot be bought: plant and new materials are then rationed, or capitalists
        accumulate what they cannot consume.
      </p>
      {DEPARTMENTS.map((d) => (
        <MarketPlot key={d.key} department={d.key} makes={d.makes} years={years} />
      ))}
      <p className="gr-note">
        In a crisis nothing is invested and up to a quarter of the unsold goods is written off, as far as the hoards can
        bear the loss. A department crashes when its unsold goods exceed a year&rsquo;s product. It then also closes the works
        by which it exceeds the proportion, if there are any.{" "}
        {crash
          ? `Department ${crash.crashed_departments.join(" and ")} last crashed in year ${crash.period}.`
          : "In the years shown neither department has crashed."}{" "}
        At full mobility of capital the default run has no crash for eight centuries. That depends on the assumed
        figures: with some of them drawn at random, a department crashed within 200 years in 198 of 300 trial runs.
      </p>

      <h4 className="pc-h">What the hoards consist of</h4>
      <p className="rp-account">
        <span>
          put aside <b>{formatPence(c.reserves_pence)}</b>
        </span>
        <span>
          = money <b>{formatPence(c.money_put_aside_pence)}</b>
        </span>
        <span>
          + unsold goods <b>{formatPence(unsold)}</b>
        </span>
        {unspent && (
          <span>
            &minus; income without goods to buy <b>{formatPence(c.unspent_pence)}</b>
          </span>
        )}
      </p>
      <p className="gr-note">
        Capitalists together can put aside no more money than there is. What their accounts show beyond it is somebody
        else&rsquo;s unsold goods, for which the seller has been credited in advance.
        {unspent &&
          " Wages and rent have also exceeded the consumption goods to be had. That income could not be spent, and since prices do not react here, it stays on account."}
      </p>
    </section>
  );
}

function MarketPlot({ department, makes, years }: { department: Department; makes: string; years: MarketYear[] }) {
  const of = (y: MarketYear) => y[department];
  const first = years[0].period;
  const last = Math.max(years[years.length - 1].period, first + 11); // room for a run that has only begun
  const top = Math.max(...years.flatMap((y) => SERIES.map((s) => of(y)[s.key])), 1) * 1.08;
  const x = (i: number) => ((years[i].period - first) / (last - first)) * 100;
  const y = (pence: number) => 100 - (pence / top) * 100;
  // Of I, plant and new materials are rationed. Of II, capitalists go without and accumulate instead.
  const offered = (m: MarketYear) => of(m).bought_pence + of(m).written_off_pence + of(m).unsold_pence;
  const short = (m: MarketYear) =>
    department === "I" ? m.supplied_ppm < FULL_PPM : of(m).wanted_pence - offered(m) >= 100;
  const kindOf = (m: MarketYear): YearMark["kind"] | null =>
    m.crashed_departments.includes(department) ? "crash" : m.crisis ? "crisis" : short(m) ? "shortage" : null;
  const marks = years.flatMap((m) => {
    const kind = kindOf(m);
    return kind ? [{ period: m.period, value: 0, kind }] : [];
  });
  // Later marks lie on top, so on a narrow screen a crisis is not hidden by the shortage after it.
  marks.sort((a, b) => Number(b.kind === "shortage") - Number(a.kind === "shortage"));
  const kinds = [...new Set(marks.map((m) => m.kind))].sort();
  const unsold = years.map((m) => of(m).unsold_pence);

  return (
    <>
      <h4 className="pc-h">
        Department {department}, {makes}
      </h4>
      <YearPlot
        label={`Department ${department}: made, bought and unsold, year by year`}
        from={first}
        to={last}
        max={top}
        periods={years.map((m) => m.period)}
        format={formatPenceShort}
        height={150}
        marks={marks}
        readout={(i) => {
          const m = years[i];
          return (
            <>
              <span>year {m.period}</span>
              {SERIES.map((s) => (
                <span key={s.key}>
                  <i className={`yp-key ${s.line}`} /> {s.label} {formatPence(of(m)[s.key])}
                </span>
              ))}
              {m.crashed_departments.includes(department) && (
                <span>
                  crash: {of(m).closed_pence > 0 ? `works worth ${formatPence(of(m).closed_pence)} are closed` : "no works are closed"}
                </span>
              )}
              {m.crisis && <span>crisis: nothing is invested</span>}
              {of(m).written_off_pence > 0 && <span>{formatPence(of(m).written_off_pence)} written off</span>}
              {short(m) && (
                <span>
                  shortage: {formatPence(of(m).wanted_pence)} wanted,{" "}
                  {department === "I"
                    ? `${formatBP(m.supplied_ppm / 100)} of the plant and new materials to be had`
                    : `${formatPence(offered(m))} to be had; capitalists accumulate what they cannot consume`}
                </span>
              )}
            </>
          );
        }}
      >
        <path className="rp-unsold" d={seriesArea(unsold, x, y, 100)} />
        {[...SERIES].reverse().map((s) => (
          <path key={s.key} className={`yp-line ${s.line}`} d={lineWithGaps(years.map((m) => of(m)[s.key]), x, y)} />
        ))}
      </YearPlot>
      {kinds.length > 0 && (
        <div className="gr-legend rp-marks">
          {kinds.map((k) => (
            <span key={k}>
              <i className={`yp-mark-key ${k}`} /> {k}
            </span>
          ))}
        </div>
      )}
    </>
  );
}

function TradesDrift({ circulation: c, capitals }: Props) {
  const widest = Math.max(...capitals.flatMap((k) => [k.opening_share_bp, k.share_bp]), 1) * 1.04;
  const left = (bp: number) => `${(bp / widest) * 100}%`;
  const sum = (d: Department, key: "opening_share_bp" | "share_bp" | "invested_from_others_pence") =>
    inDepartment(capitals, d).reduce((t, k) => t + k[key], 0);

  const leaves = capitals.reduce((t, k) => t + Math.max(-k.invested_from_others_pence, 0), 0);
  const toI = sum("I", "invested_from_others_pence");

  return (
    <section className="gr-card" data-testid="trades-drift" tabIndex={-1}>
      <div className="strat-eyebrow">Vol II &middot; Ch. 21, Vol III &middot; Ch. 12 &mdash; where new capital goes</div>
      <h3 className="strat-h">The trades drift apart</h3>
      <p className="strat-gloss">
        Plant once built does not move: <em>&ldquo;the transfer of capital from one sphere to another offers
        considerable difficulties, particularly on account of the existing fixed capital&rdquo;</em> (Vol. III
        Ch. 12). New capital can move, and it follows sales. So the trades grow at different rates.
      </p>
      <div className="gr-legend">
        <span>
          <i className="gr-dot own" /> share of the total capital at the opening
        </span>
        <span>
          <i className="gr-dot got" /> share now
        </span>
        <span>&times; growth of the capital since the opening</span>
      </div>
      {DEPARTMENTS.map((d) => (
        <div key={d.key}>
          <h4 className="pc-h">
            Department {d.key}: {formatBP(sum(d.key, "opening_share_bp"))} of the total capital at the opening,{" "}
            {formatBP(sum(d.key, "share_bp"))} now
          </h4>
          <ul className="rp-drift">
            {inDepartment(capitals, d.key)
              .sort((a, b) => b.growth_ppm - a.growth_ppm || a.id.localeCompare(b.id))
              .map((k) => (
                <li key={k.id}>
                  <span>{k.name}</span>
                  <div className="gr-track" aria-hidden="true">
                    <i
                      className="gr-link"
                      style={{ left: left(Math.min(k.opening_share_bp, k.share_bp)), width: left(Math.abs(k.share_bp - k.opening_share_bp)) }}
                    />
                    <i className="gr-dot own" style={{ left: left(k.opening_share_bp) }} />
                    <i className="gr-dot got" style={{ left: left(k.share_bp) }} />
                  </div>
                  <span className="rp-shares">
                    {formatBP(k.opening_share_bp)} &rarr; {formatBP(k.share_bp)}
                  </span>
                  <b>{times(k.growth_ppm)}</b>
                </li>
              ))}
          </ul>
        </div>
      ))}
      <p className="gr-note">
        {movementText(c.accumulated_pence, leaves, toI)} How far new capital may leave its department is set by the lever{" "}
        <button type="button" className="rp-jump" onClick={jumpTo("lever-mobility")}>
          mobility of capital
        </button>
        .
      </p>
    </section>
  );
}

function movementText(accumulated: number, leaves: number, toI: number): string {
  if (accumulated < 100) return "This year nothing is accumulated.";
  const start = `This year ${formatPence(accumulated)} of profit is accumulated.`;
  const moved =
    Math.abs(toI) < 100
      ? "Each department keeps what it accumulates."
      : `${formatPence(Math.abs(toI))} of it moves from Department ${toI > 0 ? "II to I" : "I to II"}.`;
  const within =
    leaves - Math.abs(toI) < 100
      ? ""
      : ` Within a department it is divided by the size of the capitals, so that in all ${formatPence(leaves)} leaves the trade that earned it.`;
  return `${start} ${moved}${within}`;
}
