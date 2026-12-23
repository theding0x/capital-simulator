# Atlas: time and turnover (step 3)

Status: approved by Aaron on 2026-12-23. Part A is built; part B is not.
Plan: <https://claude.ai/artifact/PeueYGEeEMMbafxLWaQB3F>
Follows: `2026-12-23-atlas-general-rate-design.md` (step 2, merged as #633 and #643)

## Intent

Step 2 showed the average rate of profit forming. It left out time. Each capital
carries a turnover number, but it only sets the speed of a ring (#641), and the
rate of profit falls in a smooth line that nothing ever interrupts.

The contradiction this step should show is that capital exists only in motion, yet
must tie itself up in order to move. Selling creates no value, but it holds capital
fast. Machinery raises productivity, but binds the capital for years. "The cycle of
interconnected turnovers embracing a number of years, in which capital is held fast
by its fixed constituent part, furnishes a material basis for the periodic crises"
(Vol. II Ch. 9). Crises should therefore come out of the turnover of fixed
capital, and not from a timer.

**In short:** in a trial calculation, crises come about every ten years, which is the
life of the plant. They come only if much of the plant was bought at about the same
time, and they stop after year 94.

## Goals

- Turnover time affects the capital advanced, the annual rate of surplus-value and
  the rate of profit.
- Crises arise from conditions in the economy. No rule names a year.
- Three exhibits in the Vol. II section, and the falling-rate chart rebuilt.
- The opening figures of step 2 do not change.

## Calls open to correction

1. **The bunched opening matters most.** Without it there are no crises. Marx grounds the
   length of the cycle in the turnover of fixed capital, but he adds that "periods in
   which capital is invested differ greatly and far from coincide in time" (Ch. 9).
   That they coincide is this model's assumption, not his, and the card will say so.
2. **Assumed figures:** 40% of accumulation invested at once, the threefold release of
   hoards, scrapping after half the life, and the fourth root for cheaper plant. None
   is from *Capital*. The ten-year life follows Marx's decennial cycle.
3. **Crises end after about a century.** If 30% of profit is accumulated and not 50%, they
   last to year 164, but the growth you now see is slower.
4. **Production does not stop in a crisis.** Accumulation stops and plant is written off,
   but the workers stay on, and written-off plant runs until it is replaced. When I let
   it stand idle, the model fell into a violent three-year cycle. This understates what
   Marx describes, "unemployed capital" beside unemployed workers (Vol. III Ch. 15 §3).
5. **Five turnover numbers are corrected** (below). With the seeded ones the crises fall in
   the same years.
6. **Hoards are left out of the capital advanced,** and so out of the rate of profit. They
   reach 21% of it at most. Step 4 turns them into loan capital.

## Not in this step

- **Credit,** interest and merchant's capital (step 4); rent (step 5).
- **Disproportion between the departments,** the other half of #641. The two
  departments go on being shown as if replacement equalled wear and
  all accumulated profit were invested in its own year. A line on the card states how
  much was in fact hoarded or released; who buys the product meanwhile is left to step 4.
- **Centralisation,** and capital moving between trades.
- **New levers.** The simulation engine needs no migration.

## Part A: the model

One turn of the Atlas is a year.

### Fixed and circulating capital

The seeds give each capital its total advance *K*, its annual cost-price *k*, its
surplus-value and its turnovers *n*. They fit together if *n* is the turnover of the
**circulating** part, and the remainder of the advance is fixed capital:

**K = F + (k − wear) ÷ n**, with **wear = F ÷ 10**.

*F* follows from the seeds. At the opening it is £42,557 of the £52,400 advanced.
Plant lasts ten years. Each year's wear is set aside as money until the plant is
replaced, and remains part of the capital advanced (Ch. 8).

For the same plant, shortening the turnover releases circulating capital and raises the rate of profit
(Vol. III Ch. 4). The annual rate of surplus-value is **S′ = s′ × n** (Ch. 16).

Five seeded turnover numbers do not suit the circulating part. A gas-works would sell
its gas once a year. I would correct them in the Atlas's own table of trades and leave
the seeded rows alone:

| Trade | Seed | Proposed | Reason |
|---|---|---|---|
| Gas-works | 1 | 6 | Gas is consumed as it is made |
| Colliery | 2 | 8 | Coal is raised and sold continuously |
| Steelworks | 2 | 4 | As the textile mill |
| Locomotive works | 1 | 2 | Building one takes three months (Ch. 12), and it must then be sold |
| Tannery | 8 | 5 | Tanning alone takes one and a half to two months (Ch. 13) |

The low seeds would fit the turnover of the whole capital, plant included, which
Ch. 9 distinguishes from this one. Since *K* is kept, the corrections move capital between
the fixed and circulating parts and leave every opening rate of profit as it is.

### Accumulation and renewal

| Approach | Consequence |
|---|---|
| Crises on a fixed cycle | The scripted chart that step 1 removed |
| Accumulation spread evenly over the years, as now | No crisis in any run |
| **Accumulation partly hoarded, and invested when plant is renewed** | Investment comes in waves, and crises can follow from it |

The third is proposed.

- **40% of the accumulated profit is invested at once.** It hires at the capital's
  present composition: capital "continues growing for a time on its given technical
  basis, and attracts additional labour power in proportion to its increase" (Vol. I
  Ch. 25 §3).
- **60% is hoarded** as "latent money-capital" (Vol. II Ch. 2). It is invested when
  plant wears out: if a tenth of the plant is renewed, three tenths of the hoard is
  released.
- **Renewal changes the composition.** The renewed part of the capital employs labour
  at the level given by your approved rule, 40% less per pound. The long-run path is
  similar to that of step 2, and slower, but the dismissal of workers now has a cause: "the old capital
  periodically reproduced with change of composition, repels more and more of the
  labourers" (Ch. 25 §2).
- **Labour supply** still grows at 80% of the rate of capital, now averaged over ten
  years, because a population cannot follow one year's wave of investment.

### Plant becomes cheaper

As productivity rises, plant costs less to replace (Vol. III Ch. 14). Its price is
taken as **(opening c/v ÷ present c/v)^¼**. When c/v is 16 times the opening, plant
costs half as much. Raw material is not cheapened. This answers #637: the fall is slowed by a cause.

### When a crisis breaks out

In the year when three conditions hold together:

1. total capital grew,
2. the mass of surplus-value did not, and
3. the wage rose.

This is modelled on the limiting case Marx calls absolute over-production of capital: "the increased capital C + ΔC
would produce no more, or even less, profit", owing to "a rise in the money-value of
the variable capital (because of increased wages)" (Vol. III Ch. 15 §3).
It is one cause of crises among several. Crises are "always prepared by precisely a
period in which wages rise generally" (Vol. II Ch. 20).

Its effects:

- No accumulation that year. The accumulated half of the profit is all hoarded.
- All plant is written down to what it would cost now.
- Plant past half its life is scrapped, and its unrecovered value is lost.
- The next year it is renewed from the wear fund and, as far as it reaches, the hoard: "premature renewals
  … are mainly enforced by catastrophes or crises" (Vol. II Ch. 8).

Renewals are thus bunched again. "A crisis always forms the starting-point of large
new investments", and so "a new material basis for the next turnover cycle" (Ch. 9).

A lever can also bring on a crisis at once: raising the wage in year 5 is enough, since the
conditions are read from the present state.

At the opening, the plant is 3 to 7 years old, bought around the crisis of 1866. The
seeds are dated 1871. That plant falls due in years 2 to 6 without a crisis, because the
hoards released with it are still small.

### One year, in order

For each capital: *K* advance, *F* plant with its wear fund, *v* and *cc* the annual variable
and circulating constant capital, *v\** the variable capital that wholly modern plant would
employ (at the opening, v\* = v), *L* = 10.

1. The wage follows last year's idle workers, or is bid up, as in step 2.
2. Wear = plant in use ÷ L; s and the general rate follow. Written-off plant bears no wear.
3. The price of plant = (opening C/v\* ÷ present C/v\*)^¼, and never rises.
4. Test for a crisis. None can follow directly on another.
5. Of the profit drawn, half is consumed (the accumulation lever). Of the other half, 40% is
   invested and 60% hoarded; in a crisis all is hoarded.
6. *In a crisis,* each batch of plant is revalued at the present price. The part already
   recovered, (age + 1) ÷ L, is kept and the rest is lost. The recovered part of a write-down
   goes to the hoard. Batches with age + 1 ≥ L ÷ 2 are scrapped, and their recovered part waits
   for next year.
7. *Otherwise,* batches with age + 1 = L are replaced at the present price, and what that
   saves is invested. Plant scrapped last year is replaced from its recovered part, topped
   up from the hoard. All other batches grow a year older.
8. If the share *h* of F is renewed, v falls by h × (v − v\*). The share that wore out, and
   not that scrapped, releases three times itself of the hoard, at most all of it.
9. The sum *a* so invested adds Δv = a × v ÷ K, Δcc = a × cc ÷ K and Δv\* = 0.6 × a × v\* ÷ K.
   It pays for (Δv + Δcc) ÷ n; the rest buys new plant.
10. Labour supply grows by 80% of the mean growth of total capital over the last ten years.
    Before there is a history, that growth is taken as 5%.

### What a throwaway calculation gives

Crises break out in years 14, 24, 34 and so on to 94, nine in all.

| Year | Rate of profit | The same, with no crises | c/v | Idle workers | Wage | Mass of profit |
|---|---|---|---|---|---|---|
| 0 | 10.5% | 10.5% | 8.9 | 20% | £22.50 | £5,524 |
| 20 | 9.7% | 9.2% | 10.4 | 24% | £22.11 | £10,002 |
| 60 | 7.0% | 6.4% | 17 | 35% | £20.74 | £27,664 |
| 100 | 5.3% | 4.7% | 28 | 45% | £19.47 | £57,533 |
| 190 | 3.1% | 2.9% | 60 | 56% | £17.97 | £199,774 |

The first crisis, year by year:

| Year | Rate of profit | Capital advanced | Mass of profit | Wage | Idle | |
|---|---|---|---|---|---|---|
| 12 | 10.2% | £80,228 | £8,181 | £22.51 | 20% | Old plant falls due, hoards are released |
| 13 | 10.1% | £89,740 | £9,038 | £22.47 | 15% | Second wave |
| 14 | 9.4% | £95,927 | £9,009 | £23.17 | 16% | **Crisis.** 5% of capital destroyed |
| 15 | 10.2% | £89,399 | £9,112 | £23.02 | 18% | One-year rise on the smaller capital |
| 16 | 9.2% | £95,823 | £8,838 | £22.72 | 24% | Plant replaced, workers dismissed |
| 17 | 9.7% | £97,590 | £9,480 | £22.06 | 22% | Recovery on lower wages |

### Is the cycle built in?

I ran controls to find out.

| Change | Crises in 200 years |
|---|---|
| None | 9, every ten years |
| Plant bought evenly, a tenth each year | **None** |
| Plant lasts 7 years | 8, every seven years |
| Plant lasts 13 years | 8, every thirteen years |
| Plant lives differ by trade, 8 to 12 years | None |
| One trade alone (the colliery) has plant lasting 11 years | None |
| Opening ages spread over 2 to 8 years, not 3 to 7 | None |
| Opening ages 4 to 6 years | 20, at intervals of two or ten years |
| Constant capital does not become cheaper | 9 |
| Half the profit accumulated (default) → 30% | 16 |
| → 90% or 100% | None |
| Labour supply grows at 70% of capital, not 80% | 27, at intervals of two to ten years |
| Working day longer, so that every s′ is half as high again | None |
| Mobility of capital 0% | None |

The length of the cycle follows the life of the plant, which is Marx's claim. Its existence
depends on renewals falling due together, which is not.

The table also shows the limits:

- **The cycle is sensitive.** In 300 runs with the assumed figures drawn at random, 181 had
  eight crises or more.
- **It dies out** after year 94. A wave of investment still raises the wage, but too little
  to stop the mass of surplus-value from growing. Marx describes no such end. Crises return
  after year 1,800, once the labouring population has reached its ceiling of 2.5 million.
- **Faster accumulation removes crises,** against what Ch. 25 §1 would lead one to expect. The
  likely reason is that labour supply here follows the growth of capital.

I would state the first two on the card, and not tune any of them away.

## Part B: the exhibits

The first three stand in the Vol. II section, before the two departments.

### 1. The time of a capital (Ch. 5, 12–14)

One bar for each trade, as long as one turnover in days (360 ÷ n), in five parts:
working period, natural processes, materials in stock, selling, buying. The first three are
time of production (Ch. 5), but only the first creates value. Selling lasts until payment.

```
Tannery           72 days | work 10 | tanning 45          | stock 3 | sell 9 | buy 5 |
Locomotive works 180 days | work 90            | stock 15 | sell 60       | buy 15 |
Bakery            30 days | work 1 | flour in stock 20    | sell 1  | buy 8 |
```

The division of each bar is an illustrative assumption, except where Marx gives a
figure, and the card says so. The split changes nothing in the model; the total does.

| | Days | Work | Nature | Stock | Sell | Buy |
|---|---|---|---|---|---|---|
| Spinning mill | 72 | 7 | 0 | 10 | 45 | 10 |
| Tannery | 72 | 10 | 45 | 3 | 9 | 5 |
| Steelworks | 90 | 20 | 0 | 10 | 50 | 10 |
| Textile mill | 90 | 12 | 0 | 8 | 60 | 10 |
| Bakery | 30 | 1 | 0 | 20 | 1 | 8 |
| Matches | 60 | 5 | 5 | 5 | 35 | 10 |
| Pottery | 90 | 15 | 15 | 5 | 45 | 10 |
| Brickfield | 120 | 10 | 40 | 5 | 55 | 10 |
| Calico | 90 | 15 | 10 | 5 | 50 | 10 |
| Brewery | 120 | 10 | 60 | 30 | 10 | 10 |
| Colliery | 45 | 5 | 0 | 5 | 30 | 5 |
| Gas-works | 60 | 1 | 0 | 9 | 45 | 5 |
| Locomotive works | 180 | 90 | 0 | 15 | 60 | 15 |

### 2. The turnover ladder (Ch. 9, 16)

The 13 trades ranked by turnovers a year. At the opening:

| | Turnovers | s′ | Annual rate, s′ × n | Whole capital turns over |
|---|---|---|---|---|
| Bakery | 12 | 140% | 1,680% | 0.75 times a year |
| Colliery | 8 | 60% | 480% | 0.80 |
| Spinning mill | 5 | 154% | 769% | 0.80 |
| Locomotive works | 2 | 100% | 200% | 0.80 |

The colliery exploits its workers least, yet its annual rate is more than twice that
of the locomotive works. The annual rate makes surplus-value appear to come from
circulation (Ch. 16). The card sets s′ beside it to dispel that appearance.

### 3. Fixed capital and the cycle (Ch. 8–9)

- **The age of the plant:** ten columns, plant by years of use. The bunch can be seen
  moving towards the end of its life. In the year after a crisis, a separate column shows
  plant awaiting replacement.
- **Renewal and new investment, year by year,** with each crisis marked.
- A line of text gives the years until the largest bunch falls due.

### 4. The falling rate, rebuilt (Vol. III Ch. 13–15)

- Crises are marked on the line. `crisis` in the series, false since step 1, becomes real.
- A second line shows the rate **without the counteracting causes**: the opening rate of
  surplus-value, and plant at its opening price. At year 190 it stands at 1.4%, against
  3.1% on the main line. The causes "hamper, retard, and partly paralyse this fall"
  (Ch. 14). It is a comparison made each year on the same v and the same plant, not a
  second history. In years 4 to 9 and 14 it lies slightly above the main line, because
  wages then stand above their opening level. The card explains this.
- The series is thinned to 120 points in a long run, which would drop crises. Crisis years
  are therefore kept in a list of their own, and never thinned.

### New fields in the snapshot

All money is in integer pence, and `web/src/types.ts` mirrors the names.

| Where | Fields |
|---|---|
| Each capital | `turnovers_per_year`, `fixed_pence`, `circulating_pence`, `annual_surplus_rate_bp`, `turnover_days` (work, nature, stock, sell, buy) |
| Vol. II | `plant_by_age` (ten sums), `plant_awaiting_pence`, `hoard_pence`, `hoarded_pence` (net, this year), `cycle_series` (year, renewed, newly invested, crisis) |
| Vol. III | `without_causes_bp` in each point of the series, `crises` (year, capital destroyed, rate before and after) |

## The chapter models

The exhibits link to chapter panels that would contradict them.

- **#610 (Ch. 15):** a write-down must reduce *c* alone: p′ = s ÷ ((1 − w)c + v). For
  80c + 20v + 10s and a 30% write-down the rate is 13.16%, not 14.29%. The crisis record
  gains c, v and s, by a new migration that also corrects the seeded rows.
- **#621 (Ch. 14):** the forces must act on c, v and s′ cumulatively over the periods, so
  that the relative fall is smaller with them than without.

The vault specs come first. I cannot push to red-vault, so I will attach the change
as a patch, as I did for Ch. 9.

## Order of work

1. **Finance service:** #610 and #621.
2. **Part A,** as one pull request with 1. It closes #637.
3. **Part B,** as a second. It closes the turnover half of #641.

## Tests

- Opening K, c, v, s and general rate are those of step 2, to the penny.
- For every capital and year, K = plant and wear fund + (cc + v) ÷ n.
- No money appears from nowhere: value lost in a crisis plus capital, hoards and
  consumption account for all profit, to the penny.
- The default run has a crisis in year 14 and at ten-year intervals to at least year 64.
- With evenly aged plant there is no crisis in 200 years; with a seven-year life the
  intervals are seven years.
- With no accumulation, no crises occur, and after the wage settles only the plant's age
  changes.
- The year after a crisis the rate of profit is higher than in the crisis year.
- The rate at years 60, 190 and 400 falls each time, and the mass rises.
- The rate without counteracting causes exceeds the actual rate only in years 4 to 9 and 14.
- Paid wage × workers = v. Σ prices = Σ values and Σ profit = Σ s, in crisis years too.
- With F, cc and v held, raising n for a trade raises its own rate of profit.
- A crisis year stays in the list of crises however long the run.
- 10,000 years with extreme levers do not overflow.

The Go model uses integers, so its figures may differ slightly from those above. If the
crisis years move, I will report it and correct this document.
