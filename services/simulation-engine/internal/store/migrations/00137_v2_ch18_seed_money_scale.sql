-- +goose Up
-- Vol. II Ch. 18: put the seed on one money scale (#611, R-e3599c, R-a4e2d5).
-- The stock is 10,000 pounds, as in the spec, at 240 pence to the pound.
--
-- Every magnitude here is ILLUSTRATIVE. Ch. 18 gives no apportionment, no
-- velocity and no model economy: the 40/35/20/5 split, the two turnovers a year
-- and the flows between the departments come from the spec and from this
-- project, not from Marx.
UPDATE money_supply_apportionments
    SET total_social_money_pence = 2400000,
        dept_i_reserve_pence = 960000,
        dept_ii_reserve_pence = 840000,
        wage_rotation_pence = 480000,
        idle_hoard_pence = 120000
    WHERE id = '5eed000000000000001801'
      AND total_social_money_pence = 10000000
      AND dept_i_reserve_pence = 4000000
      AND dept_ii_reserve_pence = 3500000
      AND wage_rotation_pence = 2000000
      AND idle_hoard_pence = 500000;

UPDATE department_money_reserves
    SET reserve_pence = 480000
    WHERE id = '5eed000000000000001802'
      AND reserve_pence = 2000000;

UPDATE department_money_reserves
    SET reserve_pence = 360000
    WHERE id = '5eed000000000000001803'
      AND reserve_pence = 1500000;

UPDATE circulating_money_masses
    SET money_stock_pence = 2400000,
        effective_circulating_value_pence = 4800000
    WHERE id = '5eed000000000000001804'
      AND money_stock_pence = 10000000
      AND effective_circulating_value_pence = 20000000;

UPDATE wage_rotation_funds
    SET fund_pence = 240000
    WHERE id = '5eed000000000000001805'
      AND fund_pence = 1000000;

UPDATE wage_rotation_funds
    SET fund_pence = 240000
    WHERE id = '5eed000000000000001806'
      AND fund_pence = 1000000;

UPDATE inter_department_settlements
    SET settled_pence = 480000
    WHERE id = '5eed000000000000001807'
      AND settled_pence = 2000000;

UPDATE inter_department_settlements
    SET settled_pence = 480000
    WHERE id = '5eed000000000000001808'
      AND settled_pence = 2000000;

-- +goose Down
UPDATE money_supply_apportionments
    SET total_social_money_pence = 10000000,
        dept_i_reserve_pence = 4000000,
        dept_ii_reserve_pence = 3500000,
        wage_rotation_pence = 2000000,
        idle_hoard_pence = 500000
    WHERE id = '5eed000000000000001801'
      AND total_social_money_pence = 2400000
      AND dept_i_reserve_pence = 960000
      AND dept_ii_reserve_pence = 840000
      AND wage_rotation_pence = 480000
      AND idle_hoard_pence = 120000;

UPDATE department_money_reserves
    SET reserve_pence = 2000000
    WHERE id = '5eed000000000000001802'
      AND reserve_pence = 480000;

UPDATE department_money_reserves
    SET reserve_pence = 1500000
    WHERE id = '5eed000000000000001803'
      AND reserve_pence = 360000;

UPDATE circulating_money_masses
    SET money_stock_pence = 10000000,
        effective_circulating_value_pence = 20000000
    WHERE id = '5eed000000000000001804'
      AND money_stock_pence = 2400000
      AND effective_circulating_value_pence = 4800000;

UPDATE wage_rotation_funds
    SET fund_pence = 1000000
    WHERE id = '5eed000000000000001805'
      AND fund_pence = 240000;

UPDATE wage_rotation_funds
    SET fund_pence = 1000000
    WHERE id = '5eed000000000000001806'
      AND fund_pence = 240000;

UPDATE inter_department_settlements
    SET settled_pence = 2000000
    WHERE id = '5eed000000000000001807'
      AND settled_pence = 480000;

UPDATE inter_department_settlements
    SET settled_pence = 2000000
    WHERE id = '5eed000000000000001808'
      AND settled_pence = 480000;
