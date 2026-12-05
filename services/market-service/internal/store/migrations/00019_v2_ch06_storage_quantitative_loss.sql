-- +goose Up
-- #526 (R-5a7842). Vol. II Ch. 6 §II(b): "The costs of supply formation
-- consist: 1) of a quantitative diminution of the mass of the products (for
-- instance in the case of a flour supply) …". The first of Marx's three.
ALTER TABLE storage_costs ADD COLUMN quantitative_loss_pence BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE storage_costs DROP COLUMN quantitative_loss_pence;
