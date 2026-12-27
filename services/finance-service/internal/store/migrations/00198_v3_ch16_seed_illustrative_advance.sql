-- +goose Up
-- #630 (R-8875b7). £1,500 occurs nowhere in Vol. III Ch. 16, whose figures are
-- the linen dealer's £3,000 and the £3,000 of wine bought on credit. The row is
-- kept as a second advance and labelled for what it is.
UPDATE commercial_capitals
   SET commodity_description = 'Illustrative (not a Ch. 16 figure): £1,500 advanced to buy linen for resale'
 WHERE id = '5eed000000000000001603'
   AND commodity_description = '£1,500 advanced to buy linen for resale';

-- +goose Down
UPDATE commercial_capitals
   SET commodity_description = '£1,500 advanced to buy linen for resale'
 WHERE id = '5eed000000000000001603'
   AND commodity_description = 'Illustrative (not a Ch. 16 figure): £1,500 advanced to buy linen for resale';
