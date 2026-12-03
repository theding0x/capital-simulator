-- +goose Up
-- Vol. II Ch. 12 — premature delivery for cash. "The necessity of securing
-- ready money as soon as possible ... solves this problem, e.g., by selling or
-- slaughtering cattle before they have reached the economically normal age, to
-- the great detriment of agriculture." His source: "the calves which used to
-- come south from the dairying counties for rearing, are now largely
-- sacrificed at times at a week and ten days old, in the shambles of
-- Birmingham, Manchester, Liverpool".
-- The calf is a connected cattle period of 10 days, the upper end of "a week
-- and ten days" (D), against the 1095-day cattle floor (5eed000000000000001211,
-- itself illustrative). As in Ch. 12, working_day_count here is the span the
-- floor applies to; the Ch. 13 rows of 00071 (corn, cattle, timber) hold
-- labour-days instead, and the floor was never applied to them. The 600-minute
-- day follows the Ch. 12 seeds (M); the ids and dates are illustrative (I). Its discount is the
-- illustrative proportional default, (1095 - 10) / 1095 = 9909 bp: Marx gives
-- no price for a slaughtered calf. The interruption never resumes; its
-- deterioration (240 pence, £1) is illustrative, the capital sacrificed for the
-- cash-flow exit.
INSERT INTO working_periods (id, industrial_capital_id, commodity_id, working_day_count, mode, working_day_length_minutes, created_at, premature_delivery_discount_basis_points)
VALUES
  ('5eed000000000000001250', 'dairying-county-breeder-ic', 'cattle', 10, 'connected', 600, '1871-03-01 00:00:00.000000', 9909);

INSERT INTO working_period_interruptions (id, working_period_id, interrupted_at, resumed_at, deterioration_pence, waste_of_means_of_production_pence)
VALUES
  ('5eed000000000000001251', '5eed000000000000001250', '1871-03-11 00:00:00.000000', NULL, 240, 0);

-- +goose Down
DELETE FROM working_period_interruptions WHERE id = '5eed000000000000001251';
DELETE FROM working_periods WHERE id = '5eed000000000000001250';
