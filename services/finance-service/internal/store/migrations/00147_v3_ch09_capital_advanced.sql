-- +goose Up
-- Vol. III Ch. 9: the average profit falls "on the total capital invested (not
-- merely consumed)", so a price of production needs the capital advanced beside
-- the cost-price. Every record so far took its profit on the cost-price, that
-- is, on the assumption that the whole capital was used up; the two are equal
-- there, and no stored price changes.
ALTER TABLE prices_of_production
    ADD COLUMN capital_advanced BIGINT NOT NULL DEFAULT 0 AFTER cost_price;

UPDATE prices_of_production SET capital_advanced = cost_price;

-- +goose Down
ALTER TABLE prices_of_production DROP COLUMN capital_advanced;
