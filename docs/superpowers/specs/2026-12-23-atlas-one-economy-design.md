# Atlas: one economy, read at each depth (step 1)

Status: approved by Aaron on 2026-12-23 and implemented.
Plan: <https://claude.ai/artifact/PeueYGEeEMMbafxLWaQB3F>

## Intent

Aaron asked for more in the Atlas sections for Volumes II and III, and chose
"one economy, read at each depth": the same 13 capitals should turn over,
equalise, borrow and pay rent. The later exhibits need that economy to exist.
This step builds it and corrects the figures already on screen.

The contradiction to resolve is between the part and the whole. The surface
shows many capitals, and the abode shows the total social capital, but neither
is derived from the other. Here the total becomes the sum of the capitals, and
each capital in turn is governed by the total through the general rate of profit.

## Goals

- One set of c, v and s behind every figure in the snapshot.
- Accumulated surplus-value produces further surplus-value (#627).
- One general rate of profit, with its fall computed from the run (R-4cb462 in #611).
- Departments that satisfy the condition of reproduction (#603).
- Revenues that sum to v + s (#602).

## Not in this step

- New exhibits. Those begin with step 2.
- Crises and the counteracting causes (step 3), interest and credit (step 4),
  simulated agriculture (step 5).
- Any change to the chapter services, their endpoints or the vault specs.
- Persistence. Runs stay in memory, per session.

## Approaches considered

| Approach | Trade-off |
|---|---|
| A. Scale the abode to the surface totals | Smallest change, but the two would still move independently after the first period |
| B. Capitals as the base; each accumulates its own surplus-value | One economy, but the rate of profit *rises* for about 40 periods (below) |
| **C. Capitals as the base; each accumulates the average profit** | One economy, and the rate falls. It needs the general rate as a mechanism from the start |

C is proposed. A throwaway calculation over the 13 seeded capitals compared B
and C, with an accumulation rate of 50%:

| Period | B: c/v | B: rate of profit | C: c/v | C: rate of profit | C: mass of profit |
|---|---|---|---|---|---|
| 0 | 8.9 | 10.4% | 8.9 | 10.4% | £5,460 |
| 10 | 7.2 | 12.8% | 10.3 | 10.9% | £9,642 |
| 20 | 7.3 | 14.3% | 13.3 | 10.1% | £15,064 |
| 40 | 10.3 | 14.7% | 21.8 | 7.6% | £26,941 |
| 60 | 16.4 | 12.1% | 33.6 | 5.4% | £36,365 |

In B the labour-intensive trades keep all the surplus-value they produce, so
they outgrow the rest and pull the social composition down. Pooling the
surplus-value and sharing it by capital advanced (Vol. III Ch. 9) removes that.
In C the rate falls while the mass of profit rises (Vol. III Ch. 13). The
small rise before period 10 comes from the growing reserve army raising the
rate of surplus-value, which Ch. 14 lists among the counteracting causes.

## Design

### The capitals

Each field capital gains `constant_pence`, `variable_pence` and its **own rate of
surplus-value**, s′ᵢ. The seeds hold only cost-price and surplus-value, so the
split follows from that rate: **v = seeded s ÷ s′ᵢ**, **c = cost-price − v**.

The rates differ because the working day differs. Marx does assume one rate for
all spheres in Vol. III Ch. 8–10. Ch. 10 calls it a tendency, "assumed by us for
the sake of theoretical simplification", and adds that it is "in reality" an
"actual premise" of capitalist production, although "more or less obstructed by
practical frictions causing more or less considerable local differences".
The Ch. 8 spec already gives every `ProductionSphere` its own `SRate`.

Where *Capital* gives a figure, it is used. Except for the mill, the rate is
(day − 5 hours) ÷ 5 hours, holding necessary labour at 5 of the 10 hours the
Atlas already takes as the normal day.

| Capital | s′ᵢ | Basis |
|---|---|---|
| Spinning mill | 154% | Vol. I Ch. 9: £80 ÷ £52 |
| Lucifer matches | 170% | Ch. 10: days of 12 to 14 or 15 hours; 13.5 taken |
| Bakery | 140% | Ch. 10: from 11 p.m. to between 1 and 6 p.m.; 12 hours taken, net of rest |
| Steelworks | 140% | Ch. 10: 12-hour shifts, meals not deducted |
| Calico print and dye | 110% | Ch. 10 note: 10½ hours in dye-works from 1862 |
| Colliery | 60% | Ch. 15: adults in 8-hour shifts |
| The other seven | 100% | No adult figure found; the 10-hour day is assumed |

The pottery and the brickfield probably belong above 100%, since Ch. 10 reports a
15-hour day for a child in the potteries.

The **average rate is a result**, Σs ÷ Σv, and never an input. It opens at 108%
before the reserve army acts on it, and moves as the weights of the capitals
change. The differences between capitals are held constant in this step. Their
partial equalisation through the migration of labour (Ch. 10) could follow in step 2.

The seeded figures are read as yearly, since each carries a year as its period.

### The abode

`ConstantPence` and `VariablePence` become sums over the capitals. The seeded
wage (£25) and the ratio of supply to employment (150 : 120) are kept, giving
169 employed of about 211. The three levers act on every capital. The working-day lever
sets the average rate, and each capital keeps its ratio to that average.

### One period

1. The reserve army sets the wage and raises every capital's rate of surplus-value
   in the same proportion.
2. Each capital produces s = v × s′ᵢ. The sum is S.
3. The general rate is **S ÷ total capital advanced**, not S ÷ cost-price.
4. Each capital receives S × (its advance ÷ total advance). Remainders are
   distributed so that Σ profit = Σ surplus-value to the penny.
5. Each capital accumulates α of that profit, divided into new c and new v at
   its own marginal composition. Its cost-price and its advance grow by the same sum.
6. Displacement renews part of the old capital at the marginal composition, as now.

Marginal composition becomes a property of each capital. It starts at the
capital's own composition and closes 3% of its distance to the 99% cap each
period; displacement is 10%. The present values, 5% and 18%, were set for an
opening c/v of 2. On this field they halve the rate by about period 40 and let
the mass of profit decline by period 60.

### What each section then reads

- **Surface.** Rings grow by accumulated average profit. The hover card's rate
  and the centre use the same denominator, which they do not today.
- **Volume I.** Same displays, fed by the sums.
- **Volume II.** Department I's share of the total product is
  `(C + ΔC) ÷ (C + V + S)`, where ΔC is the new constant capital. Applied to
  both departments at the social composition, it satisfies
  I(v + Δv + consumed s) = II(c + Δc), and I(v + s) = II(c) when nothing is
  accumulated. The card is labelled as the proportion reproduction *requires*.
- **Volume III.** The falling-rate chart plots the run's own history. Rent
  becomes a deduction: profit = s − rent, and wages + profit + rent = v + s.
  Until agriculture is simulated, total rent is set at 15% of s and the
  terrain is scaled to it. The share follows the example in the Ch. 48 spec (rent 3
  of a surplus of 20); it remains an assumption, and the card says so.

## What will look different

- The opening composition in Volume I is 8.9 instead of 2.
- The average rate of profit opens at 10.4% and moves, where it was fixed at 10.9%.
- The crisis marks leave the falling-rate chart until step 3 gives them a cause.
- Rent falls from about £38,000 to about £820 at the opening.

## Constraints

- Integer pence and basis points throughout. A run of 10,000 periods must not overflow.
- New snapshot fields are mirrored in `web/src/types.ts`; none is removed.
- Reduced-motion behaviour is unchanged.

## Tests

- Σ c, Σ v and Σ s over the capitals equal the abode's figures in every period.
- The average rate equals Σs ÷ Σv and lies between the lowest and highest individual rates.
- Σ profit = Σ s exactly.
- With accumulation, s in the next period exceeds s in the last at constant rates.
- The rate at period 60 is below the opening rate, and the mass above it.
- The department condition holds, within rounding, at α = 0%, 50% and 100%.
- Wages + profit + rent = v + s.
- A Playwright check confirms one rate of profit across the rail, the surface and Volume III.

## Left to the builder

File layout inside `internal/observatory`, the rounding method, and whether the
general-law step is shared with `internal/simulation` or reworked there.

## Calls made here, open to correction

1. Individual rates of surplus-value, from the table above. Five hours of necessary
   labour in every trade, and 100% for the seven trades without a figure, are assumptions.
   (Corrected after Aaron's review; the first draft used a uniform 100%.)
2. The general rate as a mechanism now, not only as a display in step 2.
3. The two new calibration values, 10% and 3%.
4. Departments shown as the required proportion, not by sorting the 13 trades.
   Sorted by trade they cannot balance: at the opening, I(v + s) is about
   £5,500 against £9,400 for II(c). That comparison may merit its own exhibit.
5. Rent at 15% of surplus-value until agriculture is simulated.
