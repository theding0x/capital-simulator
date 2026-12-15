-- +goose Up
-- #582 (R-098363). Vol. III Ch. 20. Marx treats Dutch carrying trade as an
-- example of merchant capital dominating production in the pre-capitalist
-- period, not as a transition to wage labour (Ch. 20 text l.207-214). Seed 2003
-- moves from stage 2 (transition) to stage 1 (pre-capitalist), with
-- wage_labour 0 and a subordination_index of 1000 (ordinal-illustrative: it
-- must exceed Genoa's 800 and stay below the 7000 of subordination). The
-- indices of every row are ordinal-illustrative; Marx gives no such measure.
UPDATE `historical_merchant_capitals`
    SET `stage` = 1,
        `wage_labour` = 0,
        `subordination_index` = 1000
    WHERE `id` = '5eed000000000000002003'
      AND `stage` = 2;

-- +goose Down
UPDATE `historical_merchant_capitals`
    SET `stage` = 2,
        `wage_labour` = 0,
        `subordination_index` = 3000
    WHERE `id` = '5eed000000000000002003'
      AND `stage` = 1;
