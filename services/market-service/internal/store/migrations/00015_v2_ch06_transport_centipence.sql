-- +goose Up

-- #526 (R-fdde40): Marx's Birmingham rate, "about 10 s. per ton, within 50
-- miles", is 2.4d per ton-mile, which a whole-pence column cannot carry. The
-- tariff moves to hundredths of a penny; existing rows convert exactly.
ALTER TABLE transport_tariffs
    ADD COLUMN base_centipence_per_ton_mile BIGINT NOT NULL DEFAULT 0 AFTER commodity_id;

UPDATE transport_tariffs SET base_centipence_per_ton_mile = base_pence_per_ton_mile * 100;

ALTER TABLE transport_tariffs
    DROP COLUMN base_pence_per_ton_mile,
    ALTER COLUMN base_centipence_per_ton_mile DROP DEFAULT;

-- +goose Down

ALTER TABLE transport_tariffs
    ADD COLUMN base_pence_per_ton_mile BIGINT NOT NULL DEFAULT 0 AFTER commodity_id;

-- Rounds half-up to whole pence; sub-penny rates lose their fraction.
UPDATE transport_tariffs SET base_pence_per_ton_mile = ROUND(base_centipence_per_ton_mile / 100);

ALTER TABLE transport_tariffs
    DROP COLUMN base_centipence_per_ton_mile,
    ALTER COLUMN base_pence_per_ton_mile DROP DEFAULT;
