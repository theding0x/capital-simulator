-- +goose Up
-- #526 (R-b33d3b). A storage cost may name the supply it was incurred on;
-- its nature then follows the supply: price_adding for a normal supply,
-- realisation_loss for a stagnant one. Empty for every other cost.
ALTER TABLE circulation_costs ADD COLUMN commodity_supply_id CHAR(24) NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE circulation_costs DROP COLUMN commodity_supply_id;
