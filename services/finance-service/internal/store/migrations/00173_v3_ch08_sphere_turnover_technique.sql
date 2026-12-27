-- +goose Up
-- Vol. III Ch. 8 (#611): the chapter's second source of unequal rates, the
-- period of turnover, and the technical composition behind a sphere's c and v.
-- turnovers_tenths is turnovers a year in tenths (10 = once). workers = 0 means
-- no technical composition was recorded. Every column has a default, so a
-- revision that does not know them can still insert.
ALTER TABLE production_spheres
    ADD COLUMN turnovers_tenths    BIGINT NOT NULL DEFAULT 10,
    ADD COLUMN means_of_production BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN workers             BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN mp_unit_value       BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN wage                BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE production_spheres
    DROP COLUMN wage,
    DROP COLUMN mp_unit_value,
    DROP COLUMN workers,
    DROP COLUMN means_of_production,
    DROP COLUMN turnovers_tenths;
