-- +goose Up
-- #630 (R-a6b0c3). Ch. 2 measures surplus-value "by the value of the total
-- capital advanced for its production, of which a part was totally consumed in
-- this production and a part was merely employed in it". Row 0201 (400c + 100v)
-- is that rate only for a capital wholly consumed. Row 0203 sets Ch. 1's
-- advanced capital beside it: £1,200 fixed + £380 materials = 1580c, 100v,
-- 100s, so C = 1,680 and p' = 100/1680 = 595 bp; s' = 10000 bp;
-- mystification (10000 - 595) = 9405 bp.
INSERT INTO profit_rates
    (id, constant, variable, surplus_value, total_capital, profit_rate_bp, surplus_value_rate_bp, mystification_bp, created_at)
VALUES
    ('5eed000000000000000203', 1580, 100, 100, 1680, 595, 10000, 9405,
     '2026-05-01 00:00:00.000000');

-- +goose Down
DELETE FROM profit_rates WHERE id IN (
    '5eed000000000000000203'
);
