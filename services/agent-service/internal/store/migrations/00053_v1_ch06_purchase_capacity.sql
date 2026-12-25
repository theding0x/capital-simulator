-- +goose Up
-- #601 (R-0905ef). A purchase of labour-power records the daily labour-time of
-- the labour-power bought, so the hours that fix s in P follow from the
-- purchase. Older rows take the seller's capacity, which has not changed since
-- (there is no endpoint that changes it).
ALTER TABLE labour_power_purchases ADD COLUMN capacity_minutes_per_day BIGINT NOT NULL DEFAULT 0;
UPDATE labour_power_purchases p
    JOIN labour_workers w ON w.id = p.seller_id
    SET p.capacity_minutes_per_day = w.capacity_minutes_per_day
    WHERE p.capacity_minutes_per_day = 0;

-- +goose Down
ALTER TABLE labour_power_purchases DROP COLUMN capacity_minutes_per_day;
