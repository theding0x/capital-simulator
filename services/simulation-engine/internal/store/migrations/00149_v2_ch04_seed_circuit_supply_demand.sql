-- +goose Up
-- Vol. II Ch. 4 seed: one turnover of the Spinning Mill's own productive
-- circuit (372c + 50v + 78s pounds), so demand is 422 pounds against a supply of
-- 500 pounds. The period label sorts below '1871-atlas', the row the Atlas reads.
INSERT INTO supply_demand_imbalances
    (id, industrial_capital_id, period, demand_pence, supply_pence, excess_pence,
     productive_circuit_id, turnovers)
VALUES
    ('5eed000000000000000411', '5eed000000000000000401', '1871-01-07',
     42200, 50000, 7800, '5eed000000000000020a', 1);

-- +goose Down
DELETE FROM supply_demand_imbalances WHERE id = '5eed000000000000000411';
