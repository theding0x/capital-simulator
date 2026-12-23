# Atlas One Economy Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Derive every figure in the Atlas snapshot from the 13 seeded capitals, governed by a general rate of profit.

**Architecture:** `observatory.Capital` embeds `circulation.FieldCapital` and adds c, v, an own rate of surplus-value and a marginal composition. One pure function, `assess`, reads the whole economy at an instant; `advance` moves it one period; the Vol. II and III derivations consume the assessment. `internal/simulation` is not changed: its `Readout` supplies employment, reserve and wage, and the persisted ticker keeps its behaviour.

**Tech Stack:** Go 1.25 (standard library only), React 18, TypeScript.

**Spec:** `docs/superpowers/specs/2026-12-23-atlas-one-economy-design.md`

## Global Constraints

- Integer pence and basis points throughout; no floats.
- A run of 10,000 periods must not overflow `int64`.
- New snapshot fields are mirrored in `web/src/types.ts`; none is removed.
- Displacement 10% (1000 bp); marginal composition closes 3% (300 bp) of its distance to 9900 bp per period.
- Individual rates of surplus-value are inputs. The average, Σs ÷ Σv, is always a result.
- `t.Parallel()` in every test; no new migration; reduced-motion behaviour unchanged.

## Decisions the spec left open

- **Working-day lever.** The run keeps the lever value L and an anchor A, the average of the capitals' own rates at the moment the lever was last set. A capital's rate is s′ᵢ × L ÷ A × (1 + reserve pressure). Ratios stay exact, and the average drifts afterwards as weights change.
- **Supply of labour** is the opening supply × (c + v) ÷ opening (c + v), capped at 2.5M. This equals growth by c + v without rounding drift.
- **Overflow.** Products go through a 128-bit `mulDiv`. Accumulation stops when the total advance would pass £1 trillion (1e14 pence).
- **Falling-rate series** ends with the present reading, so the chart, the rail and the Vol. III tile always show one rate. Period 0 is the opening.
- **Exchange line.** `keystone_exchange_pence` = I(v + Δv + consumed s) and `dept_ii_constant_pence` = II(c + Δc). At α = 0 these are I(v + s) and II(c).

## Review Focus

- The working-day lever at zero, then raised: rates return in the same ratios (Task 2).
- An empty field: zero rates, no division by zero, no `null` (Tasks 2 and 4).
- A capital whose seeded surplus exceeds its cost-price: c stays at zero or above (Task 1).
- Extreme levers for 10,000 periods: no negative figure anywhere (Task 2).
- Levers moved while paused: the snapshot changes at once, the tick does not (Task 2).

---

### Task 1: The capitals

**Files:** Create `services/simulation-engine/internal/observatory/capital.go`, `capital_test.go`.

**Interfaces — produces:**
- `type Capital struct { circulation.FieldCapital; ConstantPence, VariablePence, OwnSurplusRateBP, MarginalCompositionBP, SurplusRateBP, ProfitPence int64 }`
- `func newCapitals(seed []circulation.FieldCapital) []Capital`
- `func mulDiv(a, b, den int64) int64` (half up, 128-bit; 0 when den ≤ 0) and `func shareOut(total int64, weights []int64) []int64` (largest remainder)

- [ ] Write failing tests: the mill (s 7800-style fixture: £80 on £52) splits at 15385 bp; an unknown ID takes 10000; c + v = cost-price; surplus above cost-price gives c = 0; `shareOut(100, {1,1,1})` = {34,33,33}; `shareOut` sums exactly for uneven weights near 1e14; `mulDiv(1e14, 1e14, 1e14)` = 1e14.
- [ ] Run `go test ./services/simulation-engine/internal/observatory/`; expect undefined names.
- [ ] Implement with `math/bits`. Own rates, keyed by ID: …0401 15385; …9111 17000; …9101, …9011 14000; …9141 11000; …9161 6000; otherwise 10000.
- [ ] Run the tests; expect PASS. Commit.

### Task 2: One period of one economy

**Files:** Create `economy.go`, `economy_test.go`, `fixtures_test.go` (the 13 seeds). Modify `run.go`, `manager.go`, `run_test.go`, `manager_test.go`. Delete `field.go`, `field_test.go`.

**Interfaces — consumes:** Task 1. **Produces:**
- `type economy struct { abode simulation.AbodeState; capitals []Capital; anchorRateBP, openingSupply, openingStock int64 }`
- `func newEconomy(seed simulation.AbodeState, field []circulation.FieldCapital) economy`
- `func (e economy) assess() assessment`; `assessment` has `Readout`, `Capitals`, `C, V, S, Advanced, GeneralRateBP, NewConstantPence, NewVariablePence`
- `func (e economy) advance(a assessment) economy`; `func (e economy) applyLevers(simulation.LeverUpdate) economy`

- [ ] Write failing tests over the 13 seeds: Σc, Σv, Σs equal the abode readout in each of 60 periods; the average rate lies between the lowest and highest; Σ profit = Σ s; at constant rates s grows; opening rate 1040 ± 10 bp and c/v 8.9; at period 60 the rate is lower and the mass higher; α = 0 leaves total advance fixed; plus the Review Focus cases for this task.
- [ ] Implement in the order of the spec's "One period"; make `Run` hold an `economy`.
- [ ] Run the package tests; expect PASS. Commit.

### Task 3: The Vol. II and III readings

**Files:** Modify `derivations.go`, `derivations_test.go`, `run.go`.

**Interfaces — consumes:** `assessment`. **Produces:** `DeriveCirculation(a assessment, alphaBP int64) CirculationSnapshot`; `DeriveDistribution(history []DistSeriesPoint, a assessment) DistributionSnapshot`; `DeriveRent(rentPence int64, r simulation.AbodeReadout, generalRateBP, interestBP int64) RentSnapshot`.

- [ ] Write failing tests: departments sum exactly to C + V + S; the two sides of the exchange differ by ≤ 3 pence at α = 0, 5000 and 10000, and at α = 0 equal I(v + s) and II(c); wages + profit + rent = v + s exactly; rent is 15% of s within 20 pence; the waterline contract of `RentTerrain.tsx` is kept; the last series point equals the general rate; no point is marked a crisis.
- [ ] Implement. Rent scales the capital per soil so that the terrain totals 15% of s. Interest and fictitious capital keep their formulas.
- [ ] Run; expect PASS. Commit.

### Task 4: The wire and the display

**Files:** Modify `internal/transport/httpapi/observatory_handler.go` and its test, `web/src/types.ts`, `web/src/atlas/{Circulation,Totality,TRPFChart,surface}`, `docs/architecture.md`.

- [ ] Write failing handler tests: each capital carries `constant_pence`, `variable_pence`, `surplus_rate_bp`, `profit_pence`; aggregate, general rate and last series point agree.
- [ ] Map the fields; mirror them in TypeScript.
- [ ] Copy: departments "the proportion reproduction requires"; the falling-rate gloss states rising composition outrunning the rising rate of exploitation, without crises; the general-rate tile reads "Σs ÷ total capital advanced"; the rent note says 15% is an assumption. The hover card gains the capital's own s′.
- [ ] Run `make vet test build`, `npm run lint`, `npm run build`, and a Playwright check that the rail, the centre and Vol. III show one rate. Commit.
- [ ] One fresh reviewer reads the whole branch.
