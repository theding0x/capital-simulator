-- +goose Up
-- R-79c281 (#582): Marx's own Ch. 25 §2 case (Vol. I Ch. 25 l.92): a capital of
-- 6,000 pounds divided 50% constant / 50% variable, i.e. c = v = 3,000 pounds =
-- 720000 old pence each (240 pence to the pound, as Ch. 29 uses). Accumulation
-- to 18,000 pounds at 80/20 raises v to 3,600 (864000 pence), and a 20% rise in
-- labour demand then needs a tripling.
-- ILLUSTRATIVE (not Marx's): wage_pence = 3000 and worker_supply = 240
-- (= v / wage); the accumulation/productivity parameters. The earlier 8000/2000
-- fixtures (…2501, …2502) are illustrative, not Marx's numbers.
INSERT INTO general_law_scenarios
    (id, name, constant_capital, variable_capital, surplus_rate,
     accumulation_rate, productivity_growth, wage_pence, worker_supply, periods, created_at)
VALUES
    ('5eed000000000000002503',
     '§2 Marx''s case — 6,000 pounds at 50/50 (wage and supply illustrative)',
     720000, 720000, 1.0, 1.0, 0.05, 3000, 240, 5, NOW(6));

-- +goose Down
DELETE FROM general_law_scenarios WHERE id = '5eed000000000000002503';
