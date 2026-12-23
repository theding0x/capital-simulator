-- +goose Up
-- Vol. III Ch. 14 (issue #621): the forces now act on c, v and s cumulatively,
-- so the rate falls by a smaller proportion than the bare law's. The old uplift
-- was the same share of p' in every period and left the relative fall as it was.
--
-- n periods after the first (n at most 10), with the forces' calibration in
-- basis points per period (tendency.combinedAction):
--     c* = c(1 - n·dc)        dc: cheaper_constant_capital 300, foreign_trade 200
--     v* = v(1 - n·dw)        dw: depressed_wages 200
--     s* = s(1 + n·ds) + v·n·dw   ds: intensified_exploitation 200, relative_overpopulation 100
--     p' = s*/(c* + v*), rounded half-up
--
-- Seeded scenario, all five forces, v = 100, s = 100:
--   n=0: 100/150 = 6667   n=1: 105/193 = 5440   n=2: 110/276 = 3986
--   n=3: 115/349 = 3295   n=4: 120/412 = 2913
-- From 6667 it falls 56%; the base, 6667 to 2000, falls 70%.
UPDATE counteracting_scenarios
    SET initial_profit_rate = 6667, final_profit_rate = 2913, modified_rates_json = '[6667,5440,3986,3295,2913]'
    WHERE id = '5eed000000000000001407';

-- User-created rows, recomputed by the same rule from their own stored forces and
-- base trajectory. A stored scenario whose composition rises too little for its
-- forces may now end above its starting rate; the service would refuse to create
-- it today, and the panel says so when it shows one.
SET SESSION group_concat_max_len = 1000000;

UPDATE counteracting_scenarios cs
JOIN (
    SELECT x.id,
           CONCAT('[', GROUP_CONCAT(
               CASE WHEN x.capital <= 0 THEN 0
                    ELSE (2 * 10000 * x.surplus + x.capital) DIV (2 * x.capital) END
               ORDER BY x.period SEPARATOR ','), ']') AS rates
    FROM (
        SELECT f.id, p.period,
               p.s * (10000 + LEAST(p.period - 1, 10) * f.ds) + p.v * LEAST(p.period - 1, 10) * f.dw AS surplus,
               p.c * (10000 - LEAST(p.period - 1, 10) * f.dc) + p.v * (10000 - LEAST(p.period - 1, 10) * f.dw) AS capital
        FROM (
            SELECT id,
                   IF(JSON_SEARCH(forces_json, 'one', 'cheaper_constant_capital', NULL, '$[*].kind') IS NULL, 0, 300)
                     + IF(JSON_SEARCH(forces_json, 'one', 'foreign_trade', NULL, '$[*].kind') IS NULL, 0, 200) AS dc,
                   IF(JSON_SEARCH(forces_json, 'one', 'depressed_wages', NULL, '$[*].kind') IS NULL, 0, 200) AS dw,
                   IF(JSON_SEARCH(forces_json, 'one', 'intensified_exploitation', NULL, '$[*].kind') IS NULL, 0, 200)
                     + IF(JSON_SEARCH(forces_json, 'one', 'relative_overpopulation', NULL, '$[*].kind') IS NULL, 0, 100) AS ds
            FROM counteracting_scenarios
        ) f
        JOIN counteracting_scenarios src ON src.id = f.id
        JOIN JSON_TABLE(src.base_trajectory_json, '$.periods[*]' COLUMNS (
            period FOR ORDINALITY,
            c DECIMAL(40,0) PATH '$.constant_capital',
            v DECIMAL(40,0) PATH '$.variable_capital',
            s DECIMAL(40,0) PATH '$.surplus_value'
        )) p
    ) x
    GROUP BY x.id
) r ON r.id = cs.id
SET cs.modified_rates_json = r.rates,
    cs.initial_profit_rate = CAST(JSON_EXTRACT(r.rates, '$[0]') AS SIGNED),
    cs.final_profit_rate   = CAST(JSON_EXTRACT(r.rates, '$[last]') AS SIGNED)
WHERE cs.id <> '5eed000000000000001407';

SET SESSION group_concat_max_len = DEFAULT;

-- +goose Down
UPDATE counteracting_scenarios
    SET initial_profit_rate = 8865, final_profit_rate = 2660, modified_rates_json = '[8865,6650,4431,3325,2660]'
    WHERE id = '5eed000000000000001407';

-- The old rule: base p' plus s·k DIV (c + v) for every listed force.
SET SESSION group_concat_max_len = 1000000;

UPDATE counteracting_scenarios cs
JOIN (
    SELECT x.id, CONCAT('[', GROUP_CONCAT(x.rate ORDER BY x.period SEPARATOR ','), ']') AS rates
    FROM (
        SELECT src.id, p.period,
               COALESCE(MAX((p.s * 10000 + (p.c + p.v) DIV 2) DIV NULLIF(p.c + p.v, 0))
                   + SUM(p.s * (CASE k.kind
                         WHEN 'intensified_exploitation' THEN 500
                         WHEN 'depressed_wages' THEN 500
                         WHEN 'cheaper_constant_capital' THEN 1000
                         WHEN 'foreign_trade' THEN 1000
                         WHEN 'relative_overpopulation' THEN 300
                         ELSE 0 END) DIV NULLIF(p.c + p.v, 0)), 0) AS rate
        FROM counteracting_scenarios src
        JOIN JSON_TABLE(src.base_trajectory_json, '$.periods[*]' COLUMNS (
            period FOR ORDINALITY,
            c DECIMAL(40,0) PATH '$.constant_capital',
            v DECIMAL(40,0) PATH '$.variable_capital',
            s DECIMAL(40,0) PATH '$.surplus_value'
        )) p
        JOIN JSON_TABLE(src.forces_json, '$[*]' COLUMNS (kind VARCHAR(40) PATH '$.kind')) k
        GROUP BY src.id, p.period
    ) x
    GROUP BY x.id
) r ON r.id = cs.id
SET cs.modified_rates_json = r.rates,
    cs.initial_profit_rate = CAST(JSON_EXTRACT(r.rates, '$[0]') AS SIGNED),
    cs.final_profit_rate   = CAST(JSON_EXTRACT(r.rates, '$[last]') AS SIGNED)
WHERE cs.id <> '5eed000000000000001407';

SET SESSION group_concat_max_len = DEFAULT;
