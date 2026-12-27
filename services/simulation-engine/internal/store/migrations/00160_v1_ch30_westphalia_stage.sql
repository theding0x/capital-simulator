-- +goose Up
-- Ch. 30 (#614, R-a7c66a): the Westphalian flax-spinners are Prussian peasants
-- "who at the time of Frederick II all span flax", not part of the English
-- stage. Move them to their own stage. Marx gives no magnitudes: the 2000
-- households, 48000d output, 1500 expropriated and capital formed are all
-- ILLUSTRATIVE.
INSERT INTO historical_stages (id, name, description, created_at) VALUES
    ('5eed000000000000003002',
     'Westphalia under Frederick II (illustrative magnitudes)',
     'A part of the flax-spinning peasants forcibly expropriated and the rest turned into day-labourers for large flax-spinning and weaving establishments (Ch. 30). Marx gives no figures; every magnitude here is illustrative.',
     NOW(6));

INSERT INTO primitive_accumulations
    (id, stage_id, ordinal, period, method, labourers_expropriated, capital_formed)
VALUES
    ('5eed000000000000003003',
     '5eed000000000000003002', 0,
     'reign of Frederick II', 'forcible expropriation of flax-spinning peasants',
     1500, 48000);

UPDATE domestic_industries
   SET historical_stage_id = '5eed000000000000003002',
       name = 'Westphalian flax spinning (illustrative magnitudes)'
 WHERE id = '5eed000000000000003001';

-- England keeps a domestic industry of its own, so the chapter's home market
-- does not come up empty. Magnitudes ILLUSTRATIVE.
INSERT INTO domestic_industries
    (id, historical_stage_id, name, households_engaged, annual_output_pence, created_at)
VALUES
    ('5eed000000000000003004', '5eed000000000000002601',
     'English peasant spinning and weaving (illustrative magnitudes)',
     2000, 48000, NOW(6));

-- +goose Down
DELETE FROM domestic_industries WHERE id IN ('5eed000000000000003004');
UPDATE domestic_industries
   SET historical_stage_id = '5eed000000000000002601',
       name = 'Westphalian flax spinning'
 WHERE id = '5eed000000000000003001';
DELETE FROM primitive_accumulations WHERE id IN ('5eed000000000000003003');
-- The stage stays if rows added since still hang on it: deleting it would
-- cascade to them.
DELETE FROM historical_stages
 WHERE id = '5eed000000000000003002'
   AND NOT EXISTS (SELECT 1 FROM domestic_industries WHERE historical_stage_id = '5eed000000000000003002')
   AND NOT EXISTS (SELECT 1 FROM capital_origins WHERE historical_stage_id = '5eed000000000000003002')
   AND NOT EXISTS (SELECT 1 FROM colonial_transfers WHERE historical_stage_id = '5eed000000000000003002')
   AND NOT EXISTS (SELECT 1 FROM national_debts WHERE historical_stage_id = '5eed000000000000003002')
   AND NOT EXISTS (SELECT 1 FROM protection_systems WHERE historical_stage_id = '5eed000000000000003002')
   AND NOT EXISTS (SELECT 1 FROM wage_statutes WHERE historical_stage_id = '5eed000000000000003002')
   AND NOT EXISTS (SELECT 1 FROM farm_tenures WHERE historical_stage_id = '5eed000000000000003002')
   AND NOT EXISTS (SELECT 1 FROM enclosure_events WHERE historical_stage_id = '5eed000000000000003002');
