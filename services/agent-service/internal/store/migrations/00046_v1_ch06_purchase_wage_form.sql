-- #526, R-a9ca47: a labour-power purchase may name the seller's Ch. 19
-- wage-form, whose daily pence must be the purchase's daily wage at the MELT.
-- NULL for every existing row: they were made before the link existed.
-- (The debit of the buyer's money_capital is applied to new purchases only;
-- seeded capitalists keep their stated advance.)

-- +goose Up
ALTER TABLE labour_power_purchases
    ADD COLUMN wage_form_id VARCHAR(24) NULL AFTER contract_days;

-- +goose Down
ALTER TABLE labour_power_purchases
    DROP COLUMN wage_form_id;
