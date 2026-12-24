-- +goose Up
-- #597 (R-b4b7cf): an exchange stays unsettled until agent-service has closed
-- both owners' circuit legs, so that a failed notification is sent again
-- rather than lost. Exchanges recorded before this column existed are taken as
-- settled: their legs were posted under ids that a resend would not match.
ALTER TABLE exchanges
    ADD COLUMN settled_at DATETIME(6) NULL,
    ADD COLUMN settle_attempts INT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE exchanges DROP COLUMN settled_at, DROP COLUMN settle_attempts;
