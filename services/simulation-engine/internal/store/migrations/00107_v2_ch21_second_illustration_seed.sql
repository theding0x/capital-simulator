-- +goose Up
-- Vol. II Ch. 21 — Marx's second illustration of accumulation.
--
--   Dept I:  5000c + 1000v + 1000s = 7000   accumulates one half (5000 bps)
--   Dept II: 1430c +  285v +  285s = 2000   accumulates 184 of 285, derived from
--                                           what Dept I needs (6456 bps)
--
-- Year 1:
--   Dept I:  500 reinvested → Δc=417, Δv=83 (rounded half up), consumed=500
--   Dept II: Δc=153 (70 + 83), Δv=31 (14 + 17), consumed=101
-- Balance: I.v(1000) + ΔvI(83) + consumed_I(500) = 1583 = II.c(1430) + ΔcII(153)
--
-- As in 00060, the departments hold the capital before accumulation, tick_count
-- is 0 and is_balanced is the verdict on year 1. Magnitudes are Marx's figures,
-- unscaled. Seed IDs: 5eed000000000000002108 – 5eed00000000000000210c.

INSERT INTO extended_reproduction_schemes
    (id, period, accumulation_rate_i_bps, accumulation_rate_ii_bps, is_balanced, tick_count, created_at)
VALUES
    ('5eed000000000000002108', 'Second illustration', 5000, 6456, 1, 0, CURRENT_TIMESTAMP);

INSERT INTO extended_departmental_capitals
    (id, scheme_id, department, constant_pence, variable_pence, surplus_pence, total_pence, turnover_number_bp, created_at)
VALUES
    ('5eed000000000000002109', '5eed000000000000002108', 'department_i',  5000, 1000, 1000, 7000, 10000, CURRENT_TIMESTAMP),
    ('5eed00000000000000210a', '5eed000000000000002108', 'department_ii', 1430,  285,  285, 2000, 10000, CURRENT_TIMESTAMP);

INSERT INTO reinvestments
    (id, scheme_id, department, delta_constant_pence, delta_variable_pence, consumed_surplus_pence, cycle_number, created_at)
VALUES
    ('5eed00000000000000210b', '5eed000000000000002108', 'department_i',  417, 83, 500, 1, CURRENT_TIMESTAMP),
    ('5eed00000000000000210c', '5eed000000000000002108', 'department_ii', 153, 31, 101, 1, CURRENT_TIMESTAMP);

-- +goose Down
DELETE FROM reinvestments                  WHERE id IN ('5eed00000000000000210b', '5eed00000000000000210c');
DELETE FROM extended_departmental_capitals WHERE id IN ('5eed000000000000002109', '5eed00000000000000210a');
DELETE FROM extended_reproduction_schemes  WHERE id = '5eed000000000000002108';
