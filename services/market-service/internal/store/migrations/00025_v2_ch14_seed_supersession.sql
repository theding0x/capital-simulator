-- +goose Up

-- #526 (R-f03bc3): carry the seeded improvements (00008) into the seeded
-- relations, as ApplyCirculationSpeedImprovement now does for new ones.
-- The 1870 telegraph (1408, 58 -> 1 min/km) closes the 1845 London–Bombay
-- rate (1404); 1405 is already its replacement. The 1876 telephone (1409,
-- 3 -> 0 min/km) closes the 1840 London–Manchester rate (1403) and gets a
-- replacement row (1418). The figures stay illustrative, as in 00008.
UPDATE distance_lag_relations
    SET superseded_at = '1870-01-01 00:00:00.000000'
    WHERE id = '5eed000000000000001404'
      AND lag_minutes_per_km = 58 AND superseded_at IS NULL;

UPDATE distance_lag_relations
    SET superseded_at = '1876-01-01 00:00:00.000000'
    WHERE id = '5eed000000000000001403'
      AND lag_minutes_per_km = 3 AND superseded_at IS NULL;

INSERT INTO distance_lag_relations
    (id, market_id, distance_meters, lag_minutes_per_km, created_at)
SELECT '5eed000000000000001418', 'london-manchester', 320000, 0, '1876-01-01 00:00:00.000000'
FROM DUAL
WHERE EXISTS (SELECT 1 FROM distance_lag_relations
              WHERE id = '5eed000000000000001403'
                AND superseded_at = '1876-01-01 00:00:00.000000');

-- +goose Down

-- Only undo what 00025 did, and only while no later improvement has moved
-- the market on: 1418 is removed while it is still the open Manchester
-- rate; 1403 is reopened only if no Manchester rate is then open; 1404 only
-- if 1405 is still the sole open Bombay rate. Otherwise the rows are left,
-- so a rollback cannot leave two open rates at different levels.
DELETE FROM distance_lag_relations
    WHERE id = '5eed000000000000001418' AND superseded_at IS NULL;

UPDATE distance_lag_relations
    SET superseded_at = NULL
    WHERE id = '5eed000000000000001403'
      AND superseded_at = '1876-01-01 00:00:00.000000'
      AND NOT EXISTS (SELECT 1 FROM (SELECT id FROM distance_lag_relations
                                     WHERE market_id = 'london-manchester'
                                       AND superseded_at IS NULL) AS open_rows);

UPDATE distance_lag_relations
    SET superseded_at = NULL
    WHERE id = '5eed000000000000001404'
      AND superseded_at = '1870-01-01 00:00:00.000000'
      AND NOT EXISTS (SELECT 1 FROM (SELECT id FROM distance_lag_relations
                                     WHERE market_id = 'london-bombay'
                                       AND superseded_at IS NULL
                                       AND id <> '5eed000000000000001405') AS open_rows)
      AND EXISTS (SELECT 1 FROM (SELECT id FROM distance_lag_relations
                                 WHERE id = '5eed000000000000001405'
                                   AND superseded_at IS NULL) AS seeded_open);
