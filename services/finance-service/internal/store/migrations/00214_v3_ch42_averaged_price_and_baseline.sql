-- +goose Up
-- Vol. III Ch. 42 (#631). Variant III: soil A may stay in cultivation and
-- regulate at the average price of its whole yield, which is kept as its two
-- terms. An outcome may also record the rent before the fall, to compare with;
-- the seeded outcomes compare with Table I, 6 qrs and £18.
ALTER TABLE `soil_exclusion_events`
    ADD COLUMN `regulator_price_of_production_bp` BIGINT NOT NULL DEFAULT 0 AFTER `new_price_of_production_bp`,
    ADD COLUMN `regulator_output_quarters` BIGINT NOT NULL DEFAULT 0 AFTER `regulator_price_of_production_bp`;
ALTER TABLE `falling_price_dr2_outcomes`
    ADD COLUMN `baseline_grain_rent_qtrs` BIGINT NOT NULL DEFAULT 0 AFTER `total_capital_bp`,
    ADD COLUMN `baseline_money_rental_bp` BIGINT NOT NULL DEFAULT 0 AFTER `baseline_grain_rent_qtrs`;
UPDATE `falling_price_dr2_outcomes` SET `baseline_grain_rent_qtrs` = 600, `baseline_money_rental_bp` = 1800
    WHERE `id` IN ('5eed000000000000004201', '5eed000000000000004202', '5eed000000000000004206');

-- +goose Down
ALTER TABLE `falling_price_dr2_outcomes`
    DROP COLUMN `baseline_money_rental_bp`,
    DROP COLUMN `baseline_grain_rent_qtrs`;
ALTER TABLE `soil_exclusion_events`
    DROP COLUMN `regulator_output_quarters`,
    DROP COLUMN `regulator_price_of_production_bp`;
