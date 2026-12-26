-- +goose Up
-- Vol. II Ch. 20: the two seeded exchanges between the departments both
-- described Dept I's sale of means of production, and said Dept I ships
-- consumption goods (#611, R-3ae697). In Marx's account Dept I's labourers and
-- capitalists buy articles of consumption from Dept II, and Dept II then buys
-- means of production from Dept I. from -> to is the direction of the money.
UPDATE interdepartment_exchanges
    SET kind = 'money_for_goods',
        description = 'I(v+s) → II: Dept I labourers and capitalists buy articles of consumption from Dept II; money flows I→II'
    WHERE id = '5eed000000000000002005' AND kind = 'goods_for_money' AND description = 'I(v+s) → II: Dept I ships consumption goods; money flows II→I';

UPDATE interdepartment_exchanges
    SET kind = 'money_for_goods',
        description = 'II(c) → I: Dept II buys means of production from Dept I with that money; money flows II→I'
    WHERE id = '5eed000000000000002006' AND kind = 'money_for_goods' AND description = 'II(c) → I: Dept II advances money; receives means of production from Dept I';

-- +goose Down
UPDATE interdepartment_exchanges
    SET kind = 'goods_for_money',
        description = 'I(v+s) → II: Dept I ships consumption goods; money flows II→I'
    WHERE id = '5eed000000000000002005' AND kind = 'money_for_goods' AND description = 'I(v+s) → II: Dept I labourers and capitalists buy articles of consumption from Dept II; money flows I→II';

UPDATE interdepartment_exchanges
    SET kind = 'money_for_goods',
        description = 'II(c) → I: Dept II advances money; receives means of production from Dept I'
    WHERE id = '5eed000000000000002006' AND kind = 'money_for_goods' AND description = 'II(c) → I: Dept II buys means of production from Dept I with that money; money flows II→I';
