-- +goose Up
-- Vol. III Ch. 50 (#611): sums of money (70c, 30v, profit 20), not rates in
-- basis points. NOT safe for an older revision still serving: it names the old
-- columns and will fail on this table until traffic has moved.
ALTER TABLE cost_price_fetishes
    RENAME COLUMN constant_capital_bp TO constant_capital,
    RENAME COLUMN variable_capital_bp TO variable_capital,
    RENAME COLUMN cost_price_bp TO cost_price,
    RENAME COLUMN profit_bp TO profit,
    RENAME COLUMN actual_value_bp TO actual_value;

-- +goose Down
ALTER TABLE cost_price_fetishes
    RENAME COLUMN constant_capital TO constant_capital_bp,
    RENAME COLUMN variable_capital TO variable_capital_bp,
    RENAME COLUMN cost_price TO cost_price_bp,
    RENAME COLUMN profit TO profit_bp,
    RENAME COLUMN actual_value TO actual_value_bp;
