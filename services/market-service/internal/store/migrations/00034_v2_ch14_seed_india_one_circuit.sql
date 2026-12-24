-- +goose Up
-- #597 (R-b8d210): the seeded England-India turnover summed two circuits, the
-- 1850 voyage and the illustrative 1870 telegraph phase, giving 270 days of
-- circulation where Marx has eight months, and it recorded no production at
-- all. The 1870 phase moves to a turnover of its own. Marx states no period of
-- production; 240 days, equal to the eight months of circulation, is
-- illustrative.
INSERT INTO turnover_times
    (id, industrial_capital_id, labour_time_nanos, labour_interruption_nanos, latent_nanos,
     natural_process_nanos, selling_time_nanos, buying_time_nanos, circulation_open, created_at, updated_at)
VALUES
    ('5eed000000000000001420', '5eed000000000000001421', 0, 0, 0, 0, 2592000000000000, 0, 0,
     '1870-06-01 00:00:00.000000', '1870-07-01 00:00:00.000000');

UPDATE selling_phases
    SET turnover_time_id = '5eed000000000000001420', industrial_capital_id = '5eed000000000000001421'
    WHERE id = '5eed000000000000001412' AND turnover_time_id = '5eed000000000000001401';
UPDATE selling_phase_details
    SET turnover_time_id = '5eed000000000000001420', industrial_capital_id = '5eed000000000000001421'
    WHERE id = '5eed000000000000001415' AND turnover_time_id = '5eed000000000000001401';

UPDATE turnover_times
    SET labour_time_nanos = 20736000000000000, selling_time_nanos = 10368000000000000
    WHERE id = '5eed000000000000001401' AND labour_time_nanos = 0
      AND selling_time_nanos = 12960000000000000;

-- +goose Down
UPDATE turnover_times
    SET labour_time_nanos = 0, selling_time_nanos = 12960000000000000
    WHERE id = '5eed000000000000001401' AND labour_time_nanos = 20736000000000000;
UPDATE selling_phase_details
    SET turnover_time_id = '5eed000000000000001401', industrial_capital_id = '5eed000000000000001414'
    WHERE id = '5eed000000000000001415';
UPDATE selling_phases
    SET turnover_time_id = '5eed000000000000001401', industrial_capital_id = '5eed000000000000001414'
    WHERE id = '5eed000000000000001412';
DELETE FROM turnover_times WHERE id IN ('5eed000000000000001420');
