-- +goose Up
-- Vol. III Ch. 15 (#611): a crisis may be derived from over-production or
-- over-accumulation figures. crisis_signal is empty where the writedown was
-- stated. Every column has a default, so a revision that does not know them can
-- still insert.
ALTER TABLE crises
    ADD COLUMN crisis_signal    VARCHAR(40) NOT NULL DEFAULT '',
    ADD COLUMN unrealised_value BIGINT      NOT NULL DEFAULT 0,
    ADD COLUMN excess_capital   BIGINT      NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE crises
    DROP COLUMN excess_capital,
    DROP COLUMN unrealised_value,
    DROP COLUMN crisis_signal;
