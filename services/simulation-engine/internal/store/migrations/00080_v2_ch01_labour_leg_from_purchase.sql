-- #526, R-60a603: the labour leg of M—C can be sourced from agent-service's
-- purchase of labour-power. labour_power_purchase_id names it (NULL for a
-- leg the caller stated, and for every existing row); labour_variable_minutes
-- is the v it advanced, in labour-time (0 when not sourced). The unique index
-- spends one purchase on one circuit only; NULLs do not collide.

-- +goose Up
ALTER TABLE money_circuits
    ADD COLUMN labour_power_purchase_id VARCHAR(24) NULL AFTER labour_power_hours,
    ADD COLUMN labour_variable_minutes  BIGINT      NOT NULL DEFAULT 0 AFTER labour_power_purchase_id,
    ADD UNIQUE INDEX uq_money_circuits_labour_power_purchase (labour_power_purchase_id);

-- +goose Down
ALTER TABLE money_circuits
    DROP INDEX uq_money_circuits_labour_power_purchase,
    DROP COLUMN labour_variable_minutes,
    DROP COLUMN labour_power_purchase_id;
