-- +goose Up
-- #596 (R-2c527e). Vol. III Ch. 23: the rate that divides profit may be read
-- from a stored rate_of_interest record; keep which one.
ALTER TABLE profit_divisions ADD COLUMN rate_of_interest_id VARCHAR(24) NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE profit_divisions DROP COLUMN rate_of_interest_id;
