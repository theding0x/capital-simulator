-- +goose Up
-- Vol. III Ch. 48 (issue #403): capital's revenue is profit after rent. The text
-- means "average profit (equal to profit of enterprise plus interest) which is
-- already limited by the deduction of rent from the aggregate profit"; profit and
-- ground-rent "added together ... form the sum of social surplus-value". The seed
-- gave capital 20, before rent, beside the rent of 3, so its revenues came to 103
-- against a value of 100. Now 17 + 3 + 80 = 100 = v + s.
--
-- User-created rows made under the old rule are left as they are.
UPDATE `revenue_streams` SET `apparent_revenue_bp` = 17 WHERE `id` = '5eed000000000000004801';
UPDATE `trinity_formulas` SET `total_apparent_revenue_bp` = 100 WHERE `id` = '5eed000000000000004800';

-- +goose Down
UPDATE `trinity_formulas` SET `total_apparent_revenue_bp` = 103 WHERE `id` = '5eed000000000000004800';
UPDATE `revenue_streams` SET `apparent_revenue_bp` = 20 WHERE `id` = '5eed000000000000004801';
