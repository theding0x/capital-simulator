-- +goose Up
-- Vol. II Ch. 13: the production span, where natural processes make it longer
-- than the Ch. 12 working-days. 0 means the two coincide.
ALTER TABLE working_periods ADD COLUMN production_days_count BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE working_periods DROP COLUMN production_days_count;
