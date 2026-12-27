-- +goose Up
-- #630 (R-9c22ba). Vol. III Ch. 27: a stock company's total profit "is
-- henceforth received only in the form of interest". annual_dividend is decimal
-- pence; 0 = unstated.
ALTER TABLE `stock_companies`
    ADD COLUMN `annual_dividend` BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE `stock_companies`
    DROP COLUMN `annual_dividend`;
