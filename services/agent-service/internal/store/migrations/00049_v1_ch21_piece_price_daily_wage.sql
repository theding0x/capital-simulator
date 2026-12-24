-- +goose Up
-- #597 (R-e98b6d): a piece-price point records the day-wage the repricing
-- holds constant, so that its price is the exact fraction day-wage / output.
ALTER TABLE piece_price_points ADD COLUMN daily_wage_farthings BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE piece_price_points DROP COLUMN daily_wage_farthings;
