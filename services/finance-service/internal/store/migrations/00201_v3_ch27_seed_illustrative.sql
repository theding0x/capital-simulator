-- +goose Up
-- #630 (R-68468f). Vol. III Ch. 27 names no co-operative factory, and its only
-- stock company with figures is the United Alkali Trust (added by Engels). The
-- other three rows are illustrative and are now named so; the Rochdale Pioneers
-- of 1844 were also a retail society, not a factory. The railway's dividend
-- (£400,000, 4%) is illustrative too: "In railways, for instance" (Ch. 14) is
-- Marx's case of capital yielding dividends, without figures.
UPDATE `stock_companies`
   SET `name` = 'Illustrative railway company',
       `annual_dividend` = 40000000,
       `description` = 'Illustrative figures: large fixed capital in permanent way and rolling stock, yielding a dividend below the average rate'
 WHERE `id` = '5eed000000000000002701'
   AND `name` = 'South Eastern Railway';

UPDATE `cooperative_factories`
   SET `name` = 'Illustrative co-operative factory A',
       `description` = 'Illustrative figures: 28 worker-owners, £28 advanced'
 WHERE `id` = '5eed000000000000002710'
   AND `name` = 'Rochdale Pioneers Cooperative';

UPDATE `cooperative_factories`
   SET `name` = 'Illustrative co-operative factory B',
       `description` = 'Illustrative figures: 120 worker-owners, £5,000 advanced'
 WHERE `id` = '5eed000000000000002711'
   AND `name` = 'Paisley Thread Works Cooperative';

-- +goose Down
UPDATE `stock_companies`
   SET `name` = 'South Eastern Railway',
       `annual_dividend` = 0,
       `description` = 'Large fixed capital in permanent way and rolling stock; functioning capitalist separated from ownership'
 WHERE `id` = '5eed000000000000002701'
   AND `name` = 'Illustrative railway company';

UPDATE `cooperative_factories`
   SET `name` = 'Rochdale Pioneers Cooperative',
       `description` = 'First modern workers cooperative (1844); positive sprout of the new mode of production within the old'
 WHERE `id` = '5eed000000000000002710'
   AND `name` = 'Illustrative co-operative factory A';

UPDATE `cooperative_factories`
   SET `name` = 'Paisley Thread Works Cooperative',
       `description` = 'Worker-owned thread mill; associated producers controlling their own conditions of production'
 WHERE `id` = '5eed000000000000002711'
   AND `name` = 'Illustrative co-operative factory B';
