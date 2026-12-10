-- +goose Up
-- Vol. II Ch. 3 — L-CM1: a circuit of commodity-capital closes only once its
-- C′ has been wholly realised, Σ partial-sale value == W(C′) (issue #556).
--
-- The 00030 seed closed SpinningMill1871Extended (5eed…030b) on C″ = £578
-- without recording a single sale of its opening C′ = £500, so the seeded
-- circuit could not have closed under the rule the store now enforces. The
-- same 10,000 lbs are sold here, at value, in Marx's three tranches, with the
-- cumulative c/v/s allocation of ComputeDecomposition (see 00081):
--   Sale 1: 7,440 lbs at £372 — c=27676, v=3720, s=5804
--   Sale 2: 1,000 lbs at £50  — c=3720,  v=500,  s=780
--   Sale 3: 1,560 lbs at £78  — c=5804,  v=780,  s=1216
-- Σ = c 37200, v 5000, s 7800 = 50000p = W(C′); realised money = 50000p.
-- The tranches fall between the circuit's opening (1871-01-08) and its close
-- (1871-01-14). The insert is skipped when the circuit already carries sales
-- (recorded before #556 enforced the bound), so it can never oversell C′.
INSERT INTO successive_partial_sales
    (commodity_circuit_id, quantity, realised_pence, constant_share, variable_share, surplus_share, sold_at)
SELECT t.commodity_circuit_id, t.quantity, t.realised_pence, t.constant_share, t.variable_share, t.surplus_share, t.sold_at
FROM (
    SELECT '5eed000000000000030b' AS commodity_circuit_id, 7440 AS quantity, 37200 AS realised_pence,
           27676 AS constant_share, 3720 AS variable_share, 5804 AS surplus_share,
           '1871-01-09 00:00:00.000000' AS sold_at
    UNION ALL SELECT '5eed000000000000030b', 1000, 5000, 3720, 500, 780, '1871-01-10 00:00:00.000000'
    UNION ALL SELECT '5eed000000000000030b', 1560, 7800, 5804, 780, 1216, '1871-01-11 00:00:00.000000'
) AS t
WHERE EXISTS (SELECT 1 FROM commodity_circuits WHERE id = '5eed000000000000030b')
  AND NOT EXISTS (SELECT 1 FROM successive_partial_sales WHERE commodity_circuit_id = '5eed000000000000030b');

-- +goose Down
-- Only the three seeded tranches, matched by (quantity, sold_at).
DELETE FROM successive_partial_sales
 WHERE commodity_circuit_id = '5eed000000000000030b'
   AND (quantity, sold_at) IN (
       (7440, '1871-01-09 00:00:00.000000'),
       (1000, '1871-01-10 00:00:00.000000'),
       (1560, '1871-01-11 00:00:00.000000'));
