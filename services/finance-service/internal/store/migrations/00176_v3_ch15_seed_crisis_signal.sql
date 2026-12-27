-- +goose Up
-- Vol. III Ch. 15 exemplars of a derived crisis (#611). The compositions are
-- illustrative; the writedown rule is the model's own (tendency/crisis_signal.go).
--   1507: §III's capital of 1,000 increased to 1,500 and yielding no more: the
--         additional 500 yields nothing. 1200c+300v+100s, w = 500/1200 = 42.
--   1508: commodities unsold, 10 of value on 80c+20v+10s, w = 10/80 = 13.
INSERT INTO crises
    (id, constant_capital_writedown, constant_capital, variable_capital, surplus_value,
     pre_crisis_profit_rate, post_crisis_profit_rate, created_at, crisis_signal, unrealised_value, excess_capital)
VALUES
    ('5eed000000000000001507', 42, 1200, 300, 100,  667, 1004, '2026-05-01 00:00:03.000000', 'absolute_overaccumulation', 0, 500),
    ('5eed000000000000001508', 13,   80,  20,  10, 1000, 1116, '2026-05-01 00:00:04.000000', 'realisation_failure', 10, 0);

-- +goose Down
DELETE FROM crises WHERE id IN ('5eed000000000000001507', '5eed000000000000001508');
