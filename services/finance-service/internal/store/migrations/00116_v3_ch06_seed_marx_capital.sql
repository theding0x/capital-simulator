-- +goose Up
-- #526 (R-b8d68d). Vol. III Ch. 6 §I is algebraic: "Should the price of raw
-- material fall by an amount = d, then s/C, or s/(c + v) becomes s/(C - d), or
-- s/((c - d) + v)." The 00012 seeds used invented splits of an invented £400
-- capital. The chapter's own figures are §II's: "2,000c + 400v + 600s = 3,000
-- … the rate of profit = 600/2,400 = 25%". The seeds now start from that
-- capital, with an illustrative raw-material share of £800 and d = £400:
--
--   0601 rise: factor 150, c = 2,400, p' = 600/2,800 = 21.43% (2143 bp).
--   0602 fall: factor 50,  c = 1,600, p' = 600/2,000 = 30%    (3000 bp).
--
-- 0603 (£40 + £360 at factor 75) has no counterpart and is removed. Each
-- statement is guarded on the 00012 values, so an edited row is left alone.
UPDATE price_fluctuation_analyses
    SET kind = 'rise', fixed_capital = 1200, original_material_capital = 800, price_factor = 150,
        variable_capital = 400, surplus_value = 600, old_profit_rate_bp = 2500, new_profit_rate_bp = 2143
    WHERE id = '5eed000000000000000601'
      AND fixed_capital = 320 AND original_material_capital = 80 AND price_factor = 200
      AND variable_capital = 100 AND surplus_value = 100;

UPDATE price_fluctuation_analyses
    SET kind = 'fall', fixed_capital = 1200, original_material_capital = 800, price_factor = 50,
        variable_capital = 400, surplus_value = 600, old_profit_rate_bp = 2500, new_profit_rate_bp = 3000
    WHERE id = '5eed000000000000000602'
      AND fixed_capital = 20 AND original_material_capital = 380 AND price_factor = 50
      AND variable_capital = 100 AND surplus_value = 100;

DELETE FROM price_fluctuation_analyses
    WHERE id = '5eed000000000000000603'
      AND fixed_capital = 40 AND original_material_capital = 360 AND price_factor = 75;

-- +goose Down
UPDATE price_fluctuation_analyses
    SET kind = 'rise', fixed_capital = 320, original_material_capital = 80, price_factor = 200,
        variable_capital = 100, surplus_value = 100, old_profit_rate_bp = 2000, new_profit_rate_bp = 1724
    WHERE id = '5eed000000000000000601'
      AND fixed_capital = 1200 AND original_material_capital = 800 AND price_factor = 150;

UPDATE price_fluctuation_analyses
    SET kind = 'fall', fixed_capital = 20, original_material_capital = 380, price_factor = 50,
        variable_capital = 100, surplus_value = 100, old_profit_rate_bp = 2000, new_profit_rate_bp = 3226
    WHERE id = '5eed000000000000000602'
      AND fixed_capital = 1200 AND original_material_capital = 800 AND price_factor = 50;

INSERT IGNORE INTO price_fluctuation_analyses
    (id, kind, fixed_capital, original_material_capital, price_factor, variable_capital, surplus_value,
     old_profit_rate_bp, new_profit_rate_bp, created_at)
VALUES
    ('5eed000000000000000603', 'fall', 40, 360, 75, 100, 100,
     2000, 2439, '2026-05-01 00:00:00.000000');
