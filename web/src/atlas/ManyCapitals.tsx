import type { Centralisation, Department, FieldCapital, FirmEvent } from "../types";
import { formatBP, formatPence, formatPenceShort, lineWithGaps } from "./animation";
import { YearPlot } from "./YearPlot";

const DEPARTMENTS: Department[] = ["I", "II"];
const SHOWN = 10; // of the latest absorptions and foundings

interface Props {
  capitals: FieldCapital[];
  centralisation: Centralisation;
}

/** Vol I · Ch. 25 §2: each trade as many capitals, which attract and repel one another. */
export function ManyCapitals({ capitals, centralisation }: Props) {
  const { series, events } = centralisation;
  if (series.length === 0) return null;
  const now = series[series.length - 1];
  const opening = series[0];
  const last = Math.max(now.period, opening.period + 11); // room for a run that has only begun
  // The scale spans the shares reached, in steps of twenty points.
  const top = Math.min(10000, Math.ceil((Math.max(...series.map((y) => y.largest_share_bp)) + 500) / 2000) * 2000);
  const x = (i: number) => ((series[i].period - opening.period) / (last - opening.period)) * 100;
  const y = (bp: number) => 100 - (bp / top) * 100;

  return (
    <section className="gr-card" data-testid="many-capitals">
      <div className="strat-eyebrow">Vol I &middot; Ch. 25 &sect;2, Ch. 32 &mdash; concentration and centralisation</div>
      <h3 className="strat-h">Many capitals in each trade</h3>
      <p className="strat-gloss">
        Accumulation is on the one hand increasing concentration, on the other <em>&ldquo;repulsion of many individual
        capitals one from another&rdquo;</em>, and this repulsion <em>&ldquo;is counteracted by their attraction&rdquo;</em>{" "}
        (Ch. 25). A larger capital accumulates faster. In a crisis or a crash the largest takes over those grown too small: <em>&ldquo;One capitalist
        always kills many&rdquo;</em> (Ch. 32). Part of each trade&rsquo;s growth breaks away as a new capital, until
        the sum needed to enter grows too large.
      </p>

      <div className="gr-legend">
        <span>
          <i className="gr-sw mc-largest" /> largest capital of the trade
        </span>
        <span>
          <i className="gr-sw mc-other" /> other capitals
        </span>
        <span>
          <i className="gr-sw mc-new" /> founded since the opening
        </span>
      </div>
      {DEPARTMENTS.map((d) => (
        <div key={d}>
          <h4 className="pc-h">Department {d}</h4>
          <ul className="mc-trades">
            {capitals
              .filter((k) => k.department === d && k.firms.length > 0)
              .map((k) => (
                <TradeBar key={k.id} trade={k} />
              ))}
          </ul>
        </div>
      ))}

      <h4 className="pc-h">The share of the largest capital in its trade, averaged over the trades</h4>
      <YearPlot
        label="Share of the largest capital in its trade, year by year"
        from={opening.period}
        to={last}
        max={top}
        periods={series.map((p) => p.period)}
        format={formatBP}
        height={130}
        readout={(i) => (
          <>
            <span>year {series[i].period}</span>
            <span>largest {formatBP(series[i].largest_share_bp)}</span>
            <span>{series[i].capitals} capitals</span>
            <span>
              {series[i].absorbed} absorbed, {series[i].founded} founded
            </span>
          </>
        )}
      >
        <path className="yp-line rate" d={lineWithGaps(series.map((p) => p.largest_share_bp), x, y)} />
      </YearPlot>

      <h4 className="pc-h">
        {now.absorbed} absorbed and {now.founded} founded since the opening
      </h4>
      {events.length === 0 ? (
        <p className="gr-note">No capital has yet been absorbed or founded.</p>
      ) : (
        <ul className="mc-events" aria-label="The latest capitals absorbed and founded, newest first">
          {events
            .slice(-SHOWN)
            .reverse()
            .map((e) => (
              <li key={`${e.trade}-${e.number}-${e.by}`}>
                <span>year {e.period}</span>
                <span>{eventText(e)}</span>
              </li>
            ))}
        </ul>
      )}
      <p className="gr-note">
        This divides each trade&rsquo;s capital and changes none of its figures: centralisation <em>&ldquo;may result
        from a mere change in the distribution of capitals already existing&rdquo;</em> (Ch. 25). That larger
        capitals do not also employ less labour here is a limit of the model. How fast a trade centralises rests on
        assumed figures, not on Marx: a capital twice as large accumulates about 11% more per pound and loses less in
        a crisis or a crash, one below a quarter of the average is then absorbed, and a tenth of growth is set apart for new
        capitals. Other figures give a much weaker or stronger movement.
      </p>
    </section>
  );
}

function TradeBar({ trade }: { trade: FieldCapital }) {
  const firms = [...trade.firms].sort((a, b) => b.pence - a.pence || a.number - b.number);
  const count = `${firms.length} ${firms.length === 1 ? "capital" : "capitals"}`;
  return (
    <li>
      <span>{trade.name}</span>
      <div
        className="mc-bar"
        role="img"
        aria-label={`${count}; the largest holds ${formatBP(firms[0].share_bp)} of ${formatPence(trade.total_pence)}`}
      >
        {firms.map((f, i) => (
          <i
            key={f.number}
            className={i === 0 ? "mc-largest" : f.founded_year > 0 ? "mc-new" : "mc-other"}
            style={{ flexGrow: f.pence }}
            title={`No. ${f.number}: ${formatPenceShort(f.pence)}, ${formatBP(f.share_bp)}${
              f.founded_year > 0 ? `, founded in year ${f.founded_year}` : ""
            }`}
          />
        ))}
      </div>
      <span className="mc-count">{count}</span>
      <b>{formatBP(firms[0].share_bp)}</b>
    </li>
  );
}

function eventText(e: FirmEvent): string {
  if (e.by === 0) return `${e.name}: No. ${e.number} was founded with ${formatPence(e.pence)}`;
  return e.pence > 0
    ? `${e.name}: No. ${e.by} absorbed No. ${e.number}, ${formatPence(e.pence)}`
    : `${e.name}: No. ${e.number} lost all its capital`;
}
