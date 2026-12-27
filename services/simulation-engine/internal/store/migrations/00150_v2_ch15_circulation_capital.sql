-- +goose Up
-- Vol. II Ch. 15 §§I-IV: the additional capital for the time of circulation and
-- the capital periodically set free. Only the inputs are stored; the schedules
-- are derived.
CREATE TABLE circulation_capitals (
    id                         CHAR(24)     NOT NULL,
    label                      VARCHAR(160) NOT NULL DEFAULT '',
    weekly_outlay_pence        BIGINT       NOT NULL,
    weekly_variable_pence      BIGINT       NOT NULL DEFAULT 0,
    working_period_minutes     BIGINT       NOT NULL,
    circulation_period_minutes BIGINT       NOT NULL,
    year_minutes               BIGINT       NOT NULL,
    created_at                 DATETIME(6)  NOT NULL,
    PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- +goose Down
DROP TABLE IF EXISTS circulation_capitals;
