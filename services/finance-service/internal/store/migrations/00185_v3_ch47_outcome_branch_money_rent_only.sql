-- +goose Up
-- R-6d72aa, R-627182. Vol. III Ch. 47, section IV: the fork between capitalist
-- tenancy and peasant freehold opens only at the further development of
-- money-rent. 00146 stamped every transition capitalist_tenancy.
ALTER TABLE `historical_rent_transitions` ALTER COLUMN `outcome_branch` SET DEFAULT '';

-- A freehold recorded as arrival at capitalist rent (the only way to enter it
-- before) becomes what it says: money-rent with no further rent form (to_stage 0).
UPDATE `historical_rent_transitions` SET `to_stage` = 0
    WHERE `outcome_branch` = 'peasant_freehold' AND `from_stage` = 3 AND `to_stage` = 4;

-- Every other transition that is not a way out of money-rent has no branch.
UPDATE `historical_rent_transitions` SET `outcome_branch` = ''
    WHERE NOT (`from_stage` = 3 AND `to_stage` IN (0, 4));

-- +goose Down
UPDATE `historical_rent_transitions` SET `to_stage` = 4
    WHERE `outcome_branch` = 'peasant_freehold' AND `from_stage` = 3 AND `to_stage` = 0;
UPDATE `historical_rent_transitions` SET `outcome_branch` = 'capitalist_tenancy'
    WHERE `id` = '5eed000000000000004704';
ALTER TABLE `historical_rent_transitions` ALTER COLUMN `outcome_branch` SET DEFAULT 'capitalist_tenancy';
