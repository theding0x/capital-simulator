-- +goose Up
-- Vol. II Ch. 4: a supply-demand record is taken from a productive circuit over
-- a number of its turnovers, so that the excess is that circuit's surplus-value.
-- Older rows state their own magnitudes and keep an empty circuit.
ALTER TABLE supply_demand_imbalances
    ADD COLUMN productive_circuit_id VARCHAR(24) NOT NULL DEFAULT '',
    ADD COLUMN turnovers             BIGINT      NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE supply_demand_imbalances
    DROP COLUMN productive_circuit_id,
    DROP COLUMN turnovers;
