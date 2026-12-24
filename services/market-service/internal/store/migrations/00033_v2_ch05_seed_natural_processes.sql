-- +goose Up
-- #597 (R-addbc2): Ch. 5 names three different branches, "the grain, after it
-- has been sown, the wine fermenting in the cellar, the labour-material of
-- many factories, such as tanneries". 00004 attached all three to the spinning
-- mill, which does none of them. Each now has its own turnover, and its span
-- counts in that turnover's time of production. Marx gives no durations; the
-- 90, 14 and 30 days stay illustrative.
INSERT INTO turnover_times
    (id, industrial_capital_id, labour_time_nanos, labour_interruption_nanos, latent_nanos,
     natural_process_nanos, selling_time_nanos, buying_time_nanos, circulation_open, created_at, updated_at)
VALUES
    ('5eed0000000000000005a1', '5eed0000000000000005b1', 0, 0, 0, 7776000000000000, 0, 0, 0,
     '1871-03-01 00:00:00.000000', '1871-03-01 00:00:00.000000'),
    ('5eed0000000000000005a2', '5eed0000000000000005b2', 0, 0, 0, 1209600000000000, 0, 0, 0,
     '1871-03-01 00:00:00.000000', '1871-03-01 00:00:00.000000'),
    ('5eed0000000000000005a3', '5eed0000000000000005b3', 0, 0, 0, 2592000000000000, 0, 0, 0,
     '1871-03-01 00:00:00.000000', '1871-03-01 00:00:00.000000');

UPDATE natural_process_spans
    SET turnover_time_id = '5eed0000000000000005a1', industrial_capital_id = '5eed0000000000000005b1'
    WHERE id = '5eed000000000000000503' AND turnover_time_id = '5eed000000000000000501';
UPDATE natural_process_spans
    SET turnover_time_id = '5eed0000000000000005a2', industrial_capital_id = '5eed0000000000000005b2'
    WHERE id = '5eed000000000000000504' AND turnover_time_id = '5eed000000000000000501';
UPDATE natural_process_spans
    SET turnover_time_id = '5eed0000000000000005a3', industrial_capital_id = '5eed0000000000000005b3'
    WHERE id = '5eed000000000000000505' AND turnover_time_id = '5eed000000000000000501';

-- +goose Down
UPDATE natural_process_spans
    SET turnover_time_id = '5eed000000000000000501', industrial_capital_id = '5eed000000000000000502'
    WHERE id IN ('5eed000000000000000503', '5eed000000000000000504', '5eed000000000000000505');
DELETE FROM turnover_times WHERE id IN
    ('5eed0000000000000005a1', '5eed0000000000000005a2', '5eed0000000000000005a3');
