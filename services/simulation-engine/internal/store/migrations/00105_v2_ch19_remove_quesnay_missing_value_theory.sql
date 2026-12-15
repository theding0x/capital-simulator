-- Vol. II Ch. 19: Marx credits Quesnay with grasping the re-appearance of the
-- value of constant capital in renewed form (text l.52-54, l.124-127), so the
-- invented "missing value theory" error is withdrawn and the Tableau row now
-- anticipates constant_capital_reappearance.

-- +goose Up
DELETE FROM economist_attribution_errors
WHERE attribution_id = '5eed000000000000001901'
  AND error_code = 'error_quesnay_missing_value_theory';
UPDATE economist_attributions
SET anticipates = 'constant_capital_reappearance'
WHERE id = '5eed000000000000001901';

-- +goose Down
UPDATE economist_attributions
SET anticipates = 'reproduction_as_social'
WHERE id = '5eed000000000000001901';
INSERT INTO economist_attribution_errors (attribution_id, error_code)
VALUES ('5eed000000000000001901', 'error_quesnay_missing_value_theory');
