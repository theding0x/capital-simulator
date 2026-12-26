-- +goose Up
-- Vol. II Ch. 17: restate the seed in Marx's figures (#611, R-64725b). The text
-- reckons with a capital of 5,000 pounds (4,000 in means of production, 1,000
-- in labour-power) and 1,000 pounds of surplus-value, which the capitalists
-- themselves realise by spending money on their own consumption. At 240 pence
-- to the pound. The 50,000,000 pence and the 80/19/1 split of 00053 are in
-- neither the text nor the spec.
UPDATE surplus_circulations
    SET total_surplus_pence = 240000, realised_surplus_pence = 240000
    WHERE id = '5eed0000000000001701'
      AND total_surplus_pence = 50000000 AND realised_surplus_pence = 50000000
      AND unrealised_surplus_pence = 0;

UPDATE realisation_source_entries
    SET pence = 240000
    WHERE surplus_circulation_id = '5eed0000000000001701'
      AND source = 'capitalist_consumption' AND pence = 40000000;

DELETE FROM realisation_source_entries
    WHERE surplus_circulation_id = '5eed0000000000001701'
      AND ((source = 'capitalised_surplus' AND pence = 9500000)
        OR (source = 'gold_production' AND pence = 500000));

UPDATE social_capital_aggregates
    SET total_advanced_pence = 1200000, total_annual_output_pence = 1440000,
        total_annual_surplus_pence = 240000
    WHERE period = '1871' AND total_advanced_pence = 500000000
      AND total_annual_output_pence = 550000000 AND total_annual_surplus_pence = 50000000;

-- +goose Down
UPDATE social_capital_aggregates
    SET total_advanced_pence = 500000000, total_annual_output_pence = 550000000,
        total_annual_surplus_pence = 50000000
    WHERE period = '1871' AND total_advanced_pence = 1200000
      AND total_annual_output_pence = 1440000 AND total_annual_surplus_pence = 240000;

INSERT INTO realisation_source_entries
    (surplus_circulation_id, source, pence, deferred_realisation_pence)
SELECT id, 'capitalised_surplus', 9500000, 0 FROM surplus_circulations
    WHERE id = '5eed0000000000001701' AND total_surplus_pence = 240000;

INSERT INTO realisation_source_entries
    (surplus_circulation_id, source, pence, deferred_realisation_pence)
SELECT id, 'gold_production', 500000, 0 FROM surplus_circulations
    WHERE id = '5eed0000000000001701' AND total_surplus_pence = 240000;

UPDATE realisation_source_entries
    SET pence = 40000000
    WHERE surplus_circulation_id = '5eed0000000000001701'
      AND source = 'capitalist_consumption' AND pence = 240000;

UPDATE surplus_circulations
    SET total_surplus_pence = 50000000, realised_surplus_pence = 50000000
    WHERE id = '5eed0000000000001701'
      AND total_surplus_pence = 240000 AND realised_surplus_pence = 240000;
