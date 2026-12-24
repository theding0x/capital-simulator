import type { DistributionSnapshot, FieldCapital } from "../types";

/** What one capital receives of the year's surplus-value, divided by title. */
export interface TitlesOfCapital {
  interest: number;
  enterprise: number; // below 0 where the interest due exceeds the profit
  rent: number;
  total: number; // profit + rent
}

/** Interest is reckoned on the whole capital advanced, whether it is borrowed or not
 *  (Vol. III Ch. 23). What is left of the profit is profit of enterprise. */
export function titlesOf(
  c: FieldCapital,
  distribution: Pick<DistributionSnapshot, "interest_pence">,
  allCapital: number
): TitlesOfCapital {
  const interest =
    allCapital > 0 ? Math.round(distribution.interest_pence * (c.total_pence / allCapital)) : 0;
  return {
    interest,
    enterprise: c.profit_pence - interest,
    rent: c.rent_pence,
    total: c.profit_pence + c.rent_pence,
  };
}
