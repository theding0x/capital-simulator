-- +goose Up
-- Ch. 16 obtains commercial capital in its pure form by stripping it of
-- storage, transport and distribution (#600). The one seeded storage record
-- becomes an ordinary advance for buying and selling.
UPDATE commercial_capitals
   SET `function` = 0,
       commodity_description = '£1,500 advanced to buy linen for resale'
 WHERE id = '5eed000000000000001603';

-- +goose Down
UPDATE commercial_capitals
   SET `function` = 1,
       commodity_description = 'Storage variant: £1,500 stock held by merchant awaiting favourable price'
 WHERE id = '5eed000000000000001603';
