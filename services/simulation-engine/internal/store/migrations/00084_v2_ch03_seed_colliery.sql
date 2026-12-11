-- +goose Up
-- Vol. II Ch. 3 — MP sources trace to real circuits (#559, R-39f5a6).
--
-- "Coal, machinery, etc., represent the commodity-capital of the mine-owner,
-- of the capitalist machine-manufacturer." The 00030 seed linked
-- SpinningMill1871Simple (5eed…030a) to a producer_circuit source naming no
-- circuit, and closed SpinningMill1871Extended (5eed…030b) with £78
-- capitalised and no MP source at all, so neither satisfies the rules the
-- store now enforces.
--
-- Colliery1871 (5eed…030c) is the mine-owner's circuit. Marx gives no figures
-- for it; these are illustrative, chosen at the Spinning Mill's 156% rate of
-- surplus-value: c = £100, v = £50, s = £78 over 1,000 tons. It stays open.
INSERT INTO commodity_circuits
    (id, agent_id, constant_pence, variable_pence, surplus_pence, pounds_total,
     mode, is_first_investment, social_capital_lens, created_at)
SELECT '5eed000000000000030c', '', 10000, 5000, 7800, 1000,
       'simple', 0, 0, '1871-01-01 00:00:00.000000'
WHERE NOT EXISTS (SELECT 1 FROM commodity_circuits WHERE id = '5eed000000000000030c');

-- 030a's coal now traces to the colliery; simple reproduction draws no
-- additional means.
UPDATE mp_sources
   SET source_commodity_circuit_id = '5eed000000000000030c'
 WHERE commodity_circuit_id = '5eed000000000000030a'
   AND source_kind = 'producer_circuit'
   AND source_commodity_circuit_id = '';

-- 030b's £78 of capitalised surplus finds its material elements, additional
-- coal, in the colliery's £78 surplus-product.
INSERT INTO mp_sources
    (commodity_circuit_id, source_commodity_circuit_id, source_kind, additional_means_pence)
SELECT '5eed000000000000030b', '5eed000000000000030c', 'producer_circuit', 7800
WHERE EXISTS (SELECT 1 FROM commodity_circuits WHERE id = '5eed000000000000030b')
  AND NOT EXISTS (SELECT 1 FROM mp_sources WHERE commodity_circuit_id = '5eed000000000000030b');

-- +goose Down
DELETE FROM mp_sources
 WHERE commodity_circuit_id = '5eed000000000000030b'
   AND source_commodity_circuit_id = '5eed000000000000030c'
   AND source_kind = 'producer_circuit'
   AND additional_means_pence = 7800;
UPDATE mp_sources
   SET source_commodity_circuit_id = ''
 WHERE commodity_circuit_id = '5eed000000000000030a'
   AND source_kind = 'producer_circuit'
   AND source_commodity_circuit_id = '5eed000000000000030c';
-- The colliery goes only if nothing else still refers to it.
DELETE FROM commodity_circuits
 WHERE id = '5eed000000000000030c'
   AND NOT EXISTS (SELECT 1 FROM mp_sources
                    WHERE commodity_circuit_id = '5eed000000000000030c'
                       OR source_commodity_circuit_id = '5eed000000000000030c')
   AND NOT EXISTS (SELECT 1 FROM successive_partial_sales
                    WHERE commodity_circuit_id = '5eed000000000000030c');
