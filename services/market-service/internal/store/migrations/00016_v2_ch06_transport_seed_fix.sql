-- +goose Up

-- #526 (R-fdde40): correct the §III Birmingham glass seed.
-- 1. 10s per ton over 50 miles = 120d / 50 = 2.4d = 240 centipence per
--    ton-mile (00006 stored 24 whole pence, ten times the text; 00015
--    converted it to 2400).
-- 2. Marx's figure holds "within 50 miles of Birmingham"; London is about
--    110 miles away, so the 50-mile legs end at the radius, not in London.
-- 3. The modern 3× is the railway's breakage-risk charge, one of the
--    "routine pretexts for fraudulent charges", not value added: the modern
--    leg adds the same 120d (10s) as the historic one.
UPDATE transport_tariffs SET base_centipence_per_ton_mile = 240
    WHERE id IN ('5eed000000000000060801', '5eed000000000000060901');

UPDATE transport_legs SET destination_id = 'within-50-miles'
    WHERE id IN ('5eed000000000000060a01', '5eed000000000000060b01');

UPDATE transport_legs SET labour_cost_pence = 100, means_of_transport_pence = 20
    WHERE id = '5eed000000000000060b01';

-- +goose Down

UPDATE transport_legs SET labour_cost_pence = 300, means_of_transport_pence = 60
    WHERE id = '5eed000000000000060b01';

UPDATE transport_legs SET destination_id = 'london'
    WHERE id IN ('5eed000000000000060a01', '5eed000000000000060b01');

UPDATE transport_tariffs SET base_centipence_per_ton_mile = 2400
    WHERE id IN ('5eed000000000000060801', '5eed000000000000060901');
