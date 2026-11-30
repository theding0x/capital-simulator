-- +goose Up

-- #524: a SellingPhase must know which commodity it sells and the value of
-- that commodity-capital, so the Perishability window can bound it and a
-- spoiled close can record the whole C′ as lost.
ALTER TABLE selling_phases
    ADD COLUMN commodity_id          VARCHAR(24) NOT NULL DEFAULT '' AFTER commodity_circuit_id,
    ADD COLUMN commodity_value_pence BIGINT      NOT NULL DEFAULT 0  AFTER commodity_id;

-- §: "The limit of the circulation time of a commodity-capital imposed by the
-- spoiling of the body of the commodity is the absolute limit of this part of
-- the time of circulation."
CREATE TABLE value_losses (
    id                     VARCHAR(24) NOT NULL PRIMARY KEY,
    selling_phase_id       VARCHAR(24) NOT NULL,
    turnover_time_id       VARCHAR(24) NOT NULL,
    industrial_capital_id  VARCHAR(24) NOT NULL,
    commodity_id           VARCHAR(24) NOT NULL DEFAULT '',
    value_lost_pence       BIGINT      NOT NULL,
    surplus_realised_pence BIGINT      NOT NULL DEFAULT 0,
    elapsed_nanos          BIGINT      NOT NULL,
    window_nanos           BIGINT      NOT NULL,
    forced                 TINYINT(1)  NOT NULL,
    recorded_at            DATETIME(6) NOT NULL,
    UNIQUE KEY uq_vl_selling_phase (selling_phase_id),
    INDEX idx_vl_turnover (turnover_time_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- +goose Down

DROP TABLE IF EXISTS value_losses;
ALTER TABLE selling_phases
    DROP COLUMN commodity_value_pence,
    DROP COLUMN commodity_id;
