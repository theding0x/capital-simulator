-- +goose Up
-- Vol. III Ch. 15 (issue #610): fill c, v, s and restate the post-crisis rates.
-- The old rule wrote down the whole of C, v included.
--
-- Every row keeps its pre-crisis rate. The post-crisis rate becomes, rounded
-- half-up in basis points,
--     100·s·10000 / ((100 - w)·c + 100·v)
--
-- Seeded rows: s' = 50% throughout and a composition rising from 80c+20v to
-- 88c+12v, which is why their pre-crisis rates fall from 10% to 6%. The figures
-- are illustrative; the chapter gives none.
--   1501: 80c+20v+10s, w=30 -> 10/76   = 1316 (was 1429)
--   1502: 84c+16v+8s,  w=20 -> 8/83.2  =  962 (was 1000)
--   1503: 88c+12v+6s,  w=50 -> 6/56    = 1071 (was 1200)
UPDATE crises
    SET constant_capital = 80, variable_capital = 20, surplus_value = 10, post_crisis_profit_rate = 1316
    WHERE id = '5eed000000000000001501';
UPDATE crises
    SET constant_capital = 84, variable_capital = 16, surplus_value = 8, post_crisis_profit_rate = 962
    WHERE id = '5eed000000000000001502';
UPDATE crises
    SET constant_capital = 88, variable_capital = 12, surplus_value = 6, post_crisis_profit_rate = 1071
    WHERE id = '5eed000000000000001503';

-- User-created rows recorded a rate and a writedown but no composition. They are
-- ASSUMED to have the 80c : 20v of the fixture. On a capital of 10,000, s in
-- labour-minutes equals the stored rate in basis points, so that rate is kept
-- exactly. DECIMAL keeps the products from overflowing BIGINT, and LEAST the quotient.
UPDATE crises
    SET constant_capital = 8000, variable_capital = 2000, surplus_value = pre_crisis_profit_rate,
        post_crisis_profit_rate =
            (2 * CAST(LEAST(pre_crisis_profit_rate, 1900000000000000000) AS DECIMAL(40,0)) * 1000000
                + (100 - constant_capital_writedown) * 8000 + 200000)
            DIV (2 * ((100 - constant_capital_writedown) * 8000 + 200000))
    WHERE id NOT IN ('5eed000000000000001501', '5eed000000000000001502', '5eed000000000000001503');

-- +goose Down
-- The old rule, pre·10000 / (10000 - w·100) rounded half-up, needs only the
-- pre-crisis rate, so it restates every row, whenever it was created.
UPDATE crises
    SET post_crisis_profit_rate =
        (CAST(pre_crisis_profit_rate AS DECIMAL(40,0)) * 10000 + (10000 - constant_capital_writedown * 100) DIV 2)
        DIV (10000 - constant_capital_writedown * 100)
    WHERE id NOT IN ('5eed000000000000001501', '5eed000000000000001502', '5eed000000000000001503');
UPDATE crises SET post_crisis_profit_rate = 1429 WHERE id = '5eed000000000000001501';
UPDATE crises SET post_crisis_profit_rate = 1000 WHERE id = '5eed000000000000001502';
UPDATE crises SET post_crisis_profit_rate = 1200 WHERE id = '5eed000000000000001503';
UPDATE crises SET constant_capital = 0, variable_capital = 0, surplus_value = 0;
