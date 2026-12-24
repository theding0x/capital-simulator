-- +goose Up
-- Vol. II Chs. 12/16: the working period a variable capital was advanced for (#598).
CREATE TABLE working_period_advances (
    id                          VARCHAR(24) NOT NULL,
    variable_capital_advance_id VARCHAR(24) NOT NULL,
    working_period_id           VARCHAR(24) NOT NULL,
    advance_multiplier          BIGINT      NOT NULL,
    created_at                  DATETIME(6) NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_wpa_advance (variable_capital_advance_id),
    KEY idx_wpa_period (working_period_id)
);

-- +goose Down
DROP TABLE working_period_advances;
