-- +goose Up
-- Vol. II Ch. 5 / #564 — simulation-engine asks market-service, before it
-- records a realisation of C′, whether that C′ spoiled in circulation
-- (GET /v1/value-losses?commodity_circuit_id=). The lookup joins value_losses
-- to selling_phases by commodity circuit, so index it.
CREATE INDEX idx_sp_commodity_circuit ON selling_phases (commodity_circuit_id);

-- +goose Down
DROP INDEX idx_sp_commodity_circuit ON selling_phases;
