-- +goose Up
-- #582 (R-ae33fb). Vol. III Ch. 47. The seed peasant row 4706 stored raw 6/2/1/3
-- in columns named *_bp, which are basis points of total income summing to
-- 10000. The split is rescaled (rent 2/6 = 3333, profit 1/6 = 1667, wages
-- 3/6 = 5000; the sum is 10000). Marx gives no peasant figures: the split is
-- ILLUSTRATIVE. The labour-rent row 4700 carried invented dates (Normandy,
-- 10th-13th century); Marx gives none, so the period says so.
UPDATE `small_peasant_productions`
    SET `total_income_bp` = 10000,
        `rent_component_bp` = 3333,
        `profit_component_bp` = 1667,
        `wages_component_bp` = 5000
    WHERE `id` = '5eed000000000000004706'
      AND `total_income_bp` = 6;

UPDATE `rent_historical_forms`
    SET `example_period` = 'feudal period (dates not given by Marx)'
    WHERE `id` = '5eed000000000000004700'
      AND `example_period` = '10th-13th century';

-- +goose Down
UPDATE `rent_historical_forms`
    SET `example_period` = '10th-13th century'
    WHERE `id` = '5eed000000000000004700'
      AND `example_period` = 'feudal period (dates not given by Marx)';

UPDATE `small_peasant_productions`
    SET `total_income_bp` = 6,
        `rent_component_bp` = 2,
        `profit_component_bp` = 1,
        `wages_component_bp` = 3
    WHERE `id` = '5eed000000000000004706'
      AND `total_income_bp` = 10000;
