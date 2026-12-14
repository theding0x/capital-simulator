-- +goose Up
-- #579 (R-f00b07). The rates that bound interest, money-dealing and the
-- capitalisation of fictitious capital are not free parameters: the ceiling of
-- interest is the general rate of profit (Vol. III Ch. 22) and the capitalising
-- rate is the prevailing rate of interest (Ch. 25). A record may therefore
-- name the stored general rate / RateOfInterest it was sourced from. Nullable:
-- caller-supplied rates stay allowed, and existing rows carry no provenance.
ALTER TABLE `interest_bearing_capitals`
    ADD COLUMN `general_rate_id` VARCHAR(24) NULL,
    ADD COLUMN `rate_of_interest_id` VARCHAR(24) NULL;
ALTER TABLE `money_dealing_capitals`
    ADD COLUMN `general_rate_id` VARCHAR(24) NULL;
ALTER TABLE `fictitious_capitals`
    ADD COLUMN `rate_of_interest_id` VARCHAR(24) NULL;
ALTER TABLE `fictitious_capital_valuations`
    ADD COLUMN `rate_of_interest_id` VARCHAR(24) NULL;

-- +goose Down
ALTER TABLE `fictitious_capital_valuations` DROP COLUMN `rate_of_interest_id`;
ALTER TABLE `fictitious_capitals` DROP COLUMN `rate_of_interest_id`;
ALTER TABLE `money_dealing_capitals` DROP COLUMN `general_rate_id`;
ALTER TABLE `interest_bearing_capitals`
    DROP COLUMN `rate_of_interest_id`,
    DROP COLUMN `general_rate_id`;
