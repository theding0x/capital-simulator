-- +goose Up
-- #579 (R-5cddf5, R-d36962). Vol. III Ch. 31.
--
-- R-5cddf5. "if £20 were loaned five times per day, a money-capital of £100
-- would be loaned, and this would imply ... that this £20 would have served,
-- moreover, at least four times as a means of purchase or payment": lending
-- alone does not create loan capital. LoanCapitalVelocity gains
-- InterveningPurchases, persisted as velocity_intervening_purchases. DEFAULT 0
-- is exact for every once-lent row (times_lent = 1 needs no purchase); seed
-- 3100 (the £20 lent five times) takes 4.
--
-- R-d36962. The Ipswich and post-crisis magnitudes (200,000,000 and
-- 300,000,000; reserve savings 5,000,000 and 2,000,000) are ILLUSTRATIVE; the
-- chapter says only that deposits near Ipswich "increased four-fold" and that
-- farmers "paying only £50 per annum rent" keep deposits. Descriptions now say
-- so. Seed 3102 adds the Bank of England deposits of 12 November 1857
-- (£22,500,000 = 2,250,000,000 decimal pence), whose entire reserve "was only
-- £580,751" (58,075,100): the reserve is carried by credit.BankReserve in the
-- tests and recorded in the description.
ALTER TABLE `floating_capitals`
    ADD COLUMN `velocity_intervening_purchases` BIGINT NOT NULL DEFAULT 0 AFTER `velocity_times_lent`;

UPDATE `floating_capitals`
    SET `velocity_intervening_purchases` = 4,
        `description` = 'rural surplus rediscounted by Lombard Street bill-brokers to the manufacturing centres; accompanies real accumulation. Marx: deposits near Ipswich increased four-fold, farmers paying only £50 a year rent keep deposits; the amount and the till economies are illustrative. £20 lent five times is £100 of loan capital only with four intervening purchases'
    WHERE `id` = '5eed000000000000003100'
      AND `velocity_intervening_purchases` = 0;

UPDATE `floating_capitals`
    SET `description` = 'money lying fallow after a crisis, simply transformed into loan capital; inverse to real accumulation. The amount and the circulation-reserve economy are illustrative'
    WHERE `id` = '5eed000000000000003101'
      AND `description` = 'money lying fallow after a crisis, simply transformed into loan capital; inverse to real accumulation';

INSERT INTO `floating_capitals`
    (`id`, `name`, `amount`, `source`, `velocity_money_amount`, `velocity_times_lent`, `velocity_intervening_purchases`, `velocity_loan_capital_created`, `reserve_saving_amount`, `reserve_saving_description`, `description`, `created_at`)
VALUES
    ('5eed000000000000003102',
     'Bank of England deposits, 12 November 1857',
     2250000000,
     2,
     0,
     1,
     0,
     0,
     0,
     'no economy recorded',
     'deposits of £22,500,000 (Bank Acts, 1858) against an entire reserve of only £580,751 (58,075,100 decimal pence), on the day the Bank Act of 1844 was suspended',
     '2025-01-01 00:02:00.000000');

-- +goose Down
DELETE FROM `floating_capitals` WHERE `id` = '5eed000000000000003102';
UPDATE `floating_capitals`
    SET `description` = 'money lying fallow after a crisis, simply transformed into loan capital; inverse to real accumulation'
    WHERE `id` = '5eed000000000000003101';
UPDATE `floating_capitals`
    SET `description` = 'rural surplus rediscounted by Lombard Street bill-brokers to the manufacturing centres; accompanies real accumulation'
    WHERE `id` = '5eed000000000000003100';
ALTER TABLE `floating_capitals` DROP COLUMN `velocity_intervening_purchases`;
