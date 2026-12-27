-- +goose Up
-- R-bc04e5. Vol. III Ch. 47: the peasant's income is conflated because one
-- person is landowner, capitalist and labourer at once. is_conflated is derived
-- from these identities for new rows. Earlier user rows keep empty identities
-- and the flag they were entered with.
ALTER TABLE `small_peasant_productions`
    ADD COLUMN `landowner_id` VARCHAR(64) NOT NULL DEFAULT '',
    ADD COLUMN `capitalist_id` VARCHAR(64) NOT NULL DEFAULT '',
    ADD COLUMN `labourer_id` VARCHAR(64) NOT NULL DEFAULT '';

UPDATE `small_peasant_productions`
    SET `landowner_id` = 'small-peasant', `capitalist_id` = 'small-peasant', `labourer_id` = 'small-peasant'
    WHERE `id` = '5eed000000000000004706';

-- +goose Down
ALTER TABLE `small_peasant_productions`
    DROP COLUMN `landowner_id`,
    DROP COLUMN `capitalist_id`,
    DROP COLUMN `labourer_id`;
