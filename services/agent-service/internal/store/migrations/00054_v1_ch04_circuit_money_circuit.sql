-- +goose Up
-- #601 (R-ea04d6). A capital circuit may take its M and M′ from a completed
-- money circuit; keep which one, and let each be recorded once.
ALTER TABLE capital_circuits
    ADD COLUMN money_circuit_id VARCHAR(24) NULL,
    ADD UNIQUE KEY uq_capital_circuits_money_circuit (money_circuit_id);

-- +goose Down
ALTER TABLE capital_circuits
    DROP KEY uq_capital_circuits_money_circuit,
    DROP COLUMN money_circuit_id;
