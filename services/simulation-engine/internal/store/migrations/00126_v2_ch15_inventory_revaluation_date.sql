-- Vol. II Ch. 15: date inventory revaluations so that a compound adjustment can
-- be limited to a period. Rows written before this stay NULL (undated) and
-- fall in no period; the seed row takes the date of its 1871 fixture.

-- +goose Up
ALTER TABLE inventory_revaluations ADD COLUMN occurred_at DATETIME(6) NULL;
UPDATE inventory_revaluations
SET occurred_at = '1871-04-01 00:00:00.000000'
WHERE id = '5eed0000000000001507' AND occurred_at IS NULL;

-- +goose Down
ALTER TABLE inventory_revaluations DROP COLUMN occurred_at;
