-- +goose Up
-- Vol. III Ch. 31 (issue #622): seed 3100, the Ipswich deposits, was stored as
-- source 2, which accompanies real accumulation. Ch. 30 names Ipswich for the
-- opposite: an expansion of money-capital "which arises out of the fact that, in
-- view of the expansion of banking ... what was formerly a private hoard or coin
-- reserve is always converted into loanable capital for a definite time, does not
-- indicate a growth in productive capital". Ch. 31 puts it in section 1, where "an
-- accumulation of loan capital can take place without any actual accumulation".
--
-- floating_capitals.source gains the value 3 (banking technique: loan capital
-- grows without real accumulation) beside 1 (inverse) and 2 (accompanies). The
-- column is an INT with no CHECK, so only the row changes.
UPDATE `floating_capitals`
    SET `source` = 3,
        `description` = 'rural surplus rediscounted by Lombard Street bill-brokers to the manufacturing centres; loan capital grows without real accumulation, by the expansion of banking, and does not indicate a growth in productive capital (Ch. 30). Marx: deposits near Ipswich increased four-fold, farmers paying only £50 a year rent keep deposits; the amount and the till economies are illustrative. £20 lent five times is £100 of loan capital only with four intervening purchases'
    WHERE `id` = '5eed000000000000003100'
      AND `source` = 2;

-- +goose Down
-- User-created rows with source 3 are left as they are.
UPDATE `floating_capitals`
    SET `source` = 2,
        `description` = 'rural surplus rediscounted by Lombard Street bill-brokers to the manufacturing centres; accompanies real accumulation. Marx: deposits near Ipswich increased four-fold, farmers paying only £50 a year rent keep deposits; the amount and the till economies are illustrative. £20 lent five times is £100 of loan capital only with four intervening purchases'
    WHERE `id` = '5eed000000000000003100'
      AND `source` = 3;
