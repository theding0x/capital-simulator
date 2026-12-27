-- +goose Up
-- #630 (R-b2ed80, R-73e38c). Derive the Ch. 12 seeds from the price of
-- production k + kp'. Marx's figure is k = 200, p' = 20%, price 240, and his
-- example of a change in own value is cotton yarn. The other magnitudes are
-- illustrative.
--
--   1201 cotton: own value unchanged (k = 200), general rate 20% -> 25%:
--        240 -> 250.
--   1202 cotton yarn: general rate unchanged (20%), cheaper raw cotton takes
--        k from 200 to 180: 240 -> 216.
UPDATE price_of_production_changes
    SET old_price = 240, new_price = 250
    WHERE id = '5eed000000000000001201';

UPDATE price_of_production_changes
    SET sphere_name = 'cotton yarn', old_price = 240, new_price = 216
    WHERE id = '5eed000000000000001202';

-- +goose Down
UPDATE price_of_production_changes
    SET old_price = 122, new_price = 130
    WHERE id = '5eed000000000000001201';

UPDATE price_of_production_changes
    SET sphere_name = 'linen', old_price = 122, new_price = 110
    WHERE id = '5eed000000000000001202';
