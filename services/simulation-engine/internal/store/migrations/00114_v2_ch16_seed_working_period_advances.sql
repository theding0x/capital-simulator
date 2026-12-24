-- +goose Up
-- The Spinning Mill's week of seven working days and the Locomotive Works' twelve
-- weeks (84 days), each linked to the Ch. 12 period it was seeded with.
INSERT INTO working_period_advances
    (id, variable_capital_advance_id, working_period_id, advance_multiplier, created_at)
VALUES
    ('5eed0000000000001620', '5eed0000000000001603', '5eed000000000000001201', 7,  '1871-01-01 00:00:00.000000'),
    ('5eed0000000000001621', '5eed0000000000001605', '5eed000000000000001202', 84, '1871-01-01 00:00:00.000000');

-- +goose Down
DELETE FROM working_period_advances WHERE id IN ('5eed0000000000001620', '5eed0000000000001621');
