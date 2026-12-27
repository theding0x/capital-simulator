-- +goose Up
-- R-e746a7. Vol. III Ch. 36. Migration 00144 recorded the unstated Roman rate
-- as 0, which reads as lending at no interest; Marx says the patricians exacted
-- "enormous usurious interest" but states no figure. NULL now means unstated.
ALTER TABLE `usurers_capitals`
    MODIFY COLUMN `interest_rate_bp` BIGINT NULL DEFAULT NULL;

UPDATE `usurers_capitals`
    SET `interest_rate_bp` = NULL,
        `description` = 'Usury in ancient Rome ruined plebeians and small producers alike; patrician creditors held the debtor''s person as security. Marx speaks of enormous usurious interest but states no Roman rate, so the rate is recorded as unstated. No wage labour existed: the surplus was extracted by slavery and tribute, not the purchase of labour-power.'
    WHERE `id` = '5eed000000000000003600'
      AND `interest_rate_bp` = 0;

-- +goose Down
-- The previous binary cannot scan NULL, so every unstated rate returns to 0.
UPDATE `usurers_capitals`
    SET `interest_rate_bp` = 0,
        `description` = 'Usury in ancient Rome ruined plebeians and small producers alike; patrician creditors held the debtor''s person as security. Marx states no Roman interest rate, so the rate is recorded as 0 (unstated). No wage labour existed: the surplus was extracted by slavery and tribute, not the purchase of labour-power.'
    WHERE `id` = '5eed000000000000003600'
      AND `interest_rate_bp` IS NULL;
UPDATE `usurers_capitals` SET `interest_rate_bp` = 0 WHERE `interest_rate_bp` IS NULL;
ALTER TABLE `usurers_capitals`
    MODIFY COLUMN `interest_rate_bp` BIGINT NOT NULL DEFAULT 0;
