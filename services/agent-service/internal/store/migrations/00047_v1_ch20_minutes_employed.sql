-- +goose Up
-- Issue #594: the normal day fixes the price of the working hour; the wage
-- follows the time actually employed. NULL means the whole normal day, which is
-- what every session recorded before this column was paid for. A single
-- nullable column needs no backfill, so the step cannot be left half-applied,
-- and rows written by an older replica during a rollout read correctly.
ALTER TABLE time_wage_sessions
    ADD COLUMN minutes_employed BIGINT NULL;

-- +goose Down
ALTER TABLE time_wage_sessions DROP COLUMN minutes_employed;
