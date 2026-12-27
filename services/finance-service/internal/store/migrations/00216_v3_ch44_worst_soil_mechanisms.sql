-- +goose Up
-- Vol. III Ch. 44 (#631). Mechanism 2 needs A's whole output and price of
-- production. The mechanism 3 seed now holds Marx's figures: the second quarter
-- costs £3¾, and sold at that soil A yields £¾ (30000 -> 37500, £1 = 10000).
-- The drainage is the spec's £30, not £0.30; Marx gives no drainage figures, so
-- the sum, the gain and the 15 years are illustrative.
ALTER TABLE `rent_on_worst_soils`
    ADD COLUMN `total_output_quarters` BIGINT NOT NULL DEFAULT 0 AFTER `rent_per_acre_bp`,
    ADD COLUMN `total_price_of_production_bp` BIGINT NOT NULL DEFAULT 0 AFTER `total_output_quarters`;
UPDATE `rent_on_worst_soils` SET `new_price_of_production_bp` = 37500, `rent_per_acre_bp` = 7500
    WHERE `id` = '5eed000000000000004401';
UPDATE `soil_improvement_capitals` SET `capital_invested_bp` = 300000
    WHERE `id` = '5eed000000000000004402' AND `capital_invested_bp` = 3000;

-- +goose Down
UPDATE `soil_improvement_capitals` SET `capital_invested_bp` = 3000
    WHERE `id` = '5eed000000000000004402' AND `capital_invested_bp` = 300000;
UPDATE `rent_on_worst_soils` SET `new_price_of_production_bp` = 35000, `rent_per_acre_bp` = 5000
    WHERE `id` = '5eed000000000000004401';
ALTER TABLE `rent_on_worst_soils`
    DROP COLUMN `total_price_of_production_bp`,
    DROP COLUMN `total_output_quarters`;
