-- +goose Up
-- Vol. III Ch. 47 (issue #624): capitalist ground-rent is "a mere excess of this
-- surplus-labour over that portion of it appropriated by the exploiting capitalist
-- in the form of profit", a form of surplus-profit. A payment that cuts into the
-- profit "does not constitute rent, but a deduction from profit".
-- User-created rows are left as they were entered.
UPDATE `rent_historical_forms` SET `surplus_form` = 'surplus_profit' WHERE `id` = '5eed000000000000004703';

-- +goose Down
UPDATE `rent_historical_forms` SET `surplus_form` = 'profit_deduction' WHERE `id` = '5eed000000000000004703';
