-- +goose Up
-- #526 (R-842658): a worker's value of labour-power is derived from their
-- subsistence basket when they have one (Ch. 6 §5), so the basket is stored
-- with the worker. NULL for workers recorded before this column.
ALTER TABLE labour_workers ADD COLUMN subsistence_basket_json JSON NULL;

-- +goose Down
ALTER TABLE labour_workers DROP COLUMN subsistence_basket_json;
