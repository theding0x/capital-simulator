-- +goose Up
-- #559 (R-2b7110, R-e4aacb). Vol. III Ch. 10.
--
-- market_values: market-value is "the average value of commodities produced in
-- a single sphere", determined "by adding up the values of the commodities
-- produced under different conditions" — so each lot now carries its mass, and
-- the row stores the mass's total value and which of Marx's three cases it
-- falls under ('average' | 'worse' | 'better'). Existing rows become a single
-- bulk lot of one unit, which reproduces their stored value = bulk value.
--
-- equalisations: the record now holds the sphere the simulated capital flow
-- runs on (capital, unit cost-price, share of the gap moved per round). The
-- path is rebuilt from these inputs on read. Existing rows get the cotton
-- defaults 100000 / 100 / 5000.
ALTER TABLE market_values
    ADD COLUMN bulk_qty    BIGINT      NOT NULL DEFAULT 1 AFTER bulk_condition_value,
    ADD COLUMN best_qty    BIGINT      NOT NULL DEFAULT 0 AFTER best_condition_value,
    ADD COLUMN worst_qty   BIGINT      NOT NULL DEFAULT 0 AFTER worst_condition_value,
    ADD COLUMN total_qty   BIGINT      NOT NULL DEFAULT 1 AFTER worst_qty,
    ADD COLUMN total_value BIGINT      NOT NULL DEFAULT 0 AFTER total_qty,
    ADD COLUMN market_case VARCHAR(16) NOT NULL DEFAULT 'average' AFTER value;

UPDATE market_values SET total_value = bulk_condition_value, value = bulk_condition_value;

ALTER TABLE equalisations
    ADD COLUMN sphere_capital  BIGINT NOT NULL DEFAULT 100000 AFTER target_rate,
    ADD COLUMN unit_cost_price BIGINT NOT NULL DEFAULT 100 AFTER sphere_capital,
    ADD COLUMN flow_share_bp   BIGINT NOT NULL DEFAULT 5000 AFTER unit_cost_price;

-- +goose Down
ALTER TABLE equalisations
    DROP COLUMN flow_share_bp,
    DROP COLUMN unit_cost_price,
    DROP COLUMN sphere_capital;

ALTER TABLE market_values
    DROP COLUMN market_case,
    DROP COLUMN total_value,
    DROP COLUMN total_qty,
    DROP COLUMN worst_qty,
    DROP COLUMN best_qty,
    DROP COLUMN bulk_qty;
