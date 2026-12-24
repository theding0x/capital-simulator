-- +goose Up
-- Vol. II Ch. 3 — C′ is the product of P (#599, R-6311b8, R-0ed288). The
-- surplus-value of the opening and of the terminal C′ is now derived from the
-- living labour performed: s = minutes/24 pence − v.
ALTER TABLE commodity_circuits
    ADD COLUMN living_labour_minutes BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN terminal_living_labour_minutes BIGINT NULL;

-- Existing rows take the labour their recorded v + s implies, (v + s) × 24.
-- For the Spinning Mill 1871 that is Marx's £128 of new value, 307,200
-- minutes; for its C″, v = 5924 and s = 9241 give 363,960. A first
-- investment without s keeps 0, and rows too large to multiply are left.
UPDATE commodity_circuits
   SET living_labour_minutes = (variable_pence + surplus_pence) * 24
 WHERE surplus_pence > 0
   AND variable_pence <= 100000000000000000
   AND surplus_pence <= 100000000000000000;

UPDATE commodity_circuits
   SET terminal_living_labour_minutes = (terminal_variable + terminal_surplus) * 24
 WHERE terminal_surplus IS NOT NULL
   AND terminal_variable <= 100000000000000000
   AND terminal_surplus <= 100000000000000000;

-- +goose Down
ALTER TABLE commodity_circuits
    DROP COLUMN living_labour_minutes,
    DROP COLUMN terminal_living_labour_minutes;
