-- Vol. II Ch. 15: the seeded output event is a fall in realisation from 60000
-- to 54000, which is -1000 basis points; 00049 seeded 0.

-- +goose Up
UPDATE value_revolution_events
SET basis_points_change = -1000
WHERE id = '5eed0000000000001505' AND affecting = 'output' AND basis_points_change = 0;

-- +goose Down
UPDATE value_revolution_events
SET basis_points_change = 0
WHERE id = '5eed0000000000001505' AND affecting = 'output' AND basis_points_change = -1000;
