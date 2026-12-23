import type { AggregateVitals, DistributionSnapshot, FieldCapital } from "../types";
import { formatBP, formatPence, formatPenceOrDash } from "./animation";
import { GeneralRate } from "./GeneralRate";
import { TRPFChart } from "./TRPFChart";
import { RentTerrain } from "./RentTerrain";
import { FetishismThread } from "./FetishismThread";

interface TotalityProps {
  distribution: DistributionSnapshot;
  capitals: FieldCapital[];
  aggregate: AggregateVitals;
}

/** Vol III · the totality — profit, the general rate, its fall, distribution + the trinity fetish. */
export function Totality({ distribution, capitals, aggregate }: TotalityProps) {
  const d = distribution;
  const tiles = [
    {
      k: "General rate · p̅′",
      v: formatBP(d.general_rate_bp),
      sub: "Σs ÷ total capital advanced",
      tone: "gold",
    },
    {
      k: "Rate of interest",
      v: d.interest_rate_bp === null ? "–" : formatBP(d.interest_rate_bp),
      sub: "a share of the profit left after rent",
      tone: "lead",
    },
    {
      k: "Fictitious capital",
      v: formatPenceOrDash(d.fictitious_pence),
      sub: "if the whole capital were held in shares",
      tone: "",
    },
  ] as const;

  return (
    <div className="strat-inner">
      <GeneralRate capitals={capitals} aggregate={aggregate} />

      <section className="trpf-card">
        <div className="strat-eyebrow">
          Vol III &middot; Ch. 13&ndash;15 &mdash; the tendential fall of the rate of profit
        </div>
        <p className="strat-gloss">
          A rising organic composition drives <span className="g">p&#x0305;&#x2032;</span> down.
          Where capital accumulates fast enough, the <span className="l">mass</span> of profit rises
          as the rate falls. A growing reserve army depresses wages below the value of
          labour-power, which raises the rate of surplus-value and slows the fall. The chart is
          the whole of this run. When accumulation raises the capital and not the mass of
          profit, a <span className="r">crisis</span> breaks out: <em>&ldquo;always but momentary and
          forcible solutions of the existing contradictions&rdquo;</em> (Ch. 15). Plant is written
          off, and in the earlier cycles the rate then recovers for a time.
        </p>
        <TRPFChart series={d.dist_series} crises={d.crises} />
      </section>

      <div className="stat-row">
        {tiles.map((t) => (
          <div className={"stat" + (t.tone ? " " + t.tone : "")} key={t.k}>
            <div className="stat-k">{t.k}</div>
            <div className="stat-v">{t.v}</div>
            <div className="stat-sub">{t.sub}</div>
          </div>
        ))}
      </div>

      <section className="trinity-card">
        <div className="strat-eyebrow" style={{ color: "var(--gold)" }}>
          Vol III &middot; Ch. 48 &mdash; the trinity formula
        </div>
        <div className="trinity-row">
          <div className="trinity-cell">
            <span className="tc-src">Capital</span>
            <span className="tc-arrow">&rarr;</span>
            <span className="tc-rev">interest</span>
          </div>
          <div className="trinity-cell">
            <span className="tc-src">Land</span>
            <span className="tc-arrow">&rarr;</span>
            <span className="tc-rev">rent</span>
          </div>
          <div className="trinity-cell">
            <span className="tc-src">Labour</span>
            <span className="tc-arrow">&rarr;</span>
            <span className="tc-rev">wages</span>
          </div>
        </div>
        <p className="trinity-note">
          <em>
            &ldquo;An enchanted, perverted, topsy-turvy world.&rdquo;
          </em>{" "}
          The culminating mystification &mdash; each revenue appears to spring from its
          own source, when all are parts of the new value that labour creates, and profit,
          interest and rent come from surplus-labour alone.
        </p>
        <p className="trinity-note" style={{ marginTop: "8px", color: "var(--ink-dim)", fontSize: "0.74rem" }}>
          Wages {formatPence(d.trinity.wages_pence)} + profit {formatPence(d.trinity.profit_pence)}{" "}
          + rent {formatPence(d.trinity.rent_pence)} = v + s. Rent is a deduction from
          surplus-value. Its share, 15%, is an assumption until agriculture is simulated.
        </p>
      </section>

      <section className="rent-card">
        <div className="strat-eyebrow">
          Vol III &middot; Ch. 37&ndash;47 &mdash; the ground-rent terrain
        </div>
        <p className="strat-gloss">
          Equal capital on soils of differing fertility: the <span className="l">worst soil</span> in
          cultivation regulates the market price &mdash; the waterline &mdash; and yields no
          differential rent. More fertile soils clear more output at that price, and the surplus
          profit rises above the waterline as <span className="g">differential rent</span>. From
          agriculture&rsquo;s lower organic composition, landed property exacts an{" "}
          <span className="r">absolute rent</span> on every soil. Land price is the rent
          capitalised at the average rate of interest of ten years.
        </p>
        <RentTerrain rent={d.rent} averageInterestPPM={d.average_interest_ppm} />
      </section>

      <FetishismThread />
    </div>
  );
}
