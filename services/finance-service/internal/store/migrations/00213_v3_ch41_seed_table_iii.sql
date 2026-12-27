-- +goose Up
-- Vol. III Ch. 41 (#631). In Table III the rent on D rises "from £9 to £15", so
-- the decreasing-rate case totals 1500 (hundredths of £) on 500 of capital, a
-- rate of 30000 bp. The seed had £13.50.
UPDATE `dr2_outcomes`
    SET `total_rental_bp` = 1500, `new_rent_per_acre_bp` = 1500, `rate_of_surplus_profit_bp` = 30000
    WHERE `id` = '5eed000000000000004101' AND `total_rental_bp` = 1350;

-- +goose Down
UPDATE `dr2_outcomes`
    SET `total_rental_bp` = 1350, `new_rent_per_acre_bp` = 1350, `rate_of_surplus_profit_bp` = 27000
    WHERE `id` = '5eed000000000000004101' AND `total_rental_bp` = 1500;
