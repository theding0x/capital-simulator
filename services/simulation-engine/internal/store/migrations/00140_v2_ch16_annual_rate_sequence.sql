-- Vol. II Ch. 16: record the order in which annual rates were entered, so that
-- "the rate last recorded for an advance" (the correction of an earlier one)
-- means the same in MySQL as in the memory store. Ids are random hex.

-- +goose Up
ALTER TABLE annual_surplus_rates
    ADD COLUMN recorded_seq BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    ADD UNIQUE KEY uq_annual_surplus_rates_seq (recorded_seq);

-- +goose Down
ALTER TABLE annual_surplus_rates DROP COLUMN recorded_seq;
