-- +goose Up
-- Vol. II Ch. 3 — the aliquot decomposition of C′ is a decomposition of value,
-- fixed in P, not of the price a sale fetches (issue #557, law L-CM2).
--
-- The 00030 seed decomposed each tranche independently, truncating c and v
-- and letting s absorb the remainder. Across Marx's three tranches of the
-- Spinning Mill 1871 that leaked a penny from c into s: Σ c = 37199 and
-- Σ s = 7801 against the opening c = 37200 and s = 7800. Shares are now
-- allocated cumulatively, so the tranches sum exactly to the opening C′:
--   Sale 1: 7,440 lbs — c=27676, v=3720, s=5804 (unchanged)
--   Sale 2: 1,000 lbs — c=3720,  v=500,  s=780  (unchanged)
--   Sale 3: 1,560 lbs — c=5804,  v=780,  s=1216 (was c=5803, s=1217)
-- Every row still sums to its realised_pence: all three sales are at value.
UPDATE successive_partial_sales
   SET constant_share = 5804, surplus_share = 1216
 WHERE commodity_circuit_id = '5eed000000000000030a'
   AND quantity = 1560
   AND sold_at = '1871-01-04 00:00:00.000000';

-- +goose Down
UPDATE successive_partial_sales
   SET constant_share = 5803, surplus_share = 1217
 WHERE commodity_circuit_id = '5eed000000000000030a'
   AND quantity = 1560
   AND sold_at = '1871-01-04 00:00:00.000000';
