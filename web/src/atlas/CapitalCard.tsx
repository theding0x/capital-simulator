import { useId } from "react";
import type { DistributionSnapshot, FieldCapital } from "../types";
import type { SurfaceView } from "./surface";
import { formatPence } from "./animation";
import { titlesOf } from "./titles";

interface CapitalCardProps {
  capital: FieldCapital;
  distribution: DistributionSnapshot;
  allCapital: number;
  view: SurfaceView;
  onClose: () => void;
}

/** Pounds with a minus sign for a loss. */
function signed(pence: number): string {
  return pence <= -50 ? "−" + formatPence(-pence) : formatPence(Math.max(0, pence));
}

function Row({ label, pence, swatch, sum }: { label: string; pence: number; swatch?: string; sum?: boolean }) {
  return (
    <div className={sum ? "cc-row sum" : "cc-row"}>
      <dt>
        {swatch && <i className={"gr-sw " + swatch} aria-hidden="true" />}
        {label}
      </dt>
      <dd>{signed(pence)}</dd>
    </div>
  );
}

/** One capital of the surface. "As it appears" gives only the forms that meet the eye;
 *  "as it is" sets what it produces beside what it receives. */
export function CapitalCard({ capital: c, distribution, allCapital, view, onClose }: CapitalCardProps) {
  const headingId = useId();
  const price = c.cost_price_pence + c.profit_pence + c.rent_pence;

  return (
    <section className="cc" aria-labelledby={headingId}>
      <div className="cc-head">
        <h2 id={headingId}>{c.name}</h2>
        <button type="button" onClick={onClose} aria-label={`Close the card on ${c.name}`}>
          &times;
        </button>
      </div>
      <p className="cc-sub">
        Capital advanced: {formatPence(c.total_pence)}
        {c.status === "halted" && ", at a standstill"}
      </p>
      {view === "appears" ? (
        <>
          <dl>
            <Row label="Cost-price" pence={c.cost_price_pence} />
            <Row label="Profit" pence={c.profit_pence} />
            {c.rent_pence > 0 && <Row label="Rent paid for the land" pence={c.rent_pence} />}
            <Row label="Price of the year's product" pence={price} sum />
          </dl>
          <p>
            The profit is given as an excess of the price over the cost-price,{" "}
            <em>&ldquo;and it remains a mystery where this surplus originated&rdquo;</em> (Ch. 2).
          </p>
        </>
      ) : (
        <AsItIs c={c} price={price} distribution={distribution} allCapital={allCapital} />
      )}
    </section>
  );
}

function AsItIs({
  c,
  price,
  distribution,
  allCapital,
}: {
  c: FieldCapital;
  price: number;
  distribution: DistributionSnapshot;
  allCapital: number;
}) {
  const titles = titlesOf(c, distribution, allCapital);
  const difference = titles.total - c.surplus_pence;
  const loss = titles.enterprise <= -50;

  return (
    <>
      <h3>The year&rsquo;s product</h3>
      <dl>
        <Row label="Value (c + v + s)" pence={c.cost_price_pence + c.surplus_pence} />
        <Row label="Price at which it sells" pence={price} />
        <Row label="Surplus-value produced" pence={c.surplus_pence} swatch="s" />
      </dl>
      <h3>{titles.rent > 0 ? "What the capital and the landowner receive" : "What the capital receives"}</h3>
      <dl>
        <Row label={loss ? "Loss of enterprise" : "Profit of enterprise"} pence={titles.enterprise} swatch="e" />
        <Row label="Interest" pence={titles.interest} swatch="i" />
        {titles.rent > 0 && <Row label="Rent, for the landowner" pence={titles.rent} swatch="r" />}
        <Row label="Total" pence={titles.total} sum />
      </dl>
      <p>
        {titles.rent > 0 && aboveValue(difference)}
        {titles.rent === 0 && difference >= 50 &&
          `It receives ${formatPence(difference)} more than its own workers produced. This is surplus-value of other trades, drawn to it through a price above value.`}
        {titles.rent === 0 && difference <= -50 &&
          `Its workers produced ${formatPence(-difference)} more than it receives. The difference goes to other trades, through a price below value.`}
        {titles.rent === 0 && Math.abs(difference) < 50 && "It receives as much surplus-value as its own workers produced."}
      </p>
      <p>
        {titles.interest === 0 && Math.abs(c.profit_pence) < 50
          ? "No profit is left to this capital this year."
          : titles.interest === 0
          ? "No interest is paid this year, so the whole profit is profit of enterprise."
          : loss
            ? "The interest due on its capital is more than its profit. The enterprise makes a loss, which the broken rim of its ring marks."
            : titles.enterprise < 50
              ? "Interest takes the whole of its profit this year."
              : "Interest is reckoned on the whole capital, whether it is borrowed or not."}
      </p>
      {c.merchant_profit_pence >= 50 && (
        <p>
          A second reading: of its profit of {formatPence(c.profit_pence)}, the merchant who sells the
          product takes {formatPence(c.merchant_profit_pence)}. This is not a further part, as it too
          divides into interest and profit of enterprise.
        </p>
      )}
    </>
  );
}

/** Of a capital that pays rent, whose price holds more than the capital itself receives. */
function aboveValue(difference: number): string {
  if (difference >= 50)
    return `Its product sells for ${formatPence(difference)} more than its value. The excess is surplus-value of other trades. Of the total, the landowner draws the rent and the capital keeps the rest.`;
  if (difference <= -50)
    return `Its product sells for ${formatPence(-difference)} less than its value, and this surplus-value goes to other trades. Of the total, the landowner draws the rent and the capital keeps the rest.`;
  return "Its product sells at its value. Of the total, the landowner draws the rent and the capital keeps the rest.";
}
