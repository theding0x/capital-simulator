import type { AggregateVitals, DistributionSnapshot, FieldCapital } from "../types";
import { GeneralRate } from "./GeneralRate";
import { InterestCycle, PaperAndCapital, ProfitDivided } from "./Interest";
import { MerchantShare } from "./MerchantShare";
import { ReturnToSurface } from "./Return";
import { Revenues } from "./Revenues";
import { TRPFChart } from "./TRPFChart";
import { GroundRent } from "./RentTerrain";
import { FetishismThread } from "./FetishismThread";

interface TotalityProps {
  distribution: DistributionSnapshot;
  capitals: FieldCapital[];
  aggregate: AggregateVitals;
  onReturn: () => void;
}

/** Vol III · the totality — profit, the general rate, its fall, its division, rent and the revenues. */
export function Totality({ distribution, capitals, aggregate, onReturn }: TotalityProps) {
  const d = distribution;

  return (
    <div className="strat-inner">
      <GeneralRate capitals={capitals} aggregate={aggregate} />

      <section className="trpf-card">
        <div className="strat-eyebrow">
          Vol III &middot; Ch. 13&ndash;15 &mdash; the tendential fall of the rate of profit
        </div>
        <p className="strat-gloss">
          A rising organic composition drives the <span className="g">rate of profit</span> down.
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

      <MerchantShare distribution={d} capitals={capitals} aggregate={aggregate} />
      <ProfitDivided distribution={d} aggregate={aggregate} />
      <InterestCycle distribution={d} />
      <PaperAndCapital distribution={d} aggregate={aggregate} />

      <GroundRent distribution={d} aggregate={aggregate} />
      <Revenues distribution={d} aggregate={aggregate} />
      <ReturnToSurface onReturn={onReturn} />

      <FetishismThread />
    </div>
  );
}
