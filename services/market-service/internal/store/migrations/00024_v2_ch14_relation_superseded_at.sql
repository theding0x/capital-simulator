-- +goose Up

-- #526 (R-f03bc3): a distance-lag rate holds from created_at until the
-- circulation-speed improvement that replaces it. The old row is kept for
-- backward queries and closed here; NULL means still in force.
ALTER TABLE distance_lag_relations ADD COLUMN superseded_at DATETIME(6) NULL;

-- +goose Down

ALTER TABLE distance_lag_relations DROP COLUMN superseded_at;
