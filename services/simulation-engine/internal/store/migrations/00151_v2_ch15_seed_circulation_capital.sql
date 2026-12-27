-- +goose Up
-- Vol. II Ch. 15 seed: Marx's own schedules at 100 pounds a week (pence at 100
-- to the pound). A week is 10,080 minutes; the sections reckon a year of 51
-- weeks. Where the chapter gives no wage share the variable column is zero.
INSERT INTO circulation_capitals
    (id, label, weekly_outlay_pence, weekly_variable_pence,
     working_period_minutes, circulation_period_minutes, year_minutes, created_at)
VALUES
    ('5eed000000000000001521', 'Opening case: 9 weeks working, 3 circulating', 10000, 0,
     90720, 30240, 514080, '1871-01-01 00:00:01.000000'),
    ('5eed000000000000001522', '§I: working period equal to circulation', 10000, 0,
     45360, 45360, 514080, '1871-01-01 00:00:02.000000'),
    ('5eed000000000000001523', '§II: working period greater (6 + 3)', 10000, 3333,
     60480, 30240, 514080, '1871-01-01 00:00:03.000000'),
    ('5eed000000000000001524', '§III: circulation a multiple (3 + 6)', 10000, 0,
     30240, 60480, 514080, '1871-01-01 00:00:04.000000'),
    ('5eed000000000000001525', '§III: circulation not a multiple (4 + 5)', 10000, 0,
     40320, 50400, 514080, '1871-01-01 00:00:05.000000');

-- +goose Down
DELETE FROM circulation_capitals WHERE id IN (
    '5eed000000000000001521', '5eed000000000000001522', '5eed000000000000001523',
    '5eed000000000000001524', '5eed000000000000001525');
