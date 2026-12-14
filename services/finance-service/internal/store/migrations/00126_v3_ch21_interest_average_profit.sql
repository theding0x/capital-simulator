-- +goose Up
-- #579 (R-4d5520). Interest is "a part of profit" (Vol. III Ch. 21), so the
-- average rate of profit that bounds it is now an input of the entity and is
-- stored with it. Rows written before this column existed carry 0, meaning
-- "unrecorded"; the seed migration 00127 backfills the seeded rows.
ALTER TABLE `interest_bearing_capitals`
    ADD COLUMN `average_profit_rate_bp` BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE `interest_bearing_capitals` DROP COLUMN `average_profit_rate_bp`;
