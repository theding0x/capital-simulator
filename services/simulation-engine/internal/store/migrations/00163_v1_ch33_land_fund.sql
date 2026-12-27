-- +goose Up
-- Ch. 33 (#614, R-d8c0d8, R-e62c4a): persist the sufficient price in force,
-- the replacement period it is judged against, and the land fund.
ALTER TABLE colonial_labour_markets
    ADD COLUMN price_per_acre_pence BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN desired_acres        BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN replacement_years    BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN land_sales_completed BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN land_fund_pence      BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN imported_labourers   BIGINT NOT NULL DEFAULT 0;

-- Rows regulated before the replacement period was recorded cannot be judged
-- sufficient (R-e62c4a).
UPDATE colonial_labour_markets SET surplus_labour_extractable = 0
 WHERE replacement_years = 0;

-- +goose Down
ALTER TABLE colonial_labour_markets
    DROP COLUMN price_per_acre_pence,
    DROP COLUMN desired_acres,
    DROP COLUMN replacement_years,
    DROP COLUMN land_sales_completed,
    DROP COLUMN land_fund_pence,
    DROP COLUMN imported_labourers;
