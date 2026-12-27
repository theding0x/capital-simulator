-- +goose Up
-- #630 (R-4260a6). Basis points round half up: 20/120 = 16.67% is 1667, not
-- 1666, for both p' and v/C on row 0301.
UPDATE variation_analyses
    SET new_profit_rate_bp = 1667, new_composition_bp = 1667
    WHERE id = '5eed000000000000000301';

-- +goose Down
UPDATE variation_analyses
    SET new_profit_rate_bp = 1666, new_composition_bp = 1666
    WHERE id = '5eed000000000000000301';
