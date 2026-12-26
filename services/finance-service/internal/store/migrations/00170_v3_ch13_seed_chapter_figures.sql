-- +goose Up
-- Ch. 13: the rate-mass seeds take the chapter's own figures (#611 R-3443dd).
--   1302: "A capital of 1,000,000 at 40% produces 400,000, and a capital of
--         5,000,000 at 8% likewise produces 400,000."
--   1303: 1,000,000 at 40% against 2,200,000 at 20%: 400,000 → 440,000.
--   1304: I. 4c + 2v + 2s; II. 15c + 3v + 3s, in millions: the rate falls from
--         33⅓% to 16⅔% while the mass rises by one-half.
UPDATE rate_mass_contradictions
    SET old_rate = 4000, new_c = 5000000, new_rate = 800, old_mass = 400000, new_mass = 400000, mass_change = 0
    WHERE id = '5eed000000000000001302' AND old_rate = 2000 AND new_c = 2000000;
UPDATE rate_mass_contradictions
    SET old_rate = 4000, new_c = 2200000, new_rate = 2000, old_mass = 400000, new_mass = 440000, mass_change = 40000
    WHERE id = '5eed000000000000001303' AND old_rate = 2000 AND new_c = 3000000;
INSERT INTO composition_trajectories
    (id, label, surplus_value_rate, periods_json, created_at)
VALUES
    ('5eed000000000000001304', 'Ch. 13: 4c+2v becomes 15c+3v', 10000,
     '[{"constant_capital":4000000,"variable_capital":2000000,"surplus_value":2000000,"profit_rate":3333},{"constant_capital":15000000,"variable_capital":3000000,"surplus_value":3000000,"profit_rate":1667}]',
     '2026-05-01 00:00:00.000000');

-- +goose Down
DELETE FROM composition_trajectories WHERE id = '5eed000000000000001304';
UPDATE rate_mass_contradictions
    SET old_rate = 2000, new_c = 3000000, new_rate = 1000, old_mass = 200000, new_mass = 300000, mass_change = 100000
    WHERE id = '5eed000000000000001303' AND old_rate = 4000 AND new_c = 2200000;
UPDATE rate_mass_contradictions
    SET old_rate = 2000, new_c = 2000000, new_rate = 1000, old_mass = 200000, new_mass = 200000, mass_change = 0
    WHERE id = '5eed000000000000001302' AND old_rate = 4000 AND new_c = 5000000;
