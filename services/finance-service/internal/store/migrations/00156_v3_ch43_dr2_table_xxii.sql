-- +goose Up
-- Vol. III Ch. 43 (issue #625): the seeded rising-price outcome (variant 3, an
-- inferior soil a regulates, constant productivity) held Table XI, the baseline
-- before the second investment. It now holds Table XXII, "rent = 15 x 30 = 450
-- shillings": rents 30, 60, 90, 120, 150 on A to E.
--   capital: 100s on each of a, A to E = 600s; price of production per acre 120s
--   price:   A yields 20 bushels and 30s rent, (120 + 30) / 20 = 7s 6d
--   output:  a 120 / 7.5 = 16; A to E 20 + 24 + 28 + 32 + 36 = 140; together 156
--
-- 7s 6d is not a whole number of shillings, so the price is kept in pence, 12 to
-- the shilling. Existing prices are converted exactly.
ALTER TABLE `rising_price_dr2_outcomes`
    ADD COLUMN `price_per_bushel_pence` BIGINT NOT NULL DEFAULT 0 AFTER `price_per_bushel_shillings`;
UPDATE `rising_price_dr2_outcomes` SET `price_per_bushel_pence` = `price_per_bushel_shillings` * 12;
ALTER TABLE `rising_price_dr2_outcomes` DROP COLUMN `price_per_bushel_shillings`;
UPDATE `rising_price_dr2_outcomes`
    SET `total_capital_shillings` = 600, `total_rent_shillings` = 450, `total_output_bushels` = 156, `price_per_bushel_pence` = 90
    WHERE `id` = '5eed000000000000004306';

-- +goose Down
-- A user-created price that is not a whole number of shillings is rounded down.
UPDATE `rising_price_dr2_outcomes`
    SET `total_capital_shillings` = 250, `total_rent_shillings` = 120, `total_output_bushels` = 70, `price_per_bushel_pence` = 72
    WHERE `id` = '5eed000000000000004306';
ALTER TABLE `rising_price_dr2_outcomes`
    ADD COLUMN `price_per_bushel_shillings` BIGINT NOT NULL DEFAULT 0 AFTER `price_per_bushel_pence`;
UPDATE `rising_price_dr2_outcomes` SET `price_per_bushel_shillings` = `price_per_bushel_pence` DIV 12;
ALTER TABLE `rising_price_dr2_outcomes` DROP COLUMN `price_per_bushel_pence`;
ALTER TABLE `rising_price_dr2_outcomes` MODIFY COLUMN `price_per_bushel_shillings` BIGINT NOT NULL;
