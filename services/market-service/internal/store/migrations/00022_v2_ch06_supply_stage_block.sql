-- +goose Up
-- #526 (R-5a7842). An involuntary supply may name the Vol. II Ch. 4
-- StageBlock (simulation-engine) that holds its capital in commodity-form.
-- An opaque reference: no foreign key across services.
ALTER TABLE commodity_supplies ADD COLUMN stage_block_id VARCHAR(64) NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE commodity_supplies DROP COLUMN stage_block_id;
