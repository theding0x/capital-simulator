-- +goose Up
-- Merchant's capital shares in the general rate without producing
-- surplus-value: p̄′ = ΣS / (ΣC + B) (Vol. III Ch. 17; #600).
ALTER TABLE general_profit_rates
    ADD COLUMN commercial_capital BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE general_profit_rates
    DROP COLUMN commercial_capital;
