-- +goose Up
-- Vol. III Ch. 45 (#631). The seed now holds the chapter's own example: social
-- capital 85c + 15v, agricultural 75c + 25v, s' 100%, price of production 115,
-- value 125. Composition shares are basis points. The rent limit is in
-- labour-minutes, the unit of the gap it bounds. NOT safe for an older revision
-- still serving: it names the old limit columns.
ALTER TABLE `absolute_rent_limits`
    RENAME COLUMN `max_rent_bp` TO `max_rent_labour_minutes`,
    RENAME COLUMN `actual_rent_bp` TO `actual_rent_labour_minutes`;
UPDATE `agricultural_compositions`
    SET `constant_capital_bp` = 7500, `variable_capital_bp` = 2500, `composition_ratio_bp` = 30000, `social_average_ratio_bp` = 56667
    WHERE `id` = '5eed000000000000004500';
UPDATE `value_price_gaps`
    SET `value_labour_minutes` = 125, `price_of_production_labour_minutes` = 115, `gap_labour_minutes` = 10
    WHERE `id` = '5eed000000000000004501';
UPDATE `absolute_rents` SET `surplus_value_bp` = 25, `average_profit_bp` = 15, `absolute_rent_bp` = 10
    WHERE `id` = '5eed000000000000004502';
UPDATE `absolute_rent_limits` SET `max_rent_labour_minutes` = 10, `actual_rent_labour_minutes` = 10
    WHERE `id` = '5eed000000000000004503';

-- +goose Down
UPDATE `absolute_rent_limits` SET `max_rent_labour_minutes` = 20, `actual_rent_labour_minutes` = 20
    WHERE `id` = '5eed000000000000004503';
UPDATE `absolute_rents` SET `surplus_value_bp` = 40, `average_profit_bp` = 20, `absolute_rent_bp` = 20
    WHERE `id` = '5eed000000000000004502';
UPDATE `value_price_gaps`
    SET `value_labour_minutes` = 140, `price_of_production_labour_minutes` = 120, `gap_labour_minutes` = 20
    WHERE `id` = '5eed000000000000004501';
UPDATE `agricultural_compositions`
    SET `constant_capital_bp` = 60, `variable_capital_bp` = 40, `composition_ratio_bp` = 15000, `social_average_ratio_bp` = 40000
    WHERE `id` = '5eed000000000000004500';
ALTER TABLE `absolute_rent_limits`
    RENAME COLUMN `max_rent_labour_minutes` TO `max_rent_bp`,
    RENAME COLUMN `actual_rent_labour_minutes` TO `actual_rent_bp`;
