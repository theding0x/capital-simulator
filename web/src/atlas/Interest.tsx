import type { AggregateVitals, CreditYear, DistributionSnapshot } from "../types";
import { formatBP, formatPence, formatPenceShort, formatPenceOrDash, formatPPM, lineWithGaps, seriesArea } from "./animation";
import { jumpTo } from "./jump";
import { Reading } from "./GeneralRate";
import { YearPlot } from "./YearPlot";

/** What the plots over the credit series share: the years, and a point for each. */
function overYears(series: CreditYear[]) {
  const from = series[0].period;
  const to = series[series.length - 1].period;
  return { from, to, periods: series.map((y) => y.period), x: (i: number) => ((series[i].period - from) / (to - from)) * 100 };
}
const height = (max: number) => (v: number) => 100 - (v / max) * 100;
const highest = (values: (number | null)[]) => Math.max(...values.map((v) => v ?? 0), 1) * 1.1;
const NotYet = () => <p className="chart-empty">The first year has not yet run &mdash; start the engine.</p>;
const Crisis = ({ now }: { now: boolean }) => (
  <span>
    <i className="yp-mark-key" /> {now ? "a year of crisis" : "marks a crisis"}
  </span>
);

/** Vol III · Ch. 21–24: one mass of surplus-value, divided by its place of work and by its owners. */
export function ProfitDivided({ distribution: d, aggregate }: { distribution: DistributionSnapshot; aggregate: AggregateVitals }) {
  const s = aggregate.surplus_pence;
  const rent = d.trinity.rent_pence;
  return (
    <section className="gr-card" data-testid="profit-divided">
      <div className="strat-eyebrow">Vol III &middot; Ch. 21&ndash;24 &mdash; interest and profit of enterprise</div>
      <h3 className="strat-h">One surplus-value, divided twice</h3>
      <p className="strat-gloss">
        The first bar divides the year&rsquo;s surplus-value, once rent is taken off, by where the capital works; the second
        by who has a title to it. The second hides the first: to the lender it does not matter what the borrower does with
        the money.
      </p>
      <Reading
        title="By where the capital works"
        rate={`surplus-value ÷ capital advanced; after rent, ${formatBP(aggregate.avg_rate_of_profit_bp)}`}
        rateBP={aggregate.surplus_rate_on_capital_bp}
        parts={[
          { label: "rent", pence: rent, tone: "r" },
          { label: "producers", pence: s - rent - d.merchant_profit_pence, tone: "s" },
          { label: "merchants", pence: d.merchant_profit_pence, tone: "m" },
        ]}
        value={s}
      />
      <Reading
        title="By title"
        rate="on the capital advanced, the rate of interest"
        rateBP={d.interest_rate_bp}
        parts={[
          { label: "rent", pence: rent, tone: "r" },
          { label: "interest", pence: d.interest_pence, tone: "i" },
          { label: "profit of enterprise", pence: d.enterprise_pence, tone: "e" },
        ]}
        value={s}
      />
      <p className="gr-note">
        {s - rent <= 0
          ? "No profit is left to divide this year. "
          : d.interest_share_bp === null
          ? "There is no idle money to lend, and so no rate of interest. "
          : `Interest takes ${formatBP(d.interest_share_bp)} of the profit left after rent. `}
        Capitalists who work with their own capital make the same division in thought. In this way it becomes one
        of kind: interest seems the fruit of owning capital, and profit of enterprise the fruit of using it (Ch. 23).
        The lender sees only M&thinsp;&mdash;&thinsp;M&prime;, <em>&ldquo;money creating more money&rdquo;</em> (Ch. 24).
      </p>
      <p className="gr-note">
        Only the totals are shown. The lender is assumed to accumulate the same part of income as the
        producer, so interest does not change how fast capital grows. Rent slows it, because landowners
        are assumed to consume all they receive.
      </p>
      <p className="gr-links">
        Work the examples: <a href="#/chapters/v3-ch21">Ch. 21, interest-bearing capital</a>
        <a href="#/chapters/v3-ch23">Ch. 23, profit of enterprise</a>
        <a href="#/chapters/v3-ch24">Ch. 24, the fetish of interest</a>
      </p>
    </section>
  );
}

/** Vol III · Ch. 22, 30, 32: the rate of interest through the cycle, and the money that lies idle. */
export function InterestCycle({ distribution: d }: { distribution: DistributionSnapshot }) {
  const series = d.credit_series;
  const crises = series.filter((y) => y.crisis);
  const idle = series.map((y) => (y.advanced_pence > 0 ? (y.idle_money_pence / y.advanced_pence) * 10000 : 0));
  const topRate = highest(series.flatMap((y) => [y.pprime_bp * 100, y.interest_ppm, y.average_interest_ppm]));
  const topIdle = highest(idle);
  return (
    <section className="gr-card" data-testid="interest-cycle">
      <div className="strat-eyebrow">Vol III &middot; Ch. 22, 30, 32 &mdash; the rate of interest</div>
      <h3 className="strat-h">Cheap while money lies idle, dear when it is called for</h3>
      <p className="strat-gloss">
        No law of its own fixes the rate of interest. It moves with the demand for the money that lies idle. In
        ordinary years that is the money called out for investment. In a crisis sales stop, and bills that
        otherwise cancel one another must be paid in money. Then{" "}
        <em>&ldquo;the demand for loan capital is a demand for means of payment&rdquo;</em> (Ch. 32), and interest
        can rise to its limit, the whole of the profit left after rent.
      </p>
      {series.length < 2 ? (
        <NotYet />
      ) : (
        <>
          <YearPlot
            label="The rate of interest and the rate of profit after rent"
            {...overYears(series)}
            max={topRate}
            format={formatPPM}
            marks={crises.map((y) => ({ period: y.period, value: y.interest_ppm ?? 0 }))}
            readout={(i) => (
              <>
                <span>year {series[i].period}</span>
                <span>
                  <i className="yp-key rate" /> rate of profit after rent {formatBP(series[i].pprime_bp)}
                </span>
                <span>
                  <i className="yp-key interest" /> rate of interest {formatPPM(series[i].interest_ppm)}
                </span>
                <span>
                  <i className="yp-key average" /> its ten-year average {formatPPM(series[i].average_interest_ppm)}
                </span>
                {series.some((y) => y.crisis) && <Crisis now={series[i].crisis} />}
              </>
            )}
          >
            <path className="yp-line average" d={lineWithGaps(series.map((y) => y.average_interest_ppm), overYears(series).x, height(topRate))} />
            <path className="yp-line rate" d={lineWithGaps(series.map((y) => y.pprime_bp * 100), overYears(series).x, height(topRate))} />
            <path className="yp-line interest" d={lineWithGaps(series.map((y) => y.interest_ppm), overYears(series).x, height(topRate))} />
          </YearPlot>
          <YearPlot
            label="Idle money as a share of the capital advanced"
            {...overYears(series)}
            max={topIdle}
            format={formatBP}
            height={80}
            readout={(i) => (
              <>
                <span>year {series[i].period}</span>
                <span>
                  <i className="yp-key mass" /> idle money {formatPence(series[i].idle_money_pence)}, {formatBP(idle[i])} of the
                  capital advanced
                </span>
              </>
            )}
          >
            <path className="yp-area" d={seriesArea(idle, overYears(series).x, height(topIdle), 100)} />
            <path className="yp-line mass" d={lineWithGaps(idle, overYears(series).x, height(topIdle))} />
          </YearPlot>
        </>
      )}
      <p className="gr-note">
        This year {formatPence(d.loanable_pence)} can be lent: {formatPence(d.idle_money_pence)} in hoards when the
        year opened, and the profit accumulated since. The bills for goods not yet sold stand at{" "}
        {formatPence(d.bills_due_pence)}. The hoards are lent here as if all of them were money. Part of them exists only
        as unsold goods, as <button type="button" className="rp-jump" onClick={jumpTo("made-and-bought")}>What was made, and what was bought</button>{" "}
        in Volume II shows.
      </p>
      <p className="gr-note">
        Marx gives the order, <em>&ldquo;a low rate of interest generally corresponds to periods of
        prosperity&rdquo;</em> and its maximum to the crisis (Ch. 22), but no formula. The measure used here is the
        model&rsquo;s: the part of the profit that interest takes is demand for money divided by its supply. In a crisis
        that part is usually the whole. Since profit is then low, the rate on capital can be higher in an earlier year
        of heavy renewal.
        {crises.length > 0 && (
          <>
            {" "}
            After a crisis Marx has loan capital lying idle <em>&ldquo;in great quantities&rdquo;</em> (Ch. 30). Here
            interest usually takes some years to reach its lowest, because the scrapped plant is replaced at once.
          </>
        )}
      </p>
      <p className="gr-links">
        Work the examples: <a href="#/chapters/v3-ch22">Ch. 22, the rate of interest</a>
        <a href="#/chapters/v3-ch30">Ch. 30, money-capital and real capital</a>
        <a href="#/chapters/v3-ch32">Ch. 32, the conclusion</a>
      </p>
    </section>
  );
}

/** Vol III · Ch. 25, 29: claims on future surplus-value, priced by the average rate of interest. */
export function PaperAndCapital({ distribution: d, aggregate }: { distribution: DistributionSnapshot; aggregate: AggregateVitals }) {
  const series = d.credit_series;
  const top = highest(series.flatMap((y) => [y.share_price_pence, y.stock_price_pence]));
  const unpriced = series.every((y) => y.share_price_pence === null);
  const real = aggregate.total_social_capital_pence;
  const paper = d.fictitious_pence;
  const longest = Math.max(real, paper ?? 0, 1);
  const bars = [
    { label: "Capital advanced", pence: real, tone: "tl-year" },
    { label: "Its titles, if all of it were held in shares", pence: paper, tone: "cr-paper" },
  ];
  return (
    <section className="gr-card" data-testid="paper-capital">
      <div className="strat-eyebrow">Vol III &middot; Ch. 25, 29 &mdash; fictitious capital</div>
      <h3 className="strat-h">Paper has a price of its own</h3>
      <p className="strat-gloss">
        A title to a yearly income is priced as though the income were interest:{" "}
        <em>&ldquo;Every periodic income is capitalised by calculating it on the basis of the average rate of
        interest&rdquo;</em> (Ch. 29). The price therefore falls when that average rises, and rises when it falls,
        whatever the capital behind it. A government stock stands for none, since the state has spent the money.
      </p>
      {series.length < 2 ? (
        <NotYet />
      ) : unpriced ? (
        <p className="chart-empty">No money lies idle, so there is no rate of interest and no price.</p>
      ) : (
        <YearPlot
          label="The price of a share and of a government stock"
          {...overYears(series)}
          max={top}
          format={formatPenceShort}
          marks={series.flatMap((y) => (y.crisis ? [{ period: y.period, value: y.share_price_pence ?? 0 }] : []))}
          readout={(i) => (
            <>
              <span>year {series[i].period}</span>
              <span>
                <i className="yp-key share" /> share of £100 in the total capital {formatPenceOrDash(series[i].share_price_pence)}
              </span>
              <span>
                <i className="yp-key stock" /> government stock paying £3 a year {formatPenceOrDash(series[i].stock_price_pence)}
              </span>
              {series.some((y) => y.crisis) && <Crisis now={series[i].crisis} />}
            </>
          )}
        >
          <path className="yp-line stock" d={lineWithGaps(series.map((y) => y.stock_price_pence), overYears(series).x, height(top))} />
          <path className="yp-line share" d={lineWithGaps(series.map((y) => y.share_price_pence), overYears(series).x, height(top))} />
        </YearPlot>
      )}

      <h4 className="pc-h">Real capital and its paper</h4>
      <div className="cr-bars">
        {bars.map((b) => (
          <div key={b.label}>
            <span>
              {b.label} <b>{formatPenceOrDash(b.pence)}</b>
            </span>
            <div className="tl-track">
              <i className={b.tone} style={{ width: `${((b.pence ?? 0) / longest) * 100}%` }} />
            </div>
          </div>
        ))}
      </div>
      <p className="gr-note">
        {paper === null
          ? "Without an average rate of interest above nothing, no income can be capitalised, and paper has no price. "
          : `At an average rate of interest of ${formatPPM(d.average_interest_ppm)}, the profit left after rent is worth ${formatPence(paper)}. `}
        The titles add nothing to the capital they stand beside. They are{" "}
        <em>&ldquo;accumulated claims, or legal titles, to future production&rdquo;</em> (Ch. 29). The average is the mean
        of the last ten years, so one crisis hardly moves it: a share falls only a little, because profit
        falls, and the government stock may even rise. Marx describes a sharp fall of both, with forced sales,
        which are not simulated. Joint-stock companies are not simulated either, hence the &ldquo;if&rdquo;.
      </p>
      <p className="gr-links">
        Work the examples: <a href="#/chapters/v3-ch25">Ch. 25, credit and fictitious capital</a>
        <a href="#/chapters/v3-ch29">Ch. 29, bank capital</a>
      </p>
    </section>
  );
}
