-- +goose Up
-- Seed fidelity for #581 (R-6d54cd): the Spinning Mill 1871 surplus-value is
-- the value living labour adds in P less v. At the MELT (£1 = 2,400
-- labour-minutes) the £128 of new value in 10,000 lbs of yarn (£500 less the
-- £372 of cotton and spindles carried over) is 307,200 minutes, 5,120 hours.
--   010a: v £50, s £78  -> £128 new value -> 5,120 hours.
--   010b: v £64, s £64  -> £128 new value -> 5,120 hours (same labour, higher wage).
--   020a / 020b (Ch. 2 C'): v £50, s £78 -> 307,200 minutes.
-- The 3,000 hours seeded earlier did not trace to the text and would yield
-- only £75 of new value.
UPDATE money_circuits
   SET labour_power_hours = 5120, means_capacity_hours = 5120
 WHERE id IN ('5eed000000000000010a', '5eed000000000000010b');

UPDATE productive_circuit_commodities
   SET living_labour_minutes = 307200
 WHERE productive_circuit_id IN ('5eed000000000000020a', '5eed000000000000020b');

-- +goose Down
UPDATE productive_circuit_commodities
   SET living_labour_minutes = 0
 WHERE productive_circuit_id IN ('5eed000000000000020a', '5eed000000000000020b');

UPDATE money_circuits
   SET labour_power_hours = 3000, means_capacity_hours = 3000
 WHERE id IN ('5eed000000000000010a', '5eed000000000000010b');
