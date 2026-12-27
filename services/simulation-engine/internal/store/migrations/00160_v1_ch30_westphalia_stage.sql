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

-- +goose Down
UPDATE domestic_industries
   SET historical_stage_id = '5eed000000000000002601',
       name = 'Westphalian flax spinning'
 WHERE id = '5eed000000000000003001';
DELETE FROM primitive_accumulations WHERE id IN ('5eed000000000000003003');
DELETE FROM historical_stages WHERE id IN ('5eed000000000000003002');
