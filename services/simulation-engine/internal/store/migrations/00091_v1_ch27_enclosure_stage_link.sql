-- +goose Up
-- R-f5a6f0 / R-50f24d (#582): Ch. 27 enclosure events were unlinked to the
-- Ch. 26 historical stage and never recorded how many of the displaced became
-- free wage-labourers. Add the optional stage link and new_proletarians
-- (default 0 = none recorded), and link the Sutherland clearances (Ch. 27
-- l.47: about 15,000 inhabitants driven out, 794,000 acres, 1814-1820) to the
-- England stage, counting them all as proletarians (the spec fixture).
ALTER TABLE enclosure_events
    ADD COLUMN historical_stage_id CHAR(24) NULL,
    ADD COLUMN new_proletarians BIGINT NOT NULL DEFAULT 0,
    ADD KEY idx_enclosure_events_stage (historical_stage_id);

UPDATE enclosure_events
   SET historical_stage_id = '5eed000000000000002601',
       new_proletarians = 15000
 WHERE id = '5eed000000000000002703';

-- +goose Down
ALTER TABLE enclosure_events
    DROP KEY idx_enclosure_events_stage,
    DROP COLUMN new_proletarians,
    DROP COLUMN historical_stage_id;
