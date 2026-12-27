-- +goose Up
-- Ch. 31 (#614, R-02ba97): Marx gives the Bank of England's 8% and 1694 but no
-- principal; the seeded 2400000 pence is ILLUSTRATIVE. Say so in the record.
UPDATE national_debts
   SET creditor_class = 'private-bankers (principal illustrative)'
 WHERE id = '5eed000000000000003121';

-- +goose Down
UPDATE national_debts
   SET creditor_class = 'private-bankers'
 WHERE id = '5eed000000000000003121';
