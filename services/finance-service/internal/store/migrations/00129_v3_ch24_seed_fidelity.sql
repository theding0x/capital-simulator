-- +goose Up
-- #579 (R-82f95b, R-d951b7). Vol. III Ch. 24.
-- Rows 2400 and 2401 are scaled illustrations, not Marx's figures; the table
-- has no label column, so this header records the reading.
--   2400 (10000 units, 5%, 100 periods): a scaled stand-in for Dr. Price's
--        series. Marx gives one penny at 5% compound interest, "put out at our
--        Saviour's birth", which integer pence cannot carry (a penny never grows by
--        rounding; carried over the full span the series overflows int64).
--   2401 (250000, 5%, 10 periods): the £250,000 is Marx's (Pitt's law "ordered
--        the accumulation of £250,000"); the rate and the ten-year term are
--        illustrative, Marx gives neither. His target, that "with the expired
--        annuities, the fund should have grown to £4,000,000 annually", is a
--        quoted figure here, not a computed value.
-- New row 2402: Josiah Child, quoted in the same chapter: "£100 at 10% would
-- produce in 70 years by compound interest £102,400". £100 is 10000 decimal
-- pence. Annual compounding at 10% for 70 years gives 7898134 (£78,981.34);
-- Child's £102,400 reckons a doubling every seven years (about 10.4% a year).
-- The row stores the model's value, and the gap to the quoted figure is the
-- point of the fixture.
INSERT INTO `compound_interest_schedules`
    (`id`, `principal`, `rate_bp`, `period_years`, `final_value`, `new_value_created`, `fetish_form`, `created_at`)
VALUES
    ('5eed000000000000002402', 10000, 1000, 70, 7898134, 0, 2, '2024-01-01 00:02:00.000000');

-- +goose Down
DELETE FROM `compound_interest_schedules`
WHERE `id` = '5eed000000000000002402';
