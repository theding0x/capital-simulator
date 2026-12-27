-- +goose Up
-- Vol. III Ch. 8 exemplars (#611).
--   0805, 0806: "let the £100 of variable capital set in motion £200 of
--   constant capital in A, and £400 in B", s' = 100%: the same technique (200
--   units of means of production, 100 labourers at £1) with dearer means of
--   production in B, p' = 33 1/3% and 20%.
--   0807, 0808: Engels's note, 90c+10v turned over twice a year and 80c+20v
--   once, both 20% annually.
-- labour_power_index = (v+s)*2400*100/C, half-up.
INSERT INTO production_spheres
    (id, name, c, v, s_rate, constant_capital, surplus_value, individual_profit_rate, variable_percent, labour_power_index, created_at,
     turnovers_tenths, means_of_production, workers, mp_unit_value, wage)
VALUES
    ('5eed000000000000000805', 'Same technique, A (200c+100v)', 300, 100, 10000, 200, 100, 3333, 33, 160000, '2026-05-01 00:00:00.000000', 10, 200, 100, 1, 1),
    ('5eed000000000000000806', 'Same technique, dearer Mp, B (400c+100v)', 500, 100, 10000, 400, 100, 2000, 20, 96000, '2026-05-01 00:00:00.000000', 10, 200, 100, 2, 1),
    ('5eed000000000000000807', 'Engels A (90c+10v), turned over twice', 100, 10, 10000, 90, 10, 1000, 10, 48000, '2026-05-01 00:00:00.000000', 20, 0, 0, 0, 0),
    ('5eed000000000000000808', 'Engels B (80c+20v), turned over once', 100, 20, 10000, 80, 20, 2000, 20, 96000, '2026-05-01 00:00:00.000000', 10, 0, 0, 0, 0);

-- +goose Down
DELETE FROM production_spheres WHERE id IN (
    '5eed000000000000000805',
    '5eed000000000000000806',
    '5eed000000000000000807',
    '5eed000000000000000808'
);
