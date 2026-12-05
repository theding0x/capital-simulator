-- +goose Up
-- #526 (R-b33d3b). Vol. II Ch. 6 §II: costs of storage "differ from those
-- mentioned under I by the fact that they enter to a certain extent into the
-- value of the commodities, i.e., they increase the prices of commodities".
-- Storage costs recorded before 00021 name no supply, so they take the normal
-- case, price_adding; only a cost on a stagnant supply is a realisation_loss.
UPDATE circulation_costs SET nature = 'price_adding'
    WHERE kind IN ('supply_formation', 'commodity_supply')
      AND commodity_supply_id = ''
      AND nature = 'value_preserving';

-- +goose Down
-- Before this change every storage cost was value_preserving. Lossy: a
-- realisation_loss recorded on a stagnant supply after Up also returns to
-- value_preserving, since the old code knows only that nature.
UPDATE circulation_costs SET nature = 'value_preserving'
    WHERE kind IN ('supply_formation', 'commodity_supply')
      AND nature IN ('price_adding', 'realisation_loss');
