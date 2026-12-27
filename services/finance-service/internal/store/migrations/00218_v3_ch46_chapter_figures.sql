-- +goose Up
-- Vol. III Ch. 46 (#631). The land-price cases record what moves. Capps's site
-- is £300 a year, made to yield £400 (of "£400 or £450"), at £1 = 2,400
-- labour-minutes. The chapter's extraordinary wine names no district and gives
-- no figures, so 200 and 400 are illustrative. The falling-rate case now uses
-- Ch. 37's figures: £200 is £4,000 at 5% and £5,000 at 4% (hundredths of £).
ALTER TABLE `building_site_rents`
    ADD COLUMN `improved_annual_rent_labour_minutes` BIGINT NOT NULL DEFAULT 0 AFTER `lease_term_years`;
ALTER TABLE `land_price_scenarios`
    ADD COLUMN `old_incorporated_interest_bp` BIGINT NOT NULL DEFAULT 0 AFTER `new_land_price_bp`,
    ADD COLUMN `new_incorporated_interest_bp` BIGINT NOT NULL DEFAULT 0 AFTER `old_incorporated_interest_bp`,
    ADD COLUMN `old_product_price_bp` BIGINT NOT NULL DEFAULT 0 AFTER `new_incorporated_interest_bp`,
    ADD COLUMN `new_product_price_bp` BIGINT NOT NULL DEFAULT 0 AFTER `old_product_price_bp`,
    ADD COLUMN `old_capital_bp` BIGINT NOT NULL DEFAULT 0 AFTER `new_product_price_bp`,
    ADD COLUMN `new_capital_bp` BIGINT NOT NULL DEFAULT 0 AFTER `old_capital_bp`;
UPDATE `building_site_rents`
    SET `annual_rent_labour_minutes` = 720000, `improved_annual_rent_labour_minutes` = 960000
    WHERE `id` = '5eed000000000000004600' AND `annual_rent_labour_minutes` = 300;
UPDATE `monopoly_price_rents` SET `product_kind` = 'extraordinary_wine'
    WHERE `id` = '5eed000000000000004602' AND `product_kind` = 'burgundy_grand_cru';
UPDATE `land_price_scenarios`
    SET `old_annual_rent_bp` = 20000, `new_annual_rent_bp` = 20000, `old_interest_rate_bp` = 500,
        `new_interest_rate_bp` = 400, `old_land_price_bp` = 400000, `new_land_price_bp` = 500000
    WHERE `id` = '5eed000000000000004603';

-- +goose Down
UPDATE `land_price_scenarios`
    SET `old_annual_rent_bp` = 10, `new_annual_rent_bp` = 10, `old_interest_rate_bp` = 500,
        `new_interest_rate_bp` = 250, `old_land_price_bp` = 200, `new_land_price_bp` = 400
    WHERE `id` = '5eed000000000000004603';
UPDATE `monopoly_price_rents` SET `product_kind` = 'burgundy_grand_cru'
    WHERE `id` = '5eed000000000000004602' AND `product_kind` = 'extraordinary_wine';
UPDATE `building_site_rents` SET `annual_rent_labour_minutes` = 300
    WHERE `id` = '5eed000000000000004600' AND `annual_rent_labour_minutes` = 720000;
ALTER TABLE `land_price_scenarios`
    DROP COLUMN `new_capital_bp`,
    DROP COLUMN `old_capital_bp`,
    DROP COLUMN `new_product_price_bp`,
    DROP COLUMN `old_product_price_bp`,
    DROP COLUMN `new_incorporated_interest_bp`,
    DROP COLUMN `old_incorporated_interest_bp`;
ALTER TABLE `building_site_rents` DROP COLUMN `improved_annual_rent_labour_minutes`;
