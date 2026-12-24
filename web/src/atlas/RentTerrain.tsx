import { useEffect, useState, type KeyboardEvent, type PointerEvent } from "react";
import type { AggregateVitals, DistributionSnapshot, RentInvestment, RentSnapshot } from "../types";
import { api } from "../api";
import { formatBP, formatPence, formatPenceOrDash, formatPenceShort, formatPPM, lineWithGaps, seriesArea } from "./animation";
import { Lever } from "./Levers";
import { YearPlot } from "./YearPlot";

const bushels = (thousandths: number) => (thousandths / 1000).toFixed(1);
const percent = (bp: number) => `${bp / 100}%`;
const index = (ppm: number) => (ppm / 10_000).toFixed(1);
const nth = (n: number) => {
  const tail = n % 100 > 10 && n % 100 < 14 ? "th" : (["th", "st", "nd", "rd"][n % 10] ?? "th");
  return `${n}${tail}`;
};
const sum = (rows: RentInvestment[], pick: (i: RentInvestment) => number) => rows.reduce((t, i) => t + pick(i), 0);

/** Vol III · Ch. 37–46: ground-rent, from the investments on the land to the price of land. */
export function GroundRent({ distribution: d, aggregate }: { distribution: DistributionSnapshot; aggregate: AggregateVitals }) {
  const { rent } = d;
  const head = (
    <>
      <div className="strat-eyebrow">Vol III &middot; Ch. 37&ndash;46 &mdash; ground-rent</div>
      <h3 className="strat-h">The land has no value, and yields an income</h3>
    </>
  );
  if (rent.investments.length === 0) {
    return (
      <section className="gr-card" data-testid="ground-rent">
        {head}
        <p className="chart-empty">No capital is invested in farming, so there is no ground-rent.</p>
      </section>
    );
  }
  return (
    <section className="gr-card" data-testid="ground-rent">
      {head}
      <p className="strat-gloss">
        The earth <em>&ldquo;is not the product of labour and therefore has no value&rdquo;</em> (Ch. 37). What its
        owners receive is surplus-value, which they withhold from the division among capitals. This year it is{" "}
        {formatPence(rent.total_rent_pence)}
        {aggregate.surplus_pence > 0 &&
          `, or ${formatBP((rent.total_rent_pence / aggregate.surplus_pence) * 10000)} of all surplus-value`}
        .
      </p>
      {rent.reduced && (
        <p className="gr-note gt-reduced">
          {rent.total_rent_pence > 0
            ? "The rents reckoned exceed all surplus-value of the year. They are cut down to it and take the whole, and the average profit is nil."
            : "The year yields no surplus-value, so there is nothing from which rent could be paid."}{" "}
          What a farmer pays out of his normal profit or his workers&rsquo; wages is, for
          Marx, no longer rent in the strict sense (Ch. 45).
        </p>
      )}
      <Terrain rent={rent} />
      <YieldFall rent={rent} />
      <FarmersPrice rent={rent} mobilityBP={aggregate.capital_mobility_bp} />
      <LandedPower rent={rent} />
      <OverTheRun rent={rent} averagePPM={d.average_interest_ppm} />
      <p className="gr-note">
        Three assumptions carry the figures. Each soil bears what Engels&rsquo;s Table XI gives it (Ch. 43). Every
        doubling of the capital on a soil yields{" "}
        {rent.yield_fall_bp > 0
          ? `${percent(rent.yield_fall_bp)} less than the investment before`
          : "as much as the investment before"}
        , as the lever sets it, while Marx treats constant, falling and rising yields. And farming mechanises at the same pace as industry, so its progress alone does not
        close the gap in composition, as Marx thinks it may (Ch. 45).
      </p>
      <p className="gr-links">
        Work the examples: <a href="#/chapters/v3-ch39">Ch. 39, unequal soils</a>
        <a href="#/chapters/v3-ch43">Ch. 43, successive investments</a>
        <a href="#/chapters/v3-ch45">Ch. 45, absolute rent</a>
        <a href="#/chapters/v3-ch46">Ch. 46, building sites, mines, the price of land</a>
      </p>
    </section>
  );
}

/** Ch. 39–44: each investment a step, as wide as its capital and as high as its yield. The
 *  area above the regulating yield is then in proportion to differential rent. */
function Terrain({ rent }: { rent: RentSnapshot }) {
  // The investment and not its position, which shifts as the run goes on.
  const [chosen, setChosen] = useState<string | null>(null);
  const [keyed, setKeyed] = useState(false); // announced only when the keys move it
  const steps = rent.investments;
  const total = Math.max(sum(steps, (i) => i.capital_pence), 1);
  const top = Math.max(...steps.map((i) => i.yield_thousandths), 1);
  const line = rent.regulating_yield_thousandths;
  const id = (i: RentInvestment) => `${i.soil}${i.order}`;
  const last = steps.length - 1;
  const found = steps.findIndex((i) => id(i) === chosen);
  const at = found < 0 ? last : found;
  const shown = steps[at];

  let before = 0;
  const placed = steps.map((step) => {
    const left = (before / total) * 100;
    before += step.capital_pence;
    return { step, left, width: (step.capital_pence / total) * 100 };
  });

  const point = (e: PointerEvent<HTMLDivElement>) => {
    const box = e.currentTarget.getBoundingClientRect();
    if (box.width <= 0) return;
    const x = ((e.clientX - box.left) / box.width) * 100;
    setKeyed(false);
    setChosen(id((placed.find((p) => x < p.left + p.width) ?? placed[last]).step));
  };
  const leave = () => {
    setKeyed(false);
    setChosen(null);
  };
  const key = (e: KeyboardEvent) => {
    if (e.key === "Escape") {
      e.preventDefault(); // or it would also close the capital's card on the surface
      leave();
    }
    const to = { ArrowLeft: at - 1, ArrowRight: at + 1, Home: 0, End: last }[e.key];
    if (to === undefined) return;
    e.preventDefault();
    setKeyed(true);
    setChosen(id(steps[Math.min(last, Math.max(0, to))]));
  };

  const soils = [...rent.soils].reverse(); // best first, like the steps
  const bySoil = soils.map((soil) => ({ soil, rows: steps.filter((i) => i.soil === soil.id) }));
  const used = bySoil.filter((s) => s.rows.length > 0);
  const idle = bySoil.filter((s) => s.rows.length === 0);
  const worst = used[used.length - 1];
  const regulator = steps[last];

  return (
    <>
      <h4 className="pc-h">The investments in use, best first</h4>
      <p className="gr-note mt-first">
        Capital goes to the best yield still open: on new soil, or once more on soil already farmed. Each step is one
        investment, as wide as its capital and as high as its yield. The grain sells at one price, which must also repay
        the worst investment in use. The better ones save against it, and what stands above the line goes to the
        landlord as <span className="gt-strong">differential rent</span>.
      </p>
      <div className="yp-readout gt-readout" aria-live={keyed ? "polite" : "off"} aria-atomic="true">
        <span>
          <i className={`gr-sw gt-${shown.soil}`} /> soil {shown.soil}, {nth(shown.order)} investment
          {at === last && ", which regulates the price"}
        </span>
        <span>yields {bushels(shown.yield_thousandths)} bushels for equal capital</span>
        <span>capital {formatPence(shown.capital_pence)}</span>
        <span>differential rent {formatPence(shown.differential_rent_pence)}</span>
        <span>absolute rent {formatPence(shown.absolute_rent_pence)}</span>
      </div>
      <div className="yp-row gt-row">
        <div className="yp-scale" aria-hidden="true">
          <span>{bushels(top)}</span>
          <span>{bushels(top / 2)}</span>
          <span>0</span>
        </div>
        <div
          className="yp-plot"
          role="group"
          aria-label="The investments on the land. The arrow keys read them in turn, best first."
          tabIndex={0}
          onPointerMove={point}
          onPointerDown={point}
          onPointerLeave={(e) => e.pointerType === "mouse" && setChosen(null)}
          onKeyDown={key}
          onBlur={leave}
        >
          {placed.map(({ step, left, width }) => (
            <div
              key={id(step)}
              className={`gt-step${width > 1.5 ? " wide" : ""}`}
              style={{ left: `${left}%`, width: `${width}%` }}
              aria-hidden="true"
            >
              <i className={`gt-${step.soil} gt-below`} style={{ height: `${(Math.min(step.yield_thousandths, line) / top) * 100}%` }} />
              <i
                className={`gt-${step.soil}`}
                style={{ bottom: `${(line / top) * 100}%`, height: `${(Math.max(step.yield_thousandths - line, 0) / top) * 100}%` }}
              />
              <span className="gt-label">{id(step)}</span>
            </div>
          ))}
          <i className="gt-line" style={{ bottom: `${(line / top) * 100}%` }} />
          {found >= 0 && <i className="yp-cursor" style={{ left: `${placed[at].left + placed[at].width / 2}%` }} />}
        </div>
      </div>
      <div className="gr-legend gt-legend">
        {used.map(({ soil }) => (
          <span key={soil.id}>
            <i className={`gr-sw gt-${soil.id}`} /> soil {soil.id}
          </span>
        ))}
        <span>
          <i className="gt-line-key" /> regulating yield, {bushels(line)} bushels
        </span>
      </div>

      <div className="gr-scroll" tabIndex={0} role="region" aria-label="The soils, their capital and their rents">
        <table className="gr-table gt-table">
          <thead>
            <tr>
              <th scope="col">Soil</th>
              <th scope="col">Bushels at first</th>
              <th scope="col">Investments</th>
              <th scope="col">Capital</th>
              <th scope="col">Differential rent</th>
              <th scope="col">Absolute rent</th>
            </tr>
          </thead>
          <tbody>
            {bySoil.map(({ soil, rows }) => (
              <tr key={soil.id}>
                <th scope="row">
                  <i className={`gr-sw gt-${soil.id}`} /> {soil.id}
                </th>
                <td>{soil.bushels}</td>
                {rows.length === 0 ? (
                  <td colSpan={4}>not in cultivation</td>
                ) : (
                  <>
                    <td>{rows.length}</td>
                    <td>{formatPence(sum(rows, (i) => i.capital_pence))}</td>
                    <td>{formatPence(sum(rows, (i) => i.differential_rent_pence))}</td>
                    <td>{formatPence(sum(rows, (i) => i.absolute_rent_pence))}</td>
                  </>
                )}
              </tr>
            ))}
          </tbody>
          <tfoot>
            <tr>
              <th scope="row">All</th>
              <td />
              <td>{steps.length}</td>
              <td>{formatPence(total)}</td>
              <td>{formatPence(rent.differential_pence)}</td>
              <td>{formatPence(rent.absolute_pence)}</td>
            </tr>
          </tfoot>
        </table>
      </div>
      <p className="gr-note">
        Capital is reckoned at the opening prices of plant, so that yields can be compared.
        {idle.length > 0 &&
          ` Poorer soil lies idle because further capital on better soil still yields more.`}
        {sum(worst.rows, (i) => i.differential_rent_pence) >= 50 &&
          ` Soil ${worst.soil.id} is the worst in cultivation, and it too yields differential rent, because ${
            regulator.soil === worst.soil.id
              ? "a later and poorer investment on the same soil"
              : `a poorer investment on the better soil ${regulator.soil}`
          } regulates the price. Marx treats this case in Ch. 44.`}
      </p>
    </>
  );
}

/** Ch. 45: the price of the farm's product and what it is made of. */
function FarmersPrice({ rent, mobilityBP }: { rent: RentSnapshot; mobilityBP: number }) {
  const { cost_pence: cost, value_pence: value, price_pence: price } = rent;
  const profit = price - cost - rent.total_rent_pence;
  // A few pence of rounding do not make the profit another than the average.
  const average = mobilityBP >= 10000 || Math.abs(profit - rent.average_profit_pence) < 50;
  const parts = [
    { label: "cost-price", pence: cost, tone: "k" },
    { label: average ? "average profit" : "the farmer’s profit", pence: profit, tone: "s" },
    { label: "absolute rent", pence: rent.absolute_pence, tone: "gt-absolute" },
    { label: "differential rent", pence: rent.differential_pence, tone: "gt-differential" },
  ];
  const whole = Math.max(price, value, 1);
  const over = price - value;
  return (
    <>
      <h4 className="pc-h">The farmer&rsquo;s price</h4>
      <div className="gt-price">
        <span className="gt-value" style={{ right: `${100 - (value / whole) * 100}%` }}>
          value {formatPence(value)}
        </span>
        <div className="gr-bar" style={{ width: `${(price / whole) * 100}%` }} aria-hidden="true">
          {parts.filter((p) => p.pence > 0).map((p) => (
            <div
              key={p.label}
              className={`gr-seg ${p.tone}`}
              style={{ width: `${(p.pence / price) * 100}%` }}
              title={`${p.label} ${formatPence(p.pence)}`}
            />
          ))}
        </div>
      </div>
      <div className="gr-legend">
        <span>price {formatPence(price)}:</span>
        {parts.map((p) => (
          <span key={p.label}>
            <i className={`gr-sw ${p.tone}`} /> {p.label} {formatPence(p.pence)}
          </span>
        ))}
      </div>
      <p className="gr-note">
        {!average &&
          `Capital is not fully mobile, so the farmer’s profit is not the average, which would be ${formatPence(rent.average_profit_pence)}. `}
        Absolute rent comes out of the surplus-value of the farm&rsquo;s own workers. Differential rent rests on what Marx
        calls <em>&ldquo;a false social value&rdquo;</em>, for which society overpays (Ch. 39). Here all capitals bear it
        out of their surplus-value. That is an interpretation, which keeps the sum of prices equal to the sum of values.{" "}
        {Math.abs(over) >= 50 &&
          `The farm’s product sells ${formatPence(Math.abs(over))} ${over > 0 ? "above" : "below"} its value, and the products of the other trades together as much ${over > 0 ? "below" : "above"} theirs.`}
      </p>
    </>
  );
}

/** Ch. 41–43: the assumption on which the size of differential rent rests, open to test. */
function YieldFall({ rent }: { rent: RentSnapshot }) {
  const applied = rent.yield_fall_bp;
  const [fall, setFall] = useState(applied);
  useEffect(() => setFall(applied), [applied]);
  return (
    <div className="gr-lever">
      <Lever
        label="The fall in yields"
        sub="how much less each doubling of capital on a soil yields"
        value={fall}
        display={percent(fall)}
        min={0}
        max={1000}
        step={50}
        testId="lever-yield-fall"
        onChange={(v) => {
          setFall(v);
          void api.setObservatoryLevers({ yield_fall_bp: v }).catch(() => setFall(applied));
        }}
      />
      <p>
        This is an assumption of the model and not a law. Marx derives differential rent from constant, falling and
        rising yields alike (Ch. 41&ndash;43).{" "}
        {applied === 0
          ? "Without a fall, all capital goes to the best soil. Nothing is left that yields less, and differential rent is nil. "
          : "The steeper the fall, the sooner capital turns to poorer soil, and the greater is the differential rent. "}
        Technical progress works against the fall and cheapens grain. The run opens at 7%, where progress slightly
        outweighs the fall; at 10% grain grows dearer. A change recasts all investments on the land at once, and the price of grain with them.
      </p>
    </div>
  );
}

function LandedPower({ rent }: { rent: RentSnapshot }) {
  const applied = rent.landed_power_bp;
  const [power, setPower] = useState(applied);
  // Follow the server, whose run may have started afresh.
  useEffect(() => setPower(applied), [applied]);
  return (
    <div className="gr-lever">
      <Lever
        label="The power of landed property"
        sub="0%: differential rent alone · 100%: all possible absolute rent"
        value={power}
        display={`${power / 100}%`}
        min={0}
        max={10000}
        step={500}
        testId="lever-landed-power"
        onChange={(v) => {
          setPower(v);
          void api.setObservatoryLevers({ landed_power_bp: v }).catch(() => setPower(applied));
        }}
      />
      <p>
        Landowners need not lend even the worst land for nothing. When farming has a lower composition of capital than the average, its
        workers can produce more surplus-value than the average profit, and landed property can withhold the excess as
        absolute rent.{" "}
        {rent.absolute_limit_pence > 0
          ? `This year it lies between nothing and ${formatPence(rent.absolute_limit_pence)}.`
          : "This year there is no such excess, and so no absolute rent at any setting."}{" "}
        How much is taken{" "}
        <em>
          &ldquo;will depend wholly on the relation between supply and demand and on the area of land newly taken under
          cultivation&rdquo;
        </em>{" "}
        (Ch. 45). Landlords consume their rent, so the more they take, the less is left to accumulate.
      </p>
    </div>
  );
}

/** Ch. 37, 46: rent, grain and land over the years. Grain and land have different units, hence two plots. */
function OverTheRun({ rent, averagePPM }: { rent: RentSnapshot; averagePPM: number | null }) {
  const { series } = rent;
  if (series.length < 2) return <p className="chart-empty">The first year has not yet run &mdash; start the engine.</p>;
  const first = series[0];
  const now = series[series.length - 1];
  const x = (i: number) => ((series[i].period - first.period) / (now.period - first.period)) * 100;
  const years = { from: first.period, to: now.period, periods: series.map((y) => y.period) };
  const y = (max: number) => (v: number) => 100 - (v / max) * 100;
  const highest = (values: number[]) => Math.max(...values, 1) * 1.1;

  const share = series.map((s) => (s.surplus_pence > 0 ? (s.rent_pence / s.surplus_pence) * 10000 : 0));
  const grain = series.map((s) => s.grain_price_ppm);
  const land = series.map((s) => s.land_price_pence);
  const topShare = Math.min(highest(share), 10000);
  // Grain moves by a few parts in a hundred, so its scale begins near its lowest price.
  const spread = Math.max(Math.max(...grain) - Math.min(...grain), 20_000);
  const lowGrain = Math.max(Math.min(...grain) - spread * 0.15, 0);
  const topGrain = Math.max(...grain) + spread * 0.15;
  const grainY = (v: number) => 100 - ((v - lowGrain) / (topGrain - lowGrain)) * 100;
  const opening = grainY(1_000_000);
  const topLand = highest(land.map((v) => v ?? 0));
  const crises = series.some((s) => s.crisis);
  return (
    <>
      <h4 className="pc-h">Over the run</h4>
      <YearPlot
        label="Rent as a share of surplus-value"
        {...years}
        max={topShare}
        format={formatBP}
        height={120}
        marks={series.flatMap((s, i) => (s.crisis ? [{ period: s.period, value: share[i] }] : []))}
        readout={(i) => (
          <>
            <span>year {series[i].period}</span>
            <span>
              <i className="yp-key gt-rent" /> rent {formatBP(share[i])} of surplus-value, {formatPence(series[i].rent_pence)}
            </span>
            {crises && (
              <span>
                <i className="yp-mark-key" /> {series[i].crisis ? "a year of crisis" : "marks a crisis"}
              </span>
            )}
          </>
        )}
      >
        <path className="gt-area" d={seriesArea(share, x, y(topShare), 100)} />
        <path className="yp-line gt-rent" d={lineWithGaps(share, x, y(topShare))} />
      </YearPlot>
      <YearPlot
        label="The price of grain, against 100 at the opening"
        {...years}
        min={lowGrain}
        max={topGrain}
        format={index}
        height={80}
        readout={(i) => (
          <>
            <span>year {series[i].period}</span>
            <span>
              <i className="yp-key gt-grain" /> price of grain {index(grain[i])}, against 100 at the opening
            </span>
            <span>the scale does not begin at zero</span>
          </>
        )}
      >
        {opening > 0 && opening < 100 && <line className="yp-line without" x1="0" x2="100" y1={opening} y2={opening} />}
        <path className="yp-line gt-grain" d={lineWithGaps(grain, x, grainY)} />
      </YearPlot>
      {land.every((v) => v === null) ? (
        <p className="chart-empty">Without an average rate of interest above nothing, land has no price.</p>
      ) : (
        <YearPlot
          label="The price of the land"
          {...years}
          max={topLand}
          format={formatPenceShort}
          height={120}
          readout={(i) => (
            <>
              <span>year {series[i].period}</span>
              <span>
                <i className="yp-key gt-land" /> price of the land {formatPenceOrDash(land[i])}
              </span>
            </>
          )}
        >
          <path className="yp-line gt-land" d={lineWithGaps(land, x, y(topLand))} />
        </YearPlot>
      )}
      <p className="gr-note">
        {rent.land_price_pence !== null
          ? `The price of land is the year’s rent capitalised at the average rate of interest, now ${formatPPM(averagePPM)}. It`
          : "The price of land"}{" "}
        rises with the rent, and also when interest falls: it <em>&ldquo;has a tendency to rise, even independently of
        the movement of ground-rent&rdquo;</em> (Ch. 37). Rent in turn{" "}
        <em>&ldquo;may also increase without a rise in price of the agricultural product&rdquo;</em> (Ch. 46)
        {now.rent_pence > first.rent_pence && now.grain_price_ppm < first.grain_price_ppm
          ? ", as it has over the years shown, in which grain grew cheaper."
          : "."}
      </p>
    </>
  );
}
