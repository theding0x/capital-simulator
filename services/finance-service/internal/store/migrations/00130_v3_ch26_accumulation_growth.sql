-- +goose Up
-- Vol. III Ch. 26 -- the accumulation gap becomes a derived quantity (R-c17046).
-- Marx's thesis in this chapter is that the accumulation of loanable
-- money-capital is not the accumulation of real capital: "if no real
-- accumulation, i.e., expansion of production and augmentation of the means of
-- production, had taken place, what good would there be from the accumulation
-- of debtor's money claims on this production?" The model therefore stores
-- the two growth rates and derives gap_bp = money_growth_bp - real_growth_bp
-- (the constructor ignores a caller-supplied gap_bp). Existing rows default to
-- 0/0 until 00131 backfills the seeds; gap_bp itself is left as written.
ALTER TABLE `money_capital_accumulations`
    ADD COLUMN `money_growth_bp` BIGINT NOT NULL DEFAULT 0 AFTER `gap_bp`,
    ADD COLUMN `real_growth_bp`  BIGINT NOT NULL DEFAULT 0 AFTER `money_growth_bp`;

-- +goose Down
ALTER TABLE `money_capital_accumulations`
    DROP COLUMN `real_growth_bp`,
    DROP COLUMN `money_growth_bp`;
