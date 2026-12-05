-- +goose Up
-- #526 (R-5a7842). Vol. II Ch. 6 §II(b): "… 2) of a deterioration of
-- quality …". The second of Marx's three; the third, the materialised and
-- living labour of preservation, is the existing building, labour and
-- preservation-labour columns.
ALTER TABLE storage_costs ADD COLUMN qualitative_loss_pence BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE storage_costs DROP COLUMN qualitative_loss_pence;
