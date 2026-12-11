-- +goose Up
-- Vol. I Ch. 3 / #559 R-7ef4db — a circuit leg carries its value (labour-
-- minutes, sale_value / purchase_value) and, separately, the price it is
-- realised at (canonical pre-decimal pence, 240 to the £). 0 = unpriced.
-- Value and price were conflated: the seed put £2 = 200 pence in sale_value.
ALTER TABLE circuits
    ADD COLUMN sale_price_pence     BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN purchase_price_pence BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE circuits
    DROP COLUMN sale_price_pence,
    DROP COLUMN purchase_price_pence;
