-- Vol. II Ch. 19 §II (text l.762-776): Smith equates the value of the annual
-- product with the newly produced annual value. New error code on the Smith
-- row 5eed000000000000001003 (seeded in 00042).

-- +goose Up
INSERT INTO economist_attribution_errors (attribution_id, error_code)
VALUES ('5eed000000000000001003', 'error_smith_value_product_confusion');

-- +goose Down
DELETE FROM economist_attribution_errors
WHERE attribution_id = '5eed000000000000001003'
  AND error_code = 'error_smith_value_product_confusion';
