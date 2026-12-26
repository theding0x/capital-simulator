-- +goose Up
-- #611 R-b96cb1: the growth of the labouring population as a share of the growth
-- of capital. 10000 keeps the earlier behaviour (as fast as capital).
ALTER TABLE general_law_scenarios
    ADD COLUMN supply_growth_bp BIGINT NOT NULL DEFAULT 10000;

-- +goose Down
ALTER TABLE general_law_scenarios DROP COLUMN supply_growth_bp;
