import type { CirculationSnapshot, CycleYear } from "../types";
import { formatBP, formatPence } from "./animation";
import { YearPlot } from "./YearPlot";

const share = (part: number, whole: number) => (whole > 0 ? (part / whole) * 10000 : 0);
const spent = (y: CycleYear) => share(y.renewed_pence + y.invested_pence, y.advanced_pence);

/** Vol II · Ch. 8–9: the age of the plant, and the waves in which it is replaced. */
export function PlantCycle({ circulation }: { circulation: CirculationSnapshot }) {
  const { plant_by_age: ages, plant_awaiting_pence: awaiting, cycle_series: years, hoard_pence: hoard } = circulation;
  const plant = ages.reduce((t, p) => t + p, 0) + awaiting;
  if (plant <= 0 || years.length === 0) return null;

  const oldest = ages.length;
  const tallest = Math.max(...ages, awaiting, 1);
  // Ages within a fiftieth of the largest count with it: at the opening five are equal.
  const largest = Math.max(...ages);
  const bunch = ages.flatMap((pence, age) => (pence > 0 && pence >= largest * 0.98 ? [age] : []));
  const bunched = bunch.reduce((t, age) => t + ages[age], 0);
  const left = oldest - 1 - bunch[bunch.length - 1];
  const crises = years.filter((y) => y.crisis);
  const top = Math.max(...years.map(spent), 1) * 1.1;
  const slots = Math.max(years.length, 12); // room for a run that has only begun
  const bar = 100 / slots;
  const columns = ages.map((pence, age) => ({ key: String(age), pence, label: String(age), late: false }));
  if (awaiting > 0) columns.push({ key: "awaiting", pence: awaiting, label: "✕", late: true });

  return (
    <section className="gr-card" data-testid="plant-cycle">
      <div className="strat-eyebrow">Vol II &middot; Ch. 8&ndash;9 &mdash; fixed capital and the cycle</div>
      <h3 className="strat-h">Plant ages together, and is replaced together</h3>
      <p className="strat-gloss">
        Plant gives up its value little by little over {oldest} years and is then replaced all at once. The
        cycle of its turnover <em>&ldquo;furnishes a material basis for the periodic crises&rdquo;</em> (Ch. 9).
        Accumulated profit waits in hoards, now {formatPence(hoard)}, until renewal calls it out.
      </p>

      <h4 className="pc-h">The plant by completed years of use</h4>
      <div className="pc-ages">
        {columns.map((a) => (
          <div key={a.key} className="pc-col" title={`${a.late ? "Scrapped, awaiting replacement" : `${a.label} years`}: ${formatPence(a.pence)}`}>
            <span className="pc-val">{a.pence > 0 ? `${Math.round(share(a.pence, plant) / 100)}%` : ""}</span>
            <div className="pc-well">
              <i className={a.late ? "late" : bunch.includes(Number(a.key)) ? "bunch" : ""} style={{ height: `${(a.pence / tallest) * 100}%` }} />
            </div>
            <span className="pc-age">{a.label}</span>
          </div>
        ))}
      </div>
      <p className="gr-note">
        {bunch.length > 1
          ? `Plant of ${bunch.length} ages is about equally large, together ${formatBP(share(bunched, plant))} of the whole. The first of it falls due `
          : `The largest bunch in use is ${formatBP(share(bunched, plant))} of the plant. It falls due `}
        {left === 0 ? "this year" : left === 1 ? "next year" : `in ${left} years`}, unless a crisis scraps it first.
        {awaiting > 0 && ` The column marked ✕ was scrapped in last year’s crisis and is replaced this year.`}
      </p>

      <h4 className="pc-h">Renewal and new investment, as a share of the capital advanced</h4>
      <YearPlot
        label="Renewal of plant and new investment, year by year"
        from={years[0].period - 0.5}
        to={years[0].period + slots - 0.5}
        max={top}
        periods={years.map((y) => y.period)}
        format={formatBP}
        readout={(i) => {
          const y = years[i];
          return (
            <>
              <span>year {y.period}</span>
              <span>
                <i className="gr-sw pc-renewed" /> renewal {formatPence(y.renewed_pence)}
              </span>
              <span>
                <i className="gr-sw pc-invested" /> newly invested {formatPence(y.invested_pence)}
              </span>
              <span>{formatBP(spent(y))} of the capital</span>
              {y.crisis && (
                <span>
                  <i className="yp-mark-key" /> crisis: nothing is invested
                </span>
              )}
            </>
          );
        }}
        marks={crises.map((y) => ({ period: y.period, value: 0 }))}
      >
        {years.map((y, i) => {
          const renewed = (share(y.renewed_pence, y.advanced_pence) / top) * 100;
          const invested = (share(y.invested_pence, y.advanced_pence) / top) * 100;
          const x = (i + 0.12) * bar;
          return (
            <g key={y.period}>
              <rect className="pc-renewed" x={x} width={bar * 0.76} y={100 - renewed} height={renewed} />
              <rect className="pc-invested" x={x} width={bar * 0.76} y={100 - renewed - invested} height={invested} />
            </g>
          );
        })}
      </YearPlot>
      <p className="gr-note">
        That so much of the plant is of one age is this model&rsquo;s assumption. With evenly spread ages no
        crisis breaks out in the first 200 years, unless a lever brings one on. Marx himself writes that{" "}
        <em>&ldquo;periods in which capital is invested differ greatly and far from coincide in time&rdquo;</em>{" "}
        (Ch. 9), but that a crisis &ldquo;always forms the starting-point of large new investments&rdquo;. With the
        assumed figures drawn at random, 181 of 300 trial runs had eight crises or more. In the
        default run they come every ten years from year 14 to year 94. After that a wave of investment still
        raises wages, but too little to keep the mass of surplus-value from growing. They return after year
        1,800, when the labouring population has reached the model&rsquo;s ceiling.
      </p>
      <p className="gr-links">
        Work the examples: <a href="#/chapters/v2-ch08">Ch. 8, fixed capital</a>
        <a href="#/chapters/v2-ch09">Ch. 9, cycles of turnover</a>
      </p>
    </section>
  );
}
