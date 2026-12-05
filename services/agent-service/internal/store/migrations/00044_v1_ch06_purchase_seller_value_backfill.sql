-- +goose Up
-- #526 (R-842658): purchases made before 00042 had no recorded seller value.
-- Their seller's current value is the best record there is (no endpoint
-- changes a worker's value), so it is backfilled; the seeded purchase of
-- Mary's labour-power at 360 minutes becomes an exchange at value.
UPDATE labour_power_purchases p
    JOIN labour_workers w ON w.id = p.seller_id
    SET p.seller_value_minutes = w.labour_power_value_minutes
    WHERE p.seller_value_minutes = 0;

-- +goose Down
-- Not reverted row by row: a backfilled value cannot be told from one recorded
-- at sale. The column, and with it every value, goes in 00042's Down.
