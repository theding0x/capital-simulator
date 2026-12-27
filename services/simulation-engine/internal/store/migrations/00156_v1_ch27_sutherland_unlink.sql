-- +goose Up
-- Ch. 27: the Sutherland clearances (Scottish Highlands, 1814-1820) lie outside
-- the England 15th-18th c. stage, so the event is unlinked from it. The text
-- says the expelled were assigned sea-shore plots and tried to live by fishing;
-- it gives no number who became wage-labourers, so new_proletarians is
-- unrecorded (0).
UPDATE enclosure_events
   SET historical_stage_id = NULL,
       new_proletarians = 0
 WHERE id = '5eed000000000000002703';

-- +goose Down
UPDATE enclosure_events
   SET historical_stage_id = '5eed000000000000002601',
       new_proletarians = 15000
 WHERE id = '5eed000000000000002703';
