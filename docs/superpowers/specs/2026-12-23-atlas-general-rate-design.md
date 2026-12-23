# Atlas: the general rate of profit (step 2)

Status: approved by Aaron on 2026-12-23. Part A is built; Part B follows.
Plan: <https://claude.ai/artifact/PeueYGEeEMMbafxLWaQB3F>
Follows: `2026-12-23-atlas-one-economy-design.md` (step 1, merged as #632)

## Intent

Step 1 made the 13 capitals the base of every figure. Step 2 should show how
they, producing surplus-value at very different rates, come to draw one average
profit (Vol. III Ch. 1–12). The contradiction is that the average depends on
differences which its own movement hides. If the simulation erases the
differences, there is nothing left to equalise.

It does erase them now. At turn 190 of the present build, compositions that
opened between 2.3 and 27 have all reached about 85. The model is therefore
repaired first, and the exhibits are built on the repair.

## Goals

- The trades stay different for as long as the run lasts.
- The rate of profit goes on falling, with no ceiling set by hand.
- The wage shown, times the workers shown, equals the wages bill.
- Two new exhibits in the Vol. III section, and one new lever.

## Not in this step

Turnover as a second cause of differing rates (Ch. 8) and crises (step 3),
interest and merchant's capital (step 4), rent (step 5). The simulation engine needs
no migration.

## Part A: repairing the model

### Composition follows accumulation

Today every new investment moves towards one ceiling of 99% constant capital.
All trades meet there, and the fall of the rate stops at about turn 170.

| Approach | Consequence |
|---|---|
| A ceiling for each trade | Differences last, but the fall still stops, at ceilings chosen by hand |
| c/v grows by a fixed percentage each turn | No ceiling, but once accumulation is slower than that percentage, v shrinks and the mass of profit falls |
| **New investment employs 40% less labour per pound than the capital it joins** | Differences last, the fall never stops, and v always grows |

The third is proposed. For an accumulated sum *a*, a capital with cost-price *k*
takes **Δv = a × 0.6 × v ÷ k**, and the rest becomes constant capital. Rising
composition is then an effect of accumulation, as in Vol. I Ch. 25 §3, where
the variable part grows "but in a constantly diminishing proportion".

Two mechanisms of step 1 become unnecessary and are removed: the marginal
composition with its ceiling, and the 10% displacement of old capital. With no
accumulation nothing changes from turn to turn, so simple reproduction is exact,
and Department I no longer leaves out a hidden part of Δc.

### The wage and the wages bill

Today the reserve army lowers the wage shown and, by a separate rule, raises the
rate of surplus-value. The two do not agree: at turn 190 the wage reads £13.64,
while v ÷ workers is £25. One rule replaces both:

- A worker in trade *i* creates a yearly new value **yᵢ = £25 × (1 + s′ᵢ)**, fixed
  by the working day. A colliery worker creates £40, a match worker £67.50.
- The paid wage *w* falls below the value of labour-power as the reserve army of
  the turn before grows, as now, with half that value as its floor.
- The capital employs v ÷ w workers, and **s′ᵢ (paid) = (yᵢ − w) ÷ w**.

The depression of wages below the value of labour-power is thus what raises the
rate of surplus-value (Vol. III Ch. 14 §2). The levers also become truer. Raising
the wage now lowers surplus-value, where at present it only reduces employment;
lengthening the day raises yᵢ and leaves the wage alone. If the wage reaches yᵢ,
that capital produces no surplus-value. The model stops at zero and shows no loss.

Added while building: if v would hire more workers than there are, the wage rises
until v is absorbed (Ch. 25 §1). Without this rule the capital would again pay
workers who do not exist (#640).

### The supply of labour

Supply now grows one for one with capital, and 91% of workers are idle by turn
190. It would grow at **80% of the rate of c + v**. At constant composition,
demand then outruns supply and the reserve is absorbed (Ch. 25 §1; by turn 60 in
the calculation below); with rising
composition the reserve grows (§3). #615 asks for both of these in the Ch. 25
service. That service is outside this step, but the same rule could close it.

### The charts of a long run

At turn 190 the falling-rate chart holds only the last 60 turns, so the fall has
scrolled away and the line looks flat. It will cover the whole run, thinned to at
most 120 points and always keeping the first and last. The arrows in the Vol. I
legend are fixed text and can contradict the lines; they will follow the data.

### What a throwaway calculation gives

| Turn | Rate of profit | Mass of profit | c/v, average | c/v, lowest to highest | s/v | Idle workers | Wage |
|---|---|---|---|---|---|---|---|
| 0 | 10.5% | £5,524 | 8.9 | 2.3 to 27 | 131% | 20% | £22.50 |
| 20 | 8.9% | £12,066 | 14.1 | 4.2 to 42 | 146% | 31% | £21.16 |
| 60 | 6.0% | £34,355 | 26.4 | 8.5 to 77 | 167% | 44% | £19.48 |
| 190 | 2.7% | £192,787 | 74.3 | 25 to 214 | 202% | 62% | £17.24 |
| 400 | 1.4% | £706,067 | 164 | 57 to 471 | 226% | 72% | £15.95 |

The rate falls from the first turn; the small early rise of step 1 disappears.
Very long runs still reach extreme compositions, because nothing yet devalues
constant capital. That is the work of crises, in step 3.

## Part B: the exhibits

Both stand in the Vol. III section, before the falling rate, in Marx's order.

### 1. From surplus-value to profit (Ch. 1–7)

One bar for the total social capital, read twice. The figures are the opening:

```
as produced    | c £37,382                    | v £4,218 | s £5,524 |   s ÷ v = 131%
as it appears  | cost-price £41,600                      | profit £5,524 |
                 profit ÷ capital advanced £52,400 = 10.5%
```

The length does not change; the division between c and v disappears. Clicking a
capital in exhibit 2 shows the same bar for that capital.

### 2. The general rate forms (Ch. 8–12)

One row per capital, ordered by composition. A dot marks its own rate, s ÷ capital
advanced, joined by a line to the general rate. Beside it stand value, price of
production, and the difference. At the opening:

| | c/v | Own rate | Value | Price of production | Difference |
|---|---|---|---|---|---|
| Bakery | 2.5 | 35.7% | £886 | £684 | −£201 |
| Colliery | 11.8 | 4.9% | £6,789 | £7,243 | +£454 |
| All 13 | 8.9 | 10.5% | £47,124 | £47,124 | £0 |

Figures are rounded to the pound.

- Value is c + v + s. Price of production is **cost-price + general rate × capital
  advanced**, not × cost-price (Ch. 9; #629).
- A line below states the two equalities, Σ prices = Σ values and Σ profit = Σ s.
  Both hold to the penny.
- The differences come from two sources: composition, and each trade's own rate of
  surplus-value. The card says so, since Ch. 9 assumes the second away.
- The exhibit links to the panels for Ch. 8, 9 and 10.

### The lever: mobility of capital

Marx says capital succeeds in the equalisation "to a greater or lesser degree"
(Ch. 10). A fourth lever runs from 0% to 100%. Each capital receives
**(1 − m) × its own surplus-value + m × the average profit**, so the total is always S.

- At 100%, the default, commodities sell at prices of production.
- At 0% they sell at their values. Trades of low composition then outgrow the
  rest: the spinning mill's share of all capital goes from 9.5% to 15.8% by turn 60.
- In between, the dots on the exhibit stop short of the line.

This is the degree of equalisation taken as given. The outflow and influx of
capital that bring it about are not simulated.

## Order of work

1. **Finance service:** correct #608 (profits must sum exactly) and #629 (profit on
   capital advanced), since the Ch. 9 panel would otherwise contradict exhibit 2.
   #629 first needs one invariant changed in the vault spec.
2. **Part A,** as one pull request.
3. **Part B,** as a second.

## Tests

- Paid wage × workers employed = v, within rounding, every turn.
- At full mobility the highest composition stays at least five times the lowest
  through turn 400.
- The rate at turns 60, 190 and 400 falls each time, and the mass rises.
- With no accumulation, every figure is the same after 60 turns.
- At constant composition the reserve army shrinks; with rising composition it grows.
- Raising the wage lever lowers the rate of profit.
- Σ prices of production = Σ values, and Σ profit = Σ s, at mobility 0%, 50% and 100%.
- At mobility 0% each capital's profit is its own surplus-value.
- The falling-rate chart keeps turn 0 at every length of run, within 120 points.
- 10,000 turns with extreme levers do not overflow.

## Calls open to correction

1. **The 40% and the 80%** are calibration, not figures from *Capital*. A higher first
   figure makes the rate fall faster; a lower second one keeps the reserve smaller.
2. **Mobility opens at 100%,** which continues the run you have now.
3. **Displacement of old capital is dropped.** Marx does describe it (Ch. 25 §2), but
   here it mainly hastened the convergence. It could return in step 3, when crises
   and moral depreciation give it a cause.
4. **No centralisation yet.** At full mobility every capital keeps its opening share
   of the total. Competition destroying some capitals belongs with crises.
