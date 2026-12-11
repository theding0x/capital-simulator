-- +goose Up
-- Vol. II Ch. 3 — material adequacy of accumulation (#559, R-39f5a6).
-- Each MP source records the value of the material elements of additional
-- productive capital it furnishes the circuit: "reproduction on an extended
-- scale … can take place only when the part of the surplus-product to be
-- capitalised already contains the material elements of the additional
-- productive capital". Existing rows furnish none.
ALTER TABLE mp_sources
    ADD COLUMN additional_means_pence BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE mp_sources
    DROP COLUMN additional_means_pence;
