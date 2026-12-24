-- +goose Up
-- Atlas Observatory: farming, the fourteenth capital of the field (Vol. III Ch. 37-46).
-- It is the only one that pays ground-rent. A year's cost of 2,400 + 800 pounds has the
-- composition 75c + 25v of Marx's agricultural capital in Ch. 45, below the average of
-- the town. It turns over once a year, since "the land bears grain once a year" (Vol. II
-- Ch. 13). The capital of 4,000 pounds is an assumption. Pence are pounds x 100.

INSERT INTO industrial_capitals
    (id, total_pence, economy_mode, stagnation_tolerance_ticks, status, turnover_number, created_at, updated_at)
VALUES
    ('5eed000000000000009191', 400000, 'money', 3, 'active', 1,
     '1865-01-07 08:00:00.000000', '1865-01-07 08:00:00.000000');
INSERT INTO stage_distributions
    (id, industrial_capital_id, at_time, money_pence, production_pence, commodity_pence)
VALUES
    ('5eed000000000000009192', '5eed000000000000009191',
     '1865-01-21 08:00:00.000000', 80000, 240000, 80000);
INSERT INTO supply_demand_imbalances
    (id, industrial_capital_id, period, demand_pence, supply_pence, excess_pence)
VALUES
    ('5eed000000000000009193', '5eed000000000000009191', '1865', 320000, 400000, 80000);

-- +goose Down
DELETE FROM supply_demand_imbalances WHERE id = '5eed000000000000009193';
DELETE FROM stage_distributions WHERE id = '5eed000000000000009192';
DELETE FROM industrial_capitals WHERE id = '5eed000000000000009191';
