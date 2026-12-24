-- +goose Up
-- Vol. III Ch. 7, the rising-variable case: £100 (v 20, p 20) doubled to £200
-- with v at 60 and s' unchanged, so p = 60 and the rate goes from 20% to 30%.
-- Illustrative figures: Marx states the law and gives none. Row 0705, the
-- falling case, is illustrative too.
INSERT INTO magnitude_changes
    (id, kind, original_capital, original_profit, factor, old_rate_bp, new_rate_bp, rate_unchanged, created_at, original_variable, new_variable)
VALUES
    ('5eed000000000000000707', 'organic_change', 100, 20, 200, 2000, 3000, 0, '2026-05-01 00:00:00.000000', 20, 60);

-- +goose Down
DELETE FROM magnitude_changes WHERE id = '5eed000000000000000707';
