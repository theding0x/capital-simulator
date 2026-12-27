-- +goose Up
-- Vol. III Ch. 43 (#631). Table XXIV has rents in quarter shillings (581¼s), so
-- rent is kept in pence, 12 to the shilling, as the price already is. NOT safe
-- for an older revision still serving: it names the old columns and will fail on
-- these tables until traffic has moved.
ALTER TABLE `rising_price_dr2_outcomes` RENAME COLUMN `total_rent_shillings` TO `total_rent_pence`;
UPDATE `rising_price_dr2_outcomes` SET `total_rent_pence` = `total_rent_pence` * 12;
ALTER TABLE `engels_table_entries` RENAME COLUMN `rent_shillings` TO `rent_pence`;
UPDATE `engels_table_entries` SET `rent_pence` = `rent_pence` * 12;

-- +goose Down
-- A rent that is not a whole number of shillings is rounded down.
UPDATE `engels_table_entries` SET `rent_pence` = `rent_pence` DIV 12;
ALTER TABLE `engels_table_entries` RENAME COLUMN `rent_pence` TO `rent_shillings`;
UPDATE `rising_price_dr2_outcomes` SET `total_rent_pence` = `total_rent_pence` DIV 12;
ALTER TABLE `rising_price_dr2_outcomes` RENAME COLUMN `total_rent_pence` TO `total_rent_shillings`;
