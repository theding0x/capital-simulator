-- +goose Up
-- Ch. 8: the index is of the living labour set in motion, v + s, not of the
-- labour embodied in the wage (#611 R-064ae8). (v+s)·2400·100/C, half-up.
UPDATE production_spheres SET labour_power_index = 68571  WHERE id = '5eed000000000000000801' AND labour_power_index = 34285;
UPDATE production_spheres SET labour_power_index = 411429 WHERE id = '5eed000000000000000802' AND labour_power_index = 205714;
UPDATE production_spheres SET labour_power_index = 76800  WHERE id = '5eed000000000000000803' AND labour_power_index = 38400;
UPDATE production_spheres SET labour_power_index = 252000 WHERE id = '5eed000000000000000804' AND labour_power_index = 201600;

-- +goose Down
UPDATE production_spheres SET labour_power_index = 201600 WHERE id = '5eed000000000000000804' AND labour_power_index = 252000;
UPDATE production_spheres SET labour_power_index = 38400  WHERE id = '5eed000000000000000803' AND labour_power_index = 76800;
UPDATE production_spheres SET labour_power_index = 205714 WHERE id = '5eed000000000000000802' AND labour_power_index = 411429;
UPDATE production_spheres SET labour_power_index = 34285  WHERE id = '5eed000000000000000801' AND labour_power_index = 68571;
