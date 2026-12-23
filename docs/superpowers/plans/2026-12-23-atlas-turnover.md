# Atlas turnover, part A: implementation plan

**Goal:** turnover time, plant renewal and crises in the Atlas economy.
**Spec:** `docs/superpowers/specs/2026-12-23-atlas-turnover-design.md` ("One year, in order")
**Constraints:** integer pence and basis points, no floats; `mulDiv` 128-bit; no new migration in
the simulation engine; `t.Parallel()`; the opening figures of step 2 to the penny.

## Files

- `observatory/plant.go` (new): `batch`, `calibration`, the opening plant, `plantPrice`, `isqrt`.
- `observatory/year.go` (new): `renew` and `crisis`, one capital's movement from year to year.
- `observatory/capital.go`: the new parts of `Capital`; the corrected turnover numbers.
- `observatory/economy.go`: the crisis test, ten-year labour supply, `advance` by movement.
- `observatory/run.go`, `derivations.go`: `crisis` in the series becomes real.
- `finance-service/internal/tendency`: #610 and #621.

## Tasks

1. Finance chapters 14 and 15, independently of the rest.
2. The opening: plant + (cc + v) ÷ n = K for every seeded capital, with c, v and s unchanged.
3. One capital's year. Test: advance and hoards grow by accumulation less destruction, exactly.
4. The economy's year, with the crisis test and labour supply.
5. Controls: evenly aged plant, a seven-year life, no accumulation.
6. Step 2's tests, revised only where the design changes the rule.

## Review focus

- A lever moved while paused may cause a crisis at once, and must not break the accounts.
- A long run with extreme levers must not overflow, nor plant or v turn negative.
- Capitals with no plant, no constant capital or no surplus-value.
- No crisis follows directly on another.
- A snapshot never alters the run, although batches are slices.

The snapshot fields and exhibits are part B.
