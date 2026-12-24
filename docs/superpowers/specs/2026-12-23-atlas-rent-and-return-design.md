# Atlas: rent, money and the return to the surface (step 5)

Status: proposed, awaiting Aaron's approval. No code yet.
Plan: <https://claude.ai/artifact/PeueYGEeEMMbafxLWaQB3F>
Follows: `2026-12-23-atlas-credit-design.md` (step 4, merged as #646)
Issues: the rent part of #642, #636, and in the finance service #403, #618, #619, #623, #624, #625, #626
Vault: Vol. III Ch. 37–52; Vol. II Ch. 2, 8, 15, 17

## What changes for the reader

Rent is the last figure on the Atlas that is still a fixed formula: 15% of the surplus-value.
Step 5 adds farming to the economy, and rent then comes from the run.

The contradiction is this. Land has no value, because no labour made it, yet it has a price
and yields an income. The income is surplus-value, which landed property withholds from the
division among capitals. The owner of the land takes part in the result and has no part in production.

With rent in place, every part of the new value has an owner. The section can then end where Marx
says Volume III is heading: its forms "approach step by step the form which they assume on the
surface of society" (Ch. 1). The reader goes back to the rings they started from, and can now open them.

- A fourteenth capital, farming, on five soils.
- Three rebuilt exhibits: ground-rent, the trinity, and the surface itself.
- One new exhibit in the Vol. II section: money tied up and set free.
- One new lever: the power of landed property.

## Calls open to correction

1. **Rent acts on the run.** This matters most. Until now it was only displayed. From now on capitals
   draw the average profit after rent, and landlords consume what they receive. Marx says the landlord takes a share
   of the product "to chaffer away or squander" (Ch. 48). At year 60 the total capital is £394,000. If rent were
   accumulated like profit, it would be £494,000.
2. **Two rates are shown.** The falling-rate chart keeps surplus-value ÷ capital, because Marx presents that law
   "before going on to the division of profit into different independent categories" (Ch. 13). Elsewhere the average
   rate is the one capitals draw, "already limited by the deduction of rent" (Ch. 48). At the opening
   they are 11.5% and 10.2%.
3. **Differential rent is paid out of the total surplus-value.** Marx says that competition here "creates a false social
   value", which society "overpays" as a consumer (Ch. 39). On the Atlas the sum of prices equals the sum of values, so
   what is overpaid for grain must be missing elsewhere. I take it from the profit of all capitals. This is
   an interpretation: Marx names society as the consumer who pays, and does not say how that agrees with the equality of the two sums.
4. **Later investments on the same soil yield less.** I assume 7% less for each doubling. Marx treats constant, falling
   and rising yields, and rejects the view that rent *requires* a movement to ever worse soil (Ch. 39). Technical
   progress works against the decline, and in the trial it slightly outweighs it.
5. **Landlords withhold half of what they could.** Whether absolute rent takes the whole excess of value over the
   price of production or a part "will depend wholly on the relation between supply and demand" and on the land newly
   cultivated (Ch. 45). The new lever starts at 50%.

## Approaches

| Approach | Consequence |
|---|---|
| Keep the 13 capitals and compute rent by a better formula | No farmer, no worker on the land, and nothing for absolute rent to come from |
| **Farming as a fourteenth capital, invested on five soils** | Both kinds of rent follow from the run. Every total grows by the farming capital |
| Demand for grain from the population, and grain prices that set wages | Closest to a full account, but it needs physical quantities for every trade, and the wage would no longer be a lever |

I recommend the second. It takes from Marx the assumption that "total demand keeps pace with the increase in the total
product" (Ch. 39).

## Farming

| | |
|---|---|
| Capital advanced | £4,000, 7.1% of the new total of £56,400 |
| Composition | 75c + 25v, as in Marx's example (Ch. 45): a year's cost of £2,400 + £800 |
| Rate of surplus-value | 100% as seeded, 122% after the pressure of the reserve army, like the other trades at 100% |
| Turnover | Once a year, since "the land bears grain once a year" (Vol. II Ch. 13): 90 days of work, 180 of growth, 30 in stock, 45 to sell, 15 to buy |

The amounts of capital and of days are assumptions. Winter grain "needs about nine months to mature" (Vol. II Ch. 13), which work
and growth together make up. Farming accumulates, renews its plant and goes through
crises like the other trades. It is seeded by a new migration.

### The soils

The five soils are those of Engels's Table XI (Ch. 43), yielding 18, 16, 14, 12 and 10 bushels for equal capital, from E to A.
The first investment on each is £70. Later ones double the capital on that soil, and yield 7% less than the one before.
The farming capital, at the opening prices of plant, goes to the investment with the best yield, then the next, until it is used up.
"The limit, up to which additional capital may be invested in the same leasehold" is set by the competing
investments on worse soil (Ch. 45), and here also the reverse.

The worst investment in use regulates the price. It need not be on the worst soil:

- At the opening soil A lies idle. The worst investment is the seventh on soil E.
- By year 60 soil A is cultivated and yields differential rent, because poorer investments on better soil regulate the price.
  This is the case of Ch. 44.

### The two rents

For each investment, **differential rent** = (its yield ÷ the worst yield − 1) × the worst investment's price of production,
including absolute rent.

**Absolute rent** = the lever × (surplus-value produced in farming − average profit on its capital). It is zero unless the
composition of farming (c ÷ v) is below the social average, which is Marx's condition (Ch. 45), and also zero if the difference is not positive.
Below the average composition, the workers of the farm produce more surplus-value than
the farmer may keep.

The average rate then follows in one step, without iteration, from

**average profit on all capital = total surplus-value − differential rent − absolute rent**

because both rents are linear in that rate. The code solves it in integers. At the opening:

| | |
|---|---|
| Farming: value of the product | £4,178 |
| Cost-price + average profit | £3,200 + £406 |
| Absolute rent, half of £572 | £286 |
| Differential rent | £489 |
| Price of the product | £4,381, or £203 above value |

The other trades sell £203 below value, taken together. Total prices still equal total values.

Marx's own case is reproduced (Ch. 45). Two equal capitals of 85c + 15v and 75c + 25v, at 100%, sell at 120 each without landed
property. With its full power they sell at 115 and 125. In between, prices lie "between the two extremes".

**Below full mobility** (step 2's lever) the order is fixed. Both rents are reckoned as above. Absolute rent is taken from the
farm's own surplus-value. Differential rent is then taken from what every capital has left, in proportion. Of the remainder each
capital keeps the immobile part and pools the rest by capital advanced, as now. At full mobility this gives the formula above. The trial
ran only at full mobility, so this rule is untried.

**If the rents reckoned exceed all surplus-value**, both are reduced in the same proportion until they equal it, and the average profit is
zero. The rent of each investment is reduced likewise.

**The price of grain** is always the price of the farm's whole product ÷ its whole yield. Without that reduction this equals the
worst investment's price of production ÷ its yield.

## The trial calculation

A copy of the present model with farming added, default levers, 200 years:

| Year | S ÷ capital | Average rate after rent | Rent ÷ S | Differential | Absolute | Price of grain | Price of land |
|---|---|---|---|---|---|---|---|
| 0 | 11.5% | 10.2% | 11.9% | £489 | £286 | 100 | £19,100 |
| 10 | 11.1% | 9.8% | 11.9% | £674 | £396 | 99 | £25,900 |
| 30 | 9.8% | 8.4% | 13.8% | £1,397 | £690 | 99 | £71,200 |
| 60 | 7.8% | 6.7% | 15.0% | £3,167 | £1,456 | 96 | £169,100 |
| 100 | 6.0% | 4.9% | 19.3% | £8,818 | £2,997 | 95 | £548,100 |

- **Rent rises while grain grows cheaper.** Marx insists on this possibility (Ch. 46). As long as the
  soils can all go on competing, "the more capital is invested in the land" the more rent rises (Ch. 43).
- **The price of land rises for two reasons**, more rent and lower interest. From year 0 to 60 rent rises 6.0 times
  and the price of land 8.9 times. "The price of land has a tendency to rise, even independently of the movement of ground-rent" (Ch. 37).
- **The crises stay where they are,** at years 14, 24 … 94, and one is added at year 104. In every one interest still takes
  the whole profit left after rent, and in no other year.
- **Total capital** at year 60 is £394,300, against £392,700 now.

The lever at its ends, at year 60:

| Power of landed property | Rent ÷ S | Total capital |
|---|---|---|
| 0%, only differential rent | 9.0% | £431,100 |
| 50% | 15.0% | £394,300 |
| 100% | 21.7% | £359,200 |

So landed property slows accumulation. It appears "superfluous and harmful at a certain stage of development, even from
the point of view of the capitalist mode of production" (Ch. 37).

## The exhibits

### 1. Money tied up and set free (Vol. II Ch. 2, 8, 15, 17)

In the Vol. II section, after the plant. The money that capitals must hold, over the last 60 years, in four layers: money to buy materials
and labour-power, the wear fund that waits for new plant, money recovered from plant scrapped in a crisis, and the hoards that wait to be
invested. At the opening the first two are £1,100 and £21,700, and the others are empty. It rises for years and is spent when plant is renewed.

- **Set free.** If every trade sold ten days sooner, or at once where it now takes less, £1,100 at the opening would leave the circuit
  as money. Marx calls this a "plethora" that comes from "the mere contraction of the period of turnover" (Ch. 15).
- **Where does the money come from that buys the surplus?** The capitalists draw out more than they advanced. The card shows who spends it:
  the capitalists' and landlords' own consumption, and what is accumulated. "The problem itself
  therefore does not exist" (Ch. 17): goods need money to circulate whether they contain surplus-value or not. The money itself
  comes from gold producers or from credit, which the run does not show. The card says so.

### 2. Ground-rent (Vol. III Ch. 37–46), rebuilt

- **The terrain.** Every investment in use is a step, as wide as its capital and as high as its yield, coloured by soil. The
  worst one draws the line of the regulating price. What stands above the line is differential rent.
- **The farmer's price** as one bar: cost-price, average profit, absolute rent, differential rent, with a mark at the value.
- **The lever:** the power of landed property.
- **Over the run,** two plots: rent as a share of the surplus-value, and the prices of grain and of land.

### 3. Revenues and classes (Vol. III Ch. 48–52), rebuilt

The trinity card moves after rent and becomes one picture read in two directions.

- **As it is.** The year's living labour creates v + s. It divides into wages, interest, profit of enterprise and rent, at
  £5,017 + £2,290 + £3,436 + £775 at the opening.
- **As it appears.** The same four sums, drawn as growing from capital, land and labour, as if from three sources. The sums do not
  change, only the direction of the arrows.
- **Constant capital stands apart.** It is part of the product's value but nobody's income (Ch. 49).
- **Classes.** Wage-labourers, capitalists and landlords with their revenues, and Marx's own objection that revenue alone does not
  make a class (Ch. 52). The text then breaks off, and so does the card.

### 4. The return to the surface

- After the revenues, a button leads back up: *"Return to the surface"*. It goes straight to the rings. The
  round button at the edge of the page still moves one level at a time.
- The surface gets a switch: **as it appears / as it is.** The page opens on the first. The return turns on the second.
- *As it appears:* the rings as now.
- *As it is:* the outer band of each ring, whose width is the profit and rent the capital **receives**, is divided by title: profit of
  enterprise, interest and, on the farm, rent. The merchant's share is not a fourth part, since it overlaps the first two; the
  card gives it as a second reading.
- Choosing a ring opens a card with its value, its price, the surplus-value it produced and the parts it receives. Today the rings only
  react to the pointer. They become clickable, and a list of the capitals does the same by keyboard. Below full mobility a trade may owe
  more interest than its profit. The card then shows a loss.
- The rings must stop overlapping (#636), more so with a fourteenth. Each keeps its place relative to the others: all orbit
  at one common speed, spaced so that they do not touch.

The four mystifications of the fetishism thread stay below the return. The genesis stratum already has the
chapters on early merchants, usury and older rents (Ch. 20, 36, 47) and does not change.

### Snapshot fields

| Where | Fields |
|---|---|
| Each capital | `average_profit_pence`, `rent_pence` |
| `aggregate` | `avg_rate_of_profit_bp` becomes the rate after rent; new `surplus_rate_on_capital_bp` is S ÷ capital |
| `rent` | `soils`, `investments` (soil, order, capital, yield in thousandths, differential and absolute rent), `regulating_yield`, `price_index_ppm`, `value_pence`, `price_pence`, `landed_power_bp`, `series` of 60 years (year, rent, surplus-value, price of grain, price of land, crisis) |
| `circulation` | `money_series` of 60 years (year, purchase fund, wear fund, recovered from scrapped plant, hoards, crisis), `freed_by_ten_days_pence` |
| `trinity` | `interest_pence` and `enterprise_pence` beside wages and rent |

The present `grades` and `waterline_pence` go. The lever joins the others in the levers endpoint.

### Which rate goes where

The one rate of today is used on many cards, so each has to be settled:

| Where | Rate or sum from now on |
|---|---|
| Surface centre, vital signs, `distribution.general_rate_bp` | After rent |
| Falling-rate chart (`series.pprime_bp`), crises, the crisis test, the turnover comparison | S ÷ capital, unchanged |
| "One product, read twice" | S ÷ capital, since the profit there is not yet divided |
| Equalisation table | Price = cost-price + average profit + rent, with a rent column. The two sums still agree. The general rate is after rent |
| Merchant's share | Divides the profit after rent. `producers_rate_bp` = (S − rent) ÷ producers' capital |
| "Profit divided" | The bar is all surplus-value, labelled S ÷ capital, with the rate after rent beside it |
| Interest over the years (`credit_series.pprime_bp`) | After rent, because interest is limited by the profit that remains |
| Bills due | The producer's price includes the farm's rent |

The sentences that call rent "an assumed 15%" go, on two cards and in `docs/architecture.md`. Existing tests that equate the two rates or
fix rent at 15% are rewritten to these rules, not removed.

## Repairs to the chapter panels

The new cards link to these panels, so their errors come first:

- **#403 (Ch. 48):** profit counts after rent, as Aaron decided: 17 + 3 + 80 = 100. The vault spec now says the opposite and changes first.
- **#624 (Ch. 47):** capitalist rent is an excess over the average profit, not a deduction from it. The spec changes first.
- **#618, #619 (Ch. 45):** absolute rent takes the compositions into account and cannot exceed value − price of production.
- **#623 (Ch. 46):** the poorest mine yields no differential rent.
- **#625, #626 (Ch. 43, 42):** the case of rising price gets the figures of Table XXII, and the falling price one unit of money.

## Limits

- **Rent moves in steps.** In most years it hardly changes. When a worse investment comes into use it can rise by a quarter or more, as in year 27
  (£1,475 to £1,915).
- **Absolute rent has a threshold.** Farming also differs from the average in turnover and plant, so a small absolute rent
  can remain just below the average composition, and it then stops at once. This happens far from the seeded values.
- **The gap in composition never closes.** Farming and industry mechanise at the same pace, so absolute rent does not vanish by itself.
  Marx considers that the difference may vanish as farming progresses (Ch. 45).
- **The price of grain does not move wages.** They stay a lever. Location, building land, mines and the
  colliery's rent (Ch. 46) are not simulated.
- **The wear fund is not lent.** The new exhibit shows that it is several times larger than the hoards. If banks lent it too, interest would be
  much lower. I leave step 4 as approved and say it on the card.
- **After year 100** rent goes on rising, to 31% of surplus-value at year 200 and 67% at year 600. By about year 1,000 it takes the
  whole, and accumulation ends. Further crises fall between years 672 and 974. This follows from the assumed 7% fall in yields
  with every doubling of capital. It is not a law that Marx states: he treats constant, falling and rising yields alike.
- **The 7% is a calibration.** It was chosen because progress then slightly outweighs the fall, so that rent rises while grain cheapens.
  Lesser falls do this too; at 10% grain grows dearer. A lever from 0% to 10%, added at Aaron's word on 23 December 2026, opens the
  assumption to test. In year 200 rent takes 3% of the surplus-value at 0%, 12% at 3%, 28% at 5%, 31% at 7% and 50% at 10%.
- **With extreme levers** the rents reckoned can exceed all surplus-value, for example with a wage of £60 at the opening. Rent then takes all of it
  and the average profit is zero. Marx would no longer call such payments rent, but a deduction from profit or wages.

## What the plan still leaves open

Reproduction year by year, the fifth exhibit of the Vol. II section, is not in this step. The departments still always
balance (#641), and Vol. II Ch. 21 has five open errors (#604–#607, #620). Together with uneven growth of
the trades (#638) it would make a sixth step.

## Order of work

1. The vault specs of Ch. 45, 47 and 48, as a pull request in red-vault.
2. The repairs in the finance service.
3. Farming and rent in the model, with the snapshot fields and the lever.
4. The exhibits and the return.

Steps 2 to 4 go into one pull request, as in step 4, unless Aaron prefers to merge them apart.

## Tests

- Marx's case of Ch. 45: 120 and 120 without landed property, 115 and 125 with its full power.
- Table XI: one equal investment on each soil gives rents of 0, 12, 24, 36 and 48 shillings, 120 in all.
- Every year of 200: wages + interest + profit of enterprise + rent = v + s, and Σ prices = Σ values, to the penny.
- Without farming in the field, the run is that of step 4 with no rent.
- With farming at or above the average composition, absolute rent is zero at every setting of the lever.
- At mobility 0, 50, 99.95 and 100% the sums hold, and 99.95% comes close to the result at 100%.
- In one and the same year, more power of landed property gives more rent and a lower average rate. Over a run, full power leaves less
  capital than none. (Year by year, rent itself can be lower with more power, because growth was slower.)
- The investment that regulates the price yields no differential rent, and every other yields some or none.
- The crisis years are 14, 24 … 104, and only in them does interest take the whole profit after rent.
- 0 ≤ rent ≤ surplus-value with every lever at its limits, over 10,000 years, without overflow.
- In the browser: the rings do not overlap at years 0, 60 and 200, and the return works by keyboard and at phone width.

The model will use integers, so figures may differ slightly from the trial.
