-- +goose Up
-- #559 (R-2b7110, R-e4aacb). Vol. III Ch. 10 seeds for the three
-- determinations of market-value and for capital flowing both ways.
--
-- Marx gives the three cases without figures. The unit values are the spec's
-- cotton fixture (average 100, best 80, worst 130); the masses are
-- illustrative and chosen so each case shows:
--
--   1001 case I   (average): 1000@100 + 300@80 + 200@130  = 150000 / 1500 = 100
--   1004 case II  (worse):   1000@100 + 100@80 + 600@130  = 186000 / 1700 = 109
--   1005 case III (better):  1000@100 + 1200@80 + 100@130 = 209000 / 2300 = 91
--
-- Equalisations (path rebuilt on read):
--   1003 cotton 30% → 22%: capital 100000 flows in to 106557, price 130 → 122.
--   1006 iron   15% → 22%: capital 100000 flows out to 94262, price 115 → 122.
UPDATE market_values
    SET bulk_qty = 1000, best_qty = 300, worst_qty = 200,
        total_qty = 1500, total_value = 150000, value = 100, market_case = 'average'
    WHERE id = '5eed000000000000001001'
      AND bulk_condition_value = 100 AND best_condition_value = 80 AND worst_condition_value = 130;

INSERT INTO market_values
    (id, sphere_name, bulk_condition_value, bulk_qty, best_condition_value, best_qty,
     worst_condition_value, worst_qty, total_qty, total_value, value, market_case, created_at)
VALUES
    ('5eed000000000000001004', 'cotton (worse lot weighty)', 100, 1000, 80, 100, 130, 600, 1700, 186000, 109, 'worse', '2026-05-01 00:00:00.000000'),
    ('5eed000000000000001005', 'cotton (better lot dominant)', 100, 1000, 80, 1200, 130, 100, 2300, 209000, 91, 'better', '2026-05-01 00:00:00.000000');

UPDATE equalisations
    SET sphere_capital = 100000, unit_cost_price = 100, flow_share_bp = 5000
    WHERE id = '5eed000000000000001003';

INSERT INTO equalisations
    (id, sphere_name, initial_rate, target_rate, sphere_capital, unit_cost_price, flow_share_bp,
     direction, is_converging, market_price, market_value, created_at)
VALUES
    ('5eed000000000000001006', 'iron', 1500, 2200, 100000, 100, 5000, 'outflow', 1, 0, 0, '2026-05-01 00:00:00.000000');

-- +goose Down
DELETE FROM equalisations WHERE id IN (
    '5eed000000000000001006'
);
DELETE FROM market_values WHERE id IN (
    '5eed000000000000001004',
    '5eed000000000000001005'
);
UPDATE market_values
    SET bulk_qty = 1, best_qty = 0, worst_qty = 0, total_qty = 1, total_value = 100, value = 100, market_case = 'average'
    WHERE id = '5eed000000000000001001';
