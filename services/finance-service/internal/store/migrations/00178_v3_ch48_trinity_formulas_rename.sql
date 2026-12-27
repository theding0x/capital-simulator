-- +goose Up
-- Vol. III Ch. 48 (#611): as 00177, for the formula's totals.
ALTER TABLE trinity_formulas
    RENAME COLUMN total_surplus_value_bp TO total_surplus_value,
    RENAME COLUMN total_apparent_revenue_bp TO total_apparent_revenue;

-- +goose Down
ALTER TABLE trinity_formulas
    RENAME COLUMN total_surplus_value TO total_surplus_value_bp,
    RENAME COLUMN total_apparent_revenue TO total_apparent_revenue_bp;
