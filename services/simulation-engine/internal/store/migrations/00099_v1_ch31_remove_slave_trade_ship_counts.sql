-- +goose Up
-- Ch. 31 (#582, R-dde489): the five 'slave-trade' colonial transfers
-- (5eed...3112 to 5eed...3116) stored Marx's Liverpool ship counts (15, 53,
-- 74, 96, 132 ships in 1730, 1751, 1760, 1770, 1792) multiplied by 1,000 as
-- if they were pence. Ship counts are not values. They are modelled as a
-- SlaveTradeFleet series (year, ships) in the domain package instead.
DELETE FROM colonial_transfers WHERE id IN (
    '5eed000000000000003112',
    '5eed000000000000003113',
    '5eed000000000000003114',
    '5eed000000000000003115',
    '5eed000000000000003116'
);

-- +goose Down
INSERT INTO colonial_transfers (id, historical_stage_id, `from`, `to`, value_pence, method, created_at)
VALUES
    ('5eed000000000000003112', '5eed000000000000002601', 'West Africa', 'England', 15000,  'slave-trade', '1867-01-01 00:00:00.000000'),
    ('5eed000000000000003113', '5eed000000000000002601', 'West Africa', 'England', 53000,  'slave-trade', '1867-01-01 00:00:00.000000'),
    ('5eed000000000000003114', '5eed000000000000002601', 'West Africa', 'England', 74000,  'slave-trade', '1867-01-01 00:00:00.000000'),
    ('5eed000000000000003115', '5eed000000000000002601', 'West Africa', 'England', 96000,  'slave-trade', '1867-01-01 00:00:00.000000'),
    ('5eed000000000000003116', '5eed000000000000002601', 'West Africa', 'England', 132000, 'slave-trade', '1867-01-01 00:00:00.000000');
