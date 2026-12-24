import type { CrisisRecord, DistSeriesPoint } from "../types";
import { formatBP, formatPence, formatPenceShort, seriesArea, seriesLine } from "./animation";
import { YearPlot } from "./YearPlot";

const SHOWN = 12; // crises in the table
const MARKED = 60; // crises on the line

/** Vol III · Ch. 13–15: surplus-value ÷ capital, before rent and interest divide it, over the run, what it would be without the
 *  counteracting causes, the crises, and the mass of profit below. */
export function TRPFChart({ series, crises }: { series: DistSeriesPoint[]; crises: CrisisRecord[] }) {
  if (series.length < 2) {
    return <p className="chart-empty">The totality has not yet run — start the engine.</p>;
  }
  const from = series[0].period;
  const to = series[series.length - 1].period;
  // By period, not by position: a long run is thinned, and its last step is short.
  const x = (i: number) => ((series[i].period - from) / (to - from)) * 100;
  const y = (max: number) => (v: number) => 100 - (v / max) * 100;
  const rates = series.map((p) => p.pprime_bp);
  const without = series.map((p) => p.without_causes_bp);
  const masses = series.map((p) => p.profit_mass_pence);
  const topRate = Math.max(...rates, ...without, 1) * 1.1;
  const topMass = Math.max(...masses, 1) * 1.1;
  const periods = series.map((p) => p.period);

  return (
    <div className="chart" data-testid="falling-rate">
      <YearPlot
        label="The rate of profit, surplus-value ÷ capital advanced"
        from={from}
        to={to}
        max={topRate}
        periods={periods}
        format={formatBP}
        marks={crises.slice(-MARKED).map((c) => ({ period: c.period, value: c.rate_bp }))}
        readout={(i) => (
          <>
            <span>year {series[i].period}</span>
            <span>
              <i className="yp-key rate" /> rate of profit {formatBP(rates[i])}
            </span>
            <span>
              <i className="yp-key without" /> without the counteracting causes {formatBP(without[i])}
            </span>
            {crises.length > 0 && (
              <span>
                <i className="yp-mark-key" />{" "}
                {crises.some((c) => c.period === series[i].period) ? "a year of crisis" : "marks a crisis"}
              </span>
            )}
          </>
        )}
      >
        <path className="yp-line without" d={seriesLine(without, x, y(topRate))} />
        <path className="yp-line rate" d={seriesLine(rates, x, y(topRate))} />
      </YearPlot>
      <YearPlot
        label="The mass of profit, before its division"
        from={from}
        to={to}
        max={topMass}
        periods={periods}
        format={formatPenceShort}
        height={80}
        readout={(i) => (
          <>
            <span>year {series[i].period}</span>
            <span>
              <i className="yp-key mass" /> mass of profit {formatPence(masses[i])}
            </span>
          </>
        )}
      >
        <path className="yp-area" d={seriesArea(masses, x, y(topMass), 100)} />
        <path className="yp-line mass" d={seriesLine(masses, x, y(topMass))} />
      </YearPlot>
      <p className="gr-note">
        Marx presents this law <em>&ldquo;before going on to the division of profit into different independent
        categories&rdquo;</em> (Ch. 13). The rate here is therefore all surplus-value on the capital advanced. The
        average rate at the centre of the surface is reckoned after rent.
      </p>
      <p className="gr-note">
        The broken line takes away two of the causes that{" "}
        <em>&ldquo;hamper, retard, and partly paralyse this fall&rdquo;</em> (Ch. 14): the rate of
        surplus-value is held at its opening level, and plant at its opening price. It is a comparison
        within each year, not a second history. Where it lies above the actual rate, the rate of surplus-value then
        stands below its opening level, because wages are higher or the working day is shorter.
      </p>
      {crises.length > 0 && <CrisisTable crises={crises} />}
    </div>
  );
}

function CrisisTable({ crises }: { crises: CrisisRecord[] }) {
  const rows = crises.slice(-SHOWN);
  return (
    <>
      <div className="gr-scroll">
        <table className="gr-table" data-testid="crises">
          <thead>
            <tr>
              <th scope="col">Crisis</th>
              <th scope="col">Capital destroyed</th>
              <th scope="col">Share of the capital</th>
              <th scope="col">Rate the year before</th>
              <th scope="col">In the crisis</th>
              <th scope="col">The year after</th>
            </tr>
          </thead>
          <tbody className="tl-body">
            {rows.map((c) => (
              <tr key={c.period}>
                <th scope="row">Year {c.period}</th>
                <td>{formatPence(c.destroyed_pence)}</td>
                <td>{formatBP(c.advanced_pence > 0 ? (c.destroyed_pence / c.advanced_pence) * 10000 : 0)}</td>
                <td>{formatBP(c.rate_before_bp)}</td>
                <td>{formatBP(c.rate_bp)}</td>
                <td>{c.rate_after_bp > 0 ? formatBP(c.rate_after_bp) : "—"}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {crises.length > SHOWN && (
        <p className="gr-note">
          The last {SHOWN} of {crises.length} crises.{crises.length > MARKED && ` The chart marks the last ${MARKED}.`}
        </p>
      )}
    </>
  );
}
