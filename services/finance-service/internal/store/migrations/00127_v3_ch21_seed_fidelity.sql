-- +goose Up
-- #579 (R-446da4, R-c5fcd6, R-4d5520, R-6c692b). Vol. III Ch. 21.
-- Row 2100 was "£1,000 at 5%", which is Ch. 24 material (Price's compound
-- interest), not Ch. 21. The chapter's own figures: an annual average rate of
-- profit of 20%; a £100 machine that yields £20; "£5 at the close of the year"
-- to the owner of the £100. The row now holds that fixture: £100 = 10000
-- decimal pence, 500 bp, 365 days, interest 500, returned 10500, bounded by an
-- average profit rate of 2000 bp. Guarded on the 00042 values.
-- Row 2101 is a generic loan, illustrative (Ch. 21 gives no £5,000 at 15%).
-- Under the new formula interest accrues pro rata over the term on an
-- actual/365 basis: RoundHalfUp(500000*1500*180, 10000*365) = 36986
-- (36986.30...), returned 536986. Guarded on interest_earned = 75000.
UPDATE `interest_bearing_capitals`
    SET `money_advanced` = 10000,
        `interest_earned` = 500,
        `money_returned` = 10500,
        `average_profit_rate_bp` = 2000
    WHERE `id` = '5eed000000000000002100'
      AND `money_advanced` = 100000
      AND `interest_earned` = 5000;

UPDATE `interest_bearing_capitals`
    SET `interest_earned` = 36986,
        `money_returned` = 536986,
        `average_profit_rate_bp` = 2000
    WHERE `id` = '5eed000000000000002101'
      AND `interest_earned` = 75000;

-- Any other seeded row left unrecorded takes the chapter's 20%.
UPDATE `interest_bearing_capitals`
    SET `average_profit_rate_bp` = 2000
    WHERE `id` LIKE '5eed0000000000000021%'
      AND `average_profit_rate_bp` = 0;

-- +goose Down
UPDATE `interest_bearing_capitals`
    SET `money_advanced` = 100000,
        `interest_earned` = 5000,
        `money_returned` = 105000,
        `average_profit_rate_bp` = 0
    WHERE `id` = '5eed000000000000002100'
      AND `money_advanced` = 10000
      AND `interest_earned` = 500;

UPDATE `interest_bearing_capitals`
    SET `interest_earned` = 75000,
        `money_returned` = 575000,
        `average_profit_rate_bp` = 0
    WHERE `id` = '5eed000000000000002101'
      AND `interest_earned` = 36986;
