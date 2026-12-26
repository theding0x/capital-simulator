-- +goose Up
-- #611 R-b96cb1: the §1 case (composition unchanged). "the demand for labourers
-- may exceed the supply, and, therefore, wages may rise". With the population
-- growing as fast as capital the reserve could never be absorbed. The supply of
-- 11, its growth at 80% of capital's and the 8 periods are illustrative, not
-- Marx's figures.
UPDATE general_law_scenarios
   SET worker_supply = 11, supply_growth_bp = 8000, periods = 8,
       name = '§1 Unchanged composition — the reserve is absorbed and wages rise'
 WHERE id = '5eed000000000000002501'
   AND worker_supply = 50 AND periods = 5 AND supply_growth_bp = 10000;

-- +goose Down
UPDATE general_law_scenarios
   SET worker_supply = 50, supply_growth_bp = 10000, periods = 5,
       name = '§1 Unchanged composition — demand rises with capital'
 WHERE id = '5eed000000000000002501'
   AND worker_supply = 11 AND periods = 8 AND supply_growth_bp = 8000;
