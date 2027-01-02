# Atlas: the many capitals within a trade (step 7)

Status: Aaron approved approach A on 2027-01-02; built in the same pull request (#674). The section "As built" lists where the code differs from the text.
Follows: `2026-12-23-atlas-reproduction-design.md` (step 6, merged as #648)
Issue: #638, the part left open by step 6: mergers and failures of single capitals
Vault: Vol. I Ch. 25 §2 and Ch. 32; Vol. III Ch. 15

## Where #638 stands

I replayed the default run on main (2bd651e).

| Complaint of the issue | Now |
|---|---|
| All compositions converge to about 85 | Settled. At year 200 c/v runs from 8 (bakery) to 160 (steelworks) |
| Shares of the total never change | Partly settled. The departments diverge: trades of I grow 75 to 107 times by year 200, trades of II 14 to 16 times |
| No capital is ever anything but active | Open. Each trade is one capital, so none can fail or be absorbed |

## The contradiction

Marx describes accumulation as two movements at once. It is "increasing concentration of the means of
production" and, on the other side, "repulsion of many individual capitals one from another". This
repulsion "is counteracted by their attraction" (Vol. I Ch. 25 §2). The Atlas has neither, because a
trade is a single capital, and a single capital has nothing to repel or attract.

The design therefore does not add a fifteenth thing beside the trade. It opens the trade and finds the
opposition inside it: the trade is one sphere of production and, at the same time, many capitals at war.

- **Attraction.** A larger capital accumulates faster. In a crisis the weakest is absorbed: "One
  capitalist always kills many" (Ch. 32).
- **Repulsion.** Part of the growth of a trade breaks away and founds new capitals.
- **What passes into the opposite.** Accumulation raises the capital needed to enter, so that the growth
  which once bred new capitals later shuts them out. "Smaller capitals can carry on independently in the
  various spheres of industry only in the infancy of mechanical inventions" (Vol. III Ch. 15).

## Approaches

| Approach | Consequence |
|---|---|
| **A. Divide each trade into capitals. The trade's totals do not change** | Concentration, failure, absorption and new entrants appear. Every approved figure stays as it is |
| B. The same, and let the division act on the run: larger capitals use less labour per pound | Closer to Marx, who says centralisation speeds up the change of composition. Employment, crises and all later figures move |
| C. Merge the 14 capitals with one another | A bakery absorbing a steelworks removes a trade, and with it part of a department |

I recommend A. It follows Marx's own distinction: centralisation "may result from a mere change in the
distribution of capitals already existing" and "does not in any way depend upon a positive growth in the
magnitude of social capital". B can be built on A later, with a trial of its own. Its absence is the
chief limit of A: the division is moved by the run and does not move it in return.

## The model

Each trade is divided into capitals whose sum is the trade's capital, to the penny. Each year:

1. **Growth** is divided in proportion to size^1.15. A capital twice as large accumulates about 11% more
   per pound.
2. **Losses** of a crisis or a crash are divided in proportion to size^0.5, so a small capital loses more
   per pound.
3. **Absorption.** In a crisis or a crash, a capital below a quarter of the trade's average is taken over
   by the largest.
4. **New capitals.** A tenth of the trade's growth is set apart. When it reaches the entry minimum, it
   sets up on its own. The minimum is 0.4 of the average capital, times the square root of the growth of
   c/v since the opening.

At the opening every trade has six capitals with 30, 22, 18, 14, 10 and 6% of it. None of these figures
is from *Capital*. A trade holds at most twelve capitals.

## The trial calculation

A layer in Go over the present model, default levers. It used floating point and capped no trade.
"Largest" is the share of the largest capital in its trade, averaged over the 14 trades.

| Year | Capitals | Largest | Absorbed so far | Founded so far |
|---|---|---|---|---|
| 0 | 84 | 30% | 0 | 0 |
| 14 (first crisis) | 84 | 31% | 0 | 0 |
| 60 | 78 | 38% | 14 | 8 |
| 105 | 78 | 43% | 14 | 8 |
| 200 | 78 | 49% | 14 | 8 |

Each figure was then changed on its own. The last two columns are for year 200.

| Change | Capitals | Largest |
|---|---|---|
| No advantage of size (growth ∝ size) | 91 | 32% |
| Growth ∝ size^1.05 / size^1.3 | 79 / 48 | 39% / 75% |
| Losses equal per pound / equal per capital | 83 / 57 | 42% / 59% |
| Absorbed below 0.15 / 0.4 of the average | 84 / 33 | 45% / 81% |
| No new capitals / a fifth of growth set apart | 63 / 213 | 55% / 29% |
| Entry minimum 0.26 / 1.0 of the average | 68 / 64 | 58% / 53% |

- **The direction holds in most runs, the degree does not.** The largest capital's share rises unless a
  fifth of all growth goes to new capitals. How far it rises depends on figures I chose. The exhibit must
  say so.
- **Without an advantage of size almost nothing happens.** It is the motor of the model, and an
  assumption standing for Marx's "the larger capitals beat the smaller" (Ch. 25 §2), which he derives
  from cheaper production.
- **The failures come in one wave.** All 14 are the smallest capital of each trade, because every trade
  opens alike. The build should vary the opening sizes by trade.
- **Movement slows after year 104,** when the general crises end in the default run.

## What the reader sees

One new exhibit, in the Vol. I section, "Concentration and centralisation":

- a bar for each trade, cut into its capitals;
- the share of the largest capital over the years;
- a list of what each crisis did: which capital failed, which absorbed it, and which capitals were new.

The snapshot gains, for each trade, its capitals (name, capital, share, year founded), and the years'
counts of absorbed and founded. The rings on the surface stay one to a trade. There is no new lever.

## Limits

- The division does not act on composition, employment, prices or profit of the trade (approach B).
- Trades of one department still grow almost alike. This design makes capitals unequal, not trades.
- There is no peaceful fusion by joint-stock companies, the second method Marx names (Ch. 25 §2). I
  would add it only with credit acting on accumulation, which step 4 left out.
- A failed capital's workers are not counted separately.

## Tests

- In every year, for every trade, the capitals sum to the trade's capital.
- All existing figures of the run are unchanged.
- No trade is left without a capital, and none holds more than twelve.
- With no crisis and no advantage of size, shares do not change except by new capitals.
- The run is deterministic; 10,000 years at the limits of all levers overflow nothing.

## As built

- **Opening sizes vary by trade.** The smallest capital has a weight of 5 to 8 instead of 6, so that the
  trades do not all lose a capital in the same crisis.
- **The exponent is 0.150** (154/1024), computed by repeated square roots, not floating point.
- **A trade that shrinks outside a crisis or a crash** shrinks all its capitals alike.
- **The growth set apart** stays with the sitting capitals, in proportion to size, until a new capital
  sets up. It then takes that sum from them.
- **The division is kept beside the economy,** in the run (`observatory/firms.go`), so it cannot act on it.
- **The default run:**

  | Year | Capitals | Largest | Absorbed | Founded |
  |---|---|---|---|---|
  | 0 | 84 | 30% | 0 | 0 |
  | 30 | 80 | 34% | 4 | 0 |
  | 60 | 82 | 37% | 8 | 6 |
  | 100 | 76 | 43% | 14 | 6 |
  | 200 | 75 | 49% | 15 | 6 |

- **A capital can lose everything** with the levers near their ends. It is then listed as lost, not as absorbed.
- **Tests at the limits** of the levers run for 2,000 years, not 10,000.
