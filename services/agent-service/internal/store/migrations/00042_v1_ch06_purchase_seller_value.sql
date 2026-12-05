-- +goose Up
-- #526 (R-842658): a purchase records the seller's daily value of labour-power
-- at the moment of sale, so a wage at, below or above value can be told apart.
-- 0 means no value was recorded.
ALTER TABLE labour_power_purchases ADD COLUMN seller_value_minutes BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE labour_power_purchases DROP COLUMN seller_value_minutes;
