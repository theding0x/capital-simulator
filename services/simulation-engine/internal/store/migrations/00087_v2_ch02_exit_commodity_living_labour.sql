-- +goose Up
-- Vol. II Ch. 2 (#581, R-6d54cd): C' records the living labour performed in
-- its circuit's P, so its surplus-value is the value that labour added less v
-- rather than a figure the caller states. Rows recorded before this migration
-- keep 0: they were checked under the earlier rule and are not re-checked.
ALTER TABLE productive_circuit_commodities
    ADD COLUMN living_labour_minutes BIGINT NOT NULL DEFAULT 0 AFTER value_surplus;

-- +goose Down
ALTER TABLE productive_circuit_commodities DROP COLUMN living_labour_minutes;
