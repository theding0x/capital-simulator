-- +goose Up

-- A dairy capital whose milk (2-day window, seed 5eed000000000000000510) sat
-- unsold for three days. The perishability limit forces the outcome to
-- "spoiled" and the whole £20 of commodity-capital is recorded as lost (#524).
-- §: "The limit of the circulation time of a commodity-capital imposed by the
-- spoiling of the body of the commodity is the absolute limit of this part of
-- the time of circulation."
INSERT INTO turnover_times
    (id, industrial_capital_id, labour_time_nanos, labour_interruption_nanos, latent_nanos,
     natural_process_nanos, selling_time_nanos, buying_time_nanos, circulation_open, created_at, updated_at)
VALUES
    ('5eed000000000000000520',
     '5eed000000000000000521',
     86400000000000, 0, 0, 0,
     259200000000000, 0,
     0,
     '1871-01-01 00:00:00.000000', '1871-01-04 00:00:00.000000');

INSERT INTO selling_phases
    (id, turnover_time_id, industrial_capital_id, commodity_circuit_id,
     commodity_id, commodity_value_pence, opened_at, closed_at, outcome)
VALUES
    ('5eed000000000000000522',
     '5eed000000000000000520',
     '5eed000000000000000521',
     '',
     '5eed000000000000000510', 4800,
     '1871-01-01 00:00:00.000000', '1871-01-04 00:00:00.000000', 'spoiled');

INSERT INTO value_losses
    (id, selling_phase_id, turnover_time_id, industrial_capital_id, commodity_id,
     value_lost_pence, surplus_realised_pence, elapsed_nanos, window_nanos, forced, recorded_at)
VALUES
    ('5eed000000000000000523',
     '5eed000000000000000522',
     '5eed000000000000000520',
     '5eed000000000000000521',
     '5eed000000000000000510',
     4800, 0, 259200000000000, 172800000000000, 1,
     '1871-01-04 00:00:00.000000');

-- +goose Down

DELETE FROM value_losses WHERE id IN ('5eed000000000000000523');
DELETE FROM selling_phases WHERE id IN ('5eed000000000000000522');
DELETE FROM turnover_times WHERE id IN ('5eed000000000000000520');
