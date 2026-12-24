-- +goose Up
-- Vol. II Ch. 4 — the seeded Spinning Mill names circuits that exist (#599,
-- R-ea5ea2). The 00034 seed linked ids no circuit seed ever wrote. These are
-- the Ch. 1, 2 and 3 exemplars of the same mill: c + v = £422, s = £78.
UPDATE industrial_capitals
   SET money_circuit_id = '5eed000000000000010a',
       productive_circuit_id = '5eed000000000000020a',
       commodity_circuit_id = '5eed000000000000030a'
 WHERE id = '5eed000000000000000401'
   AND money_circuit_id = '5eed000000000000003101'
   AND productive_circuit_id = '5eed000000000000002701'
   AND commodity_circuit_id = '5eed000000000000002901';

-- +goose Down
UPDATE industrial_capitals
   SET money_circuit_id = '5eed000000000000003101',
       productive_circuit_id = '5eed000000000000002701',
       commodity_circuit_id = '5eed000000000000002901'
 WHERE id = '5eed000000000000000401'
   AND money_circuit_id = '5eed000000000000010a'
   AND productive_circuit_id = '5eed000000000000020a'
   AND commodity_circuit_id = '5eed000000000000030a';
