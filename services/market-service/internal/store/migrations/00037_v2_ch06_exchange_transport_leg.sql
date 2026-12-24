-- +goose Up
-- An exchange may sell the consignment a transport leg carried (Vol. II Ch. 6
-- §III, #597). NULL for goods sold where they were made; a leg is sold once.
ALTER TABLE exchanges
    ADD COLUMN giver_transport_leg_id VARCHAR(32) NULL,
    ADD UNIQUE KEY uq_exchanges_giver_transport_leg (giver_transport_leg_id);

-- +goose Down
ALTER TABLE exchanges
    DROP KEY uq_exchanges_giver_transport_leg,
    DROP COLUMN giver_transport_leg_id;
