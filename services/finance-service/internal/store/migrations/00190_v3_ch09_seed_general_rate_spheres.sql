-- +goose Up
-- #630 (R-7458d8). The seeded general rate (22% = 110/500) was stored over an
-- empty list of spheres. These are the five spheres of Marx's first table, each
-- C = 100 with s' = 100%: v = 20, 30, 40, 15, 5.
UPDATE general_profit_rates
    SET spheres_json = '[{"id":"","name":"Sphere I (80c+20v)","c":100,"v":20,"s_rate":10000,"constant_capital":80,"surplus_value":20,"individual_profit_rate":2000,"variable_percent":20,"labour_power_index":96000,"turnovers_tenths":10,"annual_profit_rate":2000,"created_at":"2026-05-01T00:00:00Z"},{"id":"","name":"Sphere II (70c+30v)","c":100,"v":30,"s_rate":10000,"constant_capital":70,"surplus_value":30,"individual_profit_rate":3000,"variable_percent":30,"labour_power_index":144000,"turnovers_tenths":10,"annual_profit_rate":3000,"created_at":"2026-05-01T00:00:00Z"},{"id":"","name":"Sphere III (60c+40v)","c":100,"v":40,"s_rate":10000,"constant_capital":60,"surplus_value":40,"individual_profit_rate":4000,"variable_percent":40,"labour_power_index":192000,"turnovers_tenths":10,"annual_profit_rate":4000,"created_at":"2026-05-01T00:00:00Z"},{"id":"","name":"Sphere IV (85c+15v)","c":100,"v":15,"s_rate":10000,"constant_capital":85,"surplus_value":15,"individual_profit_rate":1500,"variable_percent":15,"labour_power_index":72000,"turnovers_tenths":10,"annual_profit_rate":1500,"created_at":"2026-05-01T00:00:00Z"},{"id":"","name":"Sphere V (95c+5v)","c":100,"v":5,"s_rate":10000,"constant_capital":95,"surplus_value":5,"individual_profit_rate":500,"variable_percent":5,"labour_power_index":24000,"turnovers_tenths":10,"annual_profit_rate":500,"created_at":"2026-05-01T00:00:00Z"}]'
    WHERE id = '5eed000000000000000901';

-- +goose Down
UPDATE general_profit_rates
    SET spheres_json = '[]'
    WHERE id = '5eed000000000000000901';
