-- Vol. II Ch. 11: the text makes neither the "no aggregate turnover" nor the
-- "no value revolution" charge against Ricardo, so both are withdrawn. It does
-- say that capital in raw and auxiliary materials "does not appear on either
-- side in Ricardo. It disappears entirely", which gets its own code.

-- +goose Up
DELETE FROM economist_attribution_errors
WHERE attribution_id = '5eed000000000000001101'
  AND error_code IN ('error_ricardo_no_aggregate_turnover', 'error_ricardo_no_value_revolution');

INSERT INTO economist_attribution_errors (attribution_id, error_code)
VALUES ('5eed000000000000001101', 'error_ricardo_material_capital_omitted');

-- +goose Down
DELETE FROM economist_attribution_errors
WHERE attribution_id = '5eed000000000000001101'
  AND error_code = 'error_ricardo_material_capital_omitted';
INSERT INTO economist_attribution_errors (attribution_id, error_code)
VALUES ('5eed000000000000001101', 'error_ricardo_no_aggregate_turnover'),
       ('5eed000000000000001101', 'error_ricardo_no_value_revolution');
