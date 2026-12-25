-- +goose Up
-- #601 (R-d1b45e). A rate of interest or a profit division may take its
-- average rate from a stored general rate of profit; keep which one.
ALTER TABLE rate_of_interests ADD COLUMN general_rate_id VARCHAR(24) NOT NULL DEFAULT '';
ALTER TABLE profit_divisions ADD COLUMN general_rate_id VARCHAR(24) NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE profit_divisions DROP COLUMN general_rate_id;
ALTER TABLE rate_of_interests DROP COLUMN general_rate_id;
