-- +goose Up
-- #597 (R-0016fd): the value transport adds enters the transported product. A
-- leg records the value of what it carries at the place of origin, so that
-- its value at destination is that plus the value added. 0 means unknown.
ALTER TABLE transport_legs ADD COLUMN origin_value_pence BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE transport_legs DROP COLUMN origin_value_pence;
