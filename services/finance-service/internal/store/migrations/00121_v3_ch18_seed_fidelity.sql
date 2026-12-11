-- +goose Up
-- #559 (R-0a27f6). The 00036 seeds used £1,000 at 15% with an invented 300
-- units per turnover. Vol. III Ch. 18: "If the price of production of 1 lb. of
-- sugar were £1, the merchant could buy 100 lbs. of sugar with £100 … he would
-- add £15 to the £100, and 3s. to £1"; "If his capital turns over five times a
-- year, he will sell a commodity-capital he bought at 100 at 103 five times a
-- year"; "if the price of production of 1 lb. of sugar should fall to 1s., the
-- merchant could buy 2,000 lbs. of sugar with £100, and sell the sugar at 1s.
-- 1 4/5d. per lb." Decimal pence at £ = 100:
--
--   1801: £100, 15%, once,  100 lbs  → £15, 15 a lb (3s.).
--   1802: £100, 15%, 5×,    100 lbs  → £15, 3 a lb (3% a turnover, 100 → 103).
--   1803: £100, 15%, once, 2000 lbs  → £15, 0 a lb truncated; the exact
--         markup (3/4 decimal penny = 1 4/5d.) is derived on read.
--
-- Each statement is guarded on the 00036 values, so an edited row is left alone.
UPDATE merchant_turnovers
    SET money_advanced = 10000, general_rate_bp = 1500, turnover_count = 1, units_per_turnover = 100,
        annual_merchant_profit = 1500, markup_per_unit = 15
    WHERE id = '5eed000000000000001801'
      AND money_advanced = 100000 AND turnover_count = 1 AND units_per_turnover = 300;

UPDATE merchant_turnovers
    SET money_advanced = 10000, general_rate_bp = 1500, turnover_count = 5, units_per_turnover = 100,
        annual_merchant_profit = 1500, markup_per_unit = 3
    WHERE id = '5eed000000000000001802'
      AND money_advanced = 100000 AND turnover_count = 5 AND units_per_turnover = 300;

UPDATE merchant_turnovers
    SET money_advanced = 10000, general_rate_bp = 1500, turnover_count = 1, units_per_turnover = 2000,
        annual_merchant_profit = 1500, markup_per_unit = 0
    WHERE id = '5eed000000000000001803'
      AND money_advanced = 100000 AND turnover_count = 3 AND units_per_turnover = 300;

-- +goose Down
UPDATE merchant_turnovers
    SET money_advanced = 100000, general_rate_bp = 1500, turnover_count = 1, units_per_turnover = 300,
        annual_merchant_profit = 15000, markup_per_unit = 50
    WHERE id = '5eed000000000000001801'
      AND money_advanced = 10000 AND turnover_count = 1 AND units_per_turnover = 100;

UPDATE merchant_turnovers
    SET money_advanced = 100000, general_rate_bp = 1500, turnover_count = 5, units_per_turnover = 300,
        annual_merchant_profit = 15000, markup_per_unit = 10
    WHERE id = '5eed000000000000001802'
      AND money_advanced = 10000 AND turnover_count = 5 AND units_per_turnover = 100;

UPDATE merchant_turnovers
    SET money_advanced = 100000, general_rate_bp = 1500, turnover_count = 3, units_per_turnover = 300,
        annual_merchant_profit = 15000, markup_per_unit = 16
    WHERE id = '5eed000000000000001803'
      AND money_advanced = 10000 AND turnover_count = 1 AND units_per_turnover = 2000;
