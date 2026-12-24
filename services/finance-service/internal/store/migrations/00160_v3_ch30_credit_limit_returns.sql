-- +goose Up
-- #596 (R-642772). Vol. III Ch. 30: commercial credit is limited by the
-- drawers' reserve capital and by "these returns themselves".
ALTER TABLE real_capital_accumulations
    ADD COLUMN expected_return_days BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN actual_return_days BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE real_capital_accumulations
    DROP COLUMN expected_return_days,
    DROP COLUMN actual_return_days;
