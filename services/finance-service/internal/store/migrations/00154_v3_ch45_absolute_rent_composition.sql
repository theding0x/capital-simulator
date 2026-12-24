-- +goose Up
-- Vol. III Ch. 45 (issue #618): an absolute rent exists only where the composition
-- of the agricultural capital is below the social average, so the record names the
-- composition it rests on. Rows from before this column keep '' (not recorded).
-- The seeded rent of 20 rests on the seeded capital 60c + 40v.
ALTER TABLE `absolute_rents`
    ADD COLUMN `agricultural_composition_id` VARCHAR(24) NOT NULL DEFAULT '' AFTER `value_price_gap_id`;
UPDATE `absolute_rents` SET `agricultural_composition_id` = '5eed000000000000004500' WHERE `id` = '5eed000000000000004502';

-- +goose Down
ALTER TABLE `absolute_rents` DROP COLUMN `agricultural_composition_id`;
