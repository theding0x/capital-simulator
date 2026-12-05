-- +goose Up

-- #526 (R-ee9ff6): Ch. 14's distance is transit time, not communication lag:
-- "During the entire trip to the market, capital finds itself fettered in the
-- state of commodity-capital." Both phase details gain a transit sub-span.
ALTER TABLE selling_phase_details
    ADD COLUMN transit_minutes BIGINT NOT NULL DEFAULT 0 AFTER market_distance_meters;
ALTER TABLE buying_phase_details
    ADD COLUMN transit_minutes BIGINT NOT NULL DEFAULT 0 AFTER market_distance_meters;

-- +goose Down

ALTER TABLE buying_phase_details DROP COLUMN transit_minutes;
ALTER TABLE selling_phase_details DROP COLUMN transit_minutes;
