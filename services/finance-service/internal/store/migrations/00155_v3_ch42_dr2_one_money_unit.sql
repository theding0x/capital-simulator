-- +goose Up
-- Vol. III Ch. 42 (issue #626): price and rent in one money unit, hundredths of a
-- pound, as in Ch. 39-41 (60s = £3 = 300). The seed had prices in pence (540, 360)
-- beside rents in hundredths of a pound, so a fallen price read as a rise. Marx's
-- price falls "from 60 shillings to 30 shillings per quarter": 300 to 150.
--
-- Money-rent = grain-rent (1/100 qr) x price / 100. Capital, output and grain-rent
-- on B, C and D:
--   Table IV:  £5 + £5 + £5;         4 + 6 + 8 = 18 qrs;    0 + 2 + 4 = 6 qrs;    £9
--   Table IVc: £5 + £15 + £7 10s;    4 + 18 + 12 = 34 qrs;  0 + 6 + 6 = 12 qrs;   £18
--   Table IVd: £5 + £5 + £12 10s;    4 + 6 + 20 = 30 qrs;   0 + 2 + 10 = 12 qrs;  £18
-- All three are variant 1: the additional capital is as productive as the first.
--
-- old_price_of_production_bp lets an event show that the price fell. User-created
-- events keep 0 (not recorded); their unit cannot be told, so they are not converted.
-- User-created outcomes on the two seeded events are reckoned again at the new price.
ALTER TABLE `soil_exclusion_events`
    ADD COLUMN `old_price_of_production_bp` BIGINT NOT NULL DEFAULT 0 AFTER `new_regulating_grade`;
UPDATE `soil_exclusion_events`
    SET `old_price_of_production_bp` = 300, `new_price_of_production_bp` = 150
    WHERE `id` IN ('5eed000000000000004200', '5eed000000000000004205');
UPDATE `falling_price_dr2_outcomes`
    SET `total_money_rental_bp` = 900, `total_grain_rent_qtrs` = 600, `total_output_quarters` = 1800, `total_capital_bp` = 1500
    WHERE `id` = '5eed000000000000004201';
UPDATE `falling_price_dr2_outcomes`
    SET `falling_variant` = 1, `total_money_rental_bp` = 1800, `total_grain_rent_qtrs` = 1200, `total_output_quarters` = 3000, `total_capital_bp` = 2250
    WHERE `id` = '5eed000000000000004202';
UPDATE `falling_price_dr2_outcomes`
    SET `total_money_rental_bp` = ROUND(`total_grain_rent_qtrs` * 150 / 100)
    WHERE `exclusion_event_id` IN ('5eed000000000000004200', '5eed000000000000004205') AND `id` NOT LIKE '5eed%';
INSERT INTO `falling_price_dr2_outcomes`
    (`id`, `falling_variant`, `exclusion_event_id`, `total_money_rental_bp`, `total_grain_rent_qtrs`, `total_output_quarters`, `total_capital_bp`, `created_at`)
VALUES
    ('5eed000000000000004206', 1, '5eed000000000000004205', 1800, 1200, 3400, 2750, '1867-01-01 00:00:00.000000');

-- +goose Down
DELETE FROM `falling_price_dr2_outcomes` WHERE `id` = '5eed000000000000004206';
UPDATE `falling_price_dr2_outcomes`
    SET `falling_variant` = 3, `total_money_rental_bp` = 1800, `total_grain_rent_qtrs` = 500, `total_output_quarters` = 3600, `total_capital_bp` = 1500
    WHERE `id` = '5eed000000000000004202';
UPDATE `falling_price_dr2_outcomes`
    SET `total_money_rental_bp` = 1350, `total_grain_rent_qtrs` = 250, `total_output_quarters` = 3600, `total_capital_bp` = 1500
    WHERE `id` = '5eed000000000000004201';
UPDATE `falling_price_dr2_outcomes`
    SET `total_money_rental_bp` = ROUND(`total_grain_rent_qtrs` * IF(`exclusion_event_id` = '5eed000000000000004200', 540, 360) / 100)
    WHERE `exclusion_event_id` IN ('5eed000000000000004200', '5eed000000000000004205') AND `id` NOT LIKE '5eed%';
UPDATE `soil_exclusion_events` SET `new_price_of_production_bp` = 360 WHERE `id` = '5eed000000000000004205';
UPDATE `soil_exclusion_events` SET `new_price_of_production_bp` = 540 WHERE `id` = '5eed000000000000004200';
ALTER TABLE `soil_exclusion_events` DROP COLUMN `old_price_of_production_bp`;
