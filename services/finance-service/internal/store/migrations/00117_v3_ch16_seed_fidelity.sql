-- +goose Up
-- #559 (R-3c4789). Row 1602 described a "£600 commodity-capital (400c+100v+100s)"
-- handoff that occurs nowhere in Vol. III Ch. 16, and stored it as 600000
-- decimal pence (£6,000), ten times the £600 it named. The industrial →
-- commercial handoff with figures in the text is Ch. 17's: "aside from these
-- £900 of industrial capital, there are still £100 of merchant's capital",
-- which buys 720c + 180v + 180s at 1,062 and sells it at its value, 1,080.
-- The row now holds that merchant's capital of £100 (10000 decimal pence).
-- Guarded on the 00032 values, so an edited row is left alone.
UPDATE commercial_capitals
    SET money_advanced = 10000,
        commodity_description = 'Ch. 17 handoff: £100 merchant''s capital beside £900 industrial; buys 720c+180v+180s at 1,062, sells at its value 1,080'
    WHERE id = '5eed000000000000001602'
      AND money_advanced = 600000;

-- +goose Down
UPDATE commercial_capitals
    SET money_advanced = 600000,
        commodity_description = 'Industrial handoff: £600 commodity-capital (400c+100v+100s) realised by merchant'
    WHERE id = '5eed000000000000001602'
      AND money_advanced = 10000;
