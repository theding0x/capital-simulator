-- +goose Up
-- Ch. 31 (#582, R-e5dfbf): CapitalOrigin.Source no longer accepts
-- 'colonial-plunder' or 'national-debt'. Colonial plunder is a
-- ColonialTransfer (5eed...3111) and the national debt is a NationalDebt
-- (5eed...3121); keeping them as origins counted the same capital twice.
-- The two seeded origins are removed (usury 5eed...3103 stays).
DELETE FROM capital_origins WHERE id IN (
    '5eed000000000000003101',
    '5eed000000000000003102'
);

-- +goose Down
INSERT INTO capital_origins (id, historical_stage_id, source, amount_pence, period, created_at)
VALUES
    ('5eed000000000000003101', '5eed000000000000002601', 'colonial-plunder', 200000, '1500-1800',   '1867-01-01 00:00:00.000000'),
    ('5eed000000000000003102', '5eed000000000000002601', 'national-debt',    120000, '1694-1800',   '1867-01-01 00:00:00.000000');
