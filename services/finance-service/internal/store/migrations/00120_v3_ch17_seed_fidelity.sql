-- +goose Up
-- #559 (R-3d5999, R-6d8078). The 00034 seeds read Marx's 720c + 180v as 720 of
-- productive and 180 of commercial capital and invented s = 144 (20% → 16%).
-- Vol. III Ch. 17: "total industrial capital advanced … = 720c + 180v = 900
-- … s' = 100% … aside from these £900 of industrial capital, there are still
-- £100 of merchant's capital" (180/900 = 20% → 180/1,000 = 18%), and later "a
-- productive capital of 900 plus a merchant's capital of 150, together =
-- 1,050. The average rate of profit, therefore, sinks to 17 1/7%". Decimal
-- pence at £ = 100:
--
--   1701: 90000 + 10000, s 18000 → 2000 bp, 1800 bp (18%).
--   1702: 90000 + 15000, s 18000 → 2000 bp, 1714 bp (17 1/7%, half-up).
--         Of Marx's 150, 50 is capital advanced for circulation costs; this
--         row records only the rate, not his 1,130 selling price.
--
-- 1703 (800 + 100, s 160) has no counterpart in the text and is removed.
-- Each statement is guarded on the 00034 values, so an edited row is left alone.
UPDATE commercial_profits
    SET productive_capital = 90000, commercial_capital = 10000, surplus_value = 18000,
        unadjusted_rate_bp = 2000, adjusted_rate_bp = 1800
    WHERE id = '5eed000000000000001701'
      AND productive_capital = 720000 AND commercial_capital = 180000 AND surplus_value = 144000;

UPDATE commercial_profits
    SET productive_capital = 90000, commercial_capital = 15000, surplus_value = 18000,
        unadjusted_rate_bp = 2000, adjusted_rate_bp = 1714
    WHERE id = '5eed000000000000001702'
      AND productive_capital = 720000 AND commercial_capital = 180000 AND surplus_value = 72000;

DELETE FROM commercial_profits
    WHERE id = '5eed000000000000001703'
      AND productive_capital = 800000 AND commercial_capital = 100000 AND surplus_value = 160000;

-- +goose Down
UPDATE commercial_profits
    SET productive_capital = 720000, commercial_capital = 180000, surplus_value = 144000,
        unadjusted_rate_bp = 2000, adjusted_rate_bp = 1600
    WHERE id = '5eed000000000000001701'
      AND productive_capital = 90000 AND commercial_capital = 10000 AND surplus_value = 18000;

UPDATE commercial_profits
    SET productive_capital = 720000, commercial_capital = 180000, surplus_value = 72000,
        unadjusted_rate_bp = 1000, adjusted_rate_bp = 800
    WHERE id = '5eed000000000000001702'
      AND productive_capital = 90000 AND commercial_capital = 15000 AND surplus_value = 18000;

INSERT IGNORE INTO commercial_profits
    (id, productive_capital, commercial_capital, surplus_value, unadjusted_rate_bp, adjusted_rate_bp, new_value_created, created_at)
VALUES
    ('5eed000000000000001703', 800000, 100000, 160000, 2000, 1778, 0, '2026-05-01 00:00:02.000000');
