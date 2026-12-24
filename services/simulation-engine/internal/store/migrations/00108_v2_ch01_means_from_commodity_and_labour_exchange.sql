-- +goose Up
-- #597 (R-0a8cac): a money circuit's means leg may name the commodity and
-- quantity bought, whose value commodity-service gives as c. (R-f0b766): a
-- labour leg sourced from a purchase keeps whether labour-power was bought at,
-- below or above its value.
ALTER TABLE money_circuits
    ADD COLUMN labour_exchange            VARCHAR(16) NOT NULL DEFAULT '',
    ADD COLUMN labour_seller_value_minutes BIGINT     NOT NULL DEFAULT 0,
    ADD COLUMN means_commodity_id         VARCHAR(64) NOT NULL DEFAULT '',
    ADD COLUMN means_quantity             DOUBLE      NOT NULL DEFAULT 0,
    ADD COLUMN means_value_minutes        BIGINT      NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE money_circuits
    DROP COLUMN labour_exchange,
    DROP COLUMN labour_seller_value_minutes,
    DROP COLUMN means_commodity_id,
    DROP COLUMN means_quantity,
    DROP COLUMN means_value_minutes;
