-- +goose Up
-- #582 (R-d19a4c). Vol. III Ch. 47 (text l.607-615): the dissolution of
-- money-rent leads either to capitalist tenancy or to peasant freehold. The
-- branch is recorded on the transition; stages stay 1..4 with one-way
-- progression. Existing rows (incl. seed 4705) default to capitalist_tenancy.
ALTER TABLE `historical_rent_transitions`
    ADD COLUMN `outcome_branch` VARCHAR(32) NOT NULL DEFAULT 'capitalist_tenancy';

-- +goose Down
ALTER TABLE `historical_rent_transitions` DROP COLUMN `outcome_branch`;
