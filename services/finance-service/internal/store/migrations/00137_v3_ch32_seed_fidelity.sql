-- +goose Up
-- #579 (R-7282fd). Vol. III Ch. 32.
--
-- Seed 3200 (release by a fall in the price of raw materials, not reinvested)
-- carried a 25% overstatement and the reading "merely overstates real
-- accumulation". Marx reads the two releases by their cause: the first
-- "expresses a repetition of the reproduction process under more favourable
-- conditions, an actual release of a portion of formerly tied-up capital; in
-- other words, an opportunity for expanding the reproduction process", the
-- merchant's money released by interruptions "expresses merely an
-- interruption", a promotion of the accumulation process in one case and its
-- obstruction in the other. The overstatement does not apply to a price-fall
-- release (CapitalRelease now rejects a non-zero value for that cause), so the
-- row takes 0 bp and the promotion reading. The released_amount stays as an
-- illustrative magnitude: the chapter states none. No seed holds a
-- merchant-idle-money release, so no other row changes. Guarded on the 00064
-- values, so an edited row is left alone.
UPDATE `capital_releases`
    SET `overstatement_pct` = 0,
        `overstatement_description` = 'not applicable: a release by a fall in input prices is an actual release of tied-up capital',
        `description` = 'raw-material prices fall; the same reproduction ties up less money; the difference is released, an opportunity to expand reproduction not yet taken (illustrative amount)'
    WHERE `id` = '5eed000000000000003200'
      AND `overstatement_pct` = 2500;

-- +goose Down
UPDATE `capital_releases`
    SET `overstatement_pct` = 2500,
        `overstatement_description` = 'freed money lent out but not reinvested; loan capital overstates real accumulation',
        `description` = 'raw-material prices fall; the same reproduction ties up less money; the difference is lent out'
    WHERE `id` = '5eed000000000000003200'
      AND `overstatement_pct` = 0;
