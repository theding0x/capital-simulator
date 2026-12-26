-- +goose Up
-- Vol. II Ch. 8 — a material that gives up its value piecemeal, as the
-- instruments of labour do, is fixed capital (soil improvements; Ch. 11 names
-- manure).
ALTER TABLE capital_components ADD COLUMN transfers_value_piecemeal BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE capital_components DROP COLUMN transfers_value_piecemeal;
