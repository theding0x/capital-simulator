-- +goose Up
-- Vol. II Ch. 4 — the seeded supply and demand are Marx's own magnitudes: a
-- capital of £5,000 whose £1,000 circulating part turns over five times a year
-- supplies £6,000 while "his annual demand still remains £5,000". The 00034 row
-- kept the 5:6 ratio at £4,000 / £4,800.
UPDATE supply_demand_imbalances
   SET demand_pence = 500000, supply_pence = 600000, excess_pence = 100000
 WHERE id = '5eed000000000000000408'
   AND demand_pence = 400000 AND supply_pence = 480000 AND excess_pence = 80000;

-- The Atlas reads each capital's cost-price and surplus from its row of the
-- greatest period, and its run is calibrated on £4,000 and £800 for this mill.
-- That reading is kept under its own period label, apart from Marx's year.
INSERT INTO supply_demand_imbalances
    (id, industrial_capital_id, period, demand_pence, supply_pence, excess_pence)
VALUES
    ('5eed000000000000000410', '5eed000000000000000401', '1871-atlas', 400000, 480000, 80000);

-- +goose Down
DELETE FROM supply_demand_imbalances WHERE id = '5eed000000000000000410';
UPDATE supply_demand_imbalances
   SET demand_pence = 400000, supply_pence = 480000, excess_pence = 80000
 WHERE id = '5eed000000000000000408'
   AND demand_pence = 500000 AND supply_pence = 600000 AND excess_pence = 100000;
