-- +goose Up
-- #579 (R-ffc29f). Vol. III Ch. 22 gives the rate of interest in the years it
-- cites ("4½% in the spring of 1842 ... 2% in the spring and summer of 1843 ...
-- 1½% [in September] ... 8% and higher during the crisis of 1847") and no
-- average rate of profit for them. The table requires one (rate_bp must stay
-- below it), so rows 2202 and 2203 keep 2000 bp, which is the hypothetical 20%
-- of the chapter's own example, and the period text now carries the
-- provenance: interest historical, profit rate illustrative. Guarded on the
-- 00044 strings, so an edited row is left alone.
UPDATE `rate_of_interests`
    SET `period` = '1843 (interest: Marx; profit rate 20% illustrative)'
    WHERE `id` = '5eed000000000000002202'
      AND `period` = '1843 prosperity';

UPDATE `rate_of_interests`
    SET `period` = '1847 crisis (interest: Marx; profit rate 20% illustrative)'
    WHERE `id` = '5eed000000000000002203'
      AND `period` = '1847 crisis';

-- +goose Down
UPDATE `rate_of_interests`
    SET `period` = '1843 prosperity'
    WHERE `id` = '5eed000000000000002202'
      AND `period` = '1843 (interest: Marx; profit rate 20% illustrative)';

UPDATE `rate_of_interests`
    SET `period` = '1847 crisis'
    WHERE `id` = '5eed000000000000002203'
      AND `period` = '1847 crisis (interest: Marx; profit rate 20% illustrative)';
