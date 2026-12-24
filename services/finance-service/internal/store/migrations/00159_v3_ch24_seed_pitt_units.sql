-- +goose Up
-- #596 (R-60b19f). Vol. III Ch. 24. The column is in decimal pence (100 to the
-- pound), so Pitt's £250,000 is 25000000; 00048 stored 250000, which is £2,500.
-- The 5% rate and ten-year term stay illustrative (00129). final_value is the
-- integer iteration of the corrected principal.
--
-- Guarded on the 00048 values, so an edited row is left alone.
UPDATE compound_interest_schedules SET principal = 25000000, final_value = 40722366
    WHERE id = '5eed000000000000002401' AND principal = 250000 AND final_value = 407224;

-- +goose Down
UPDATE compound_interest_schedules SET principal = 250000, final_value = 407224
    WHERE id = '5eed000000000000002401' AND principal = 25000000 AND final_value = 40722366;
