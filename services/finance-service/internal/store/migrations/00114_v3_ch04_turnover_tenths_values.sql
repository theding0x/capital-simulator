-- +goose Up
-- #526 (R-889995): every stored row held a whole count of turnovers, so it is
-- multiplied by ten. The derived columns (rates, wage bill) do not change with
-- the unit. A row above MaxInt64 / 10 (possible only from the unguarded old
-- endpoint) would overflow BIGINT and abort the migration under strict mode;
-- it is left as it is and now reads as a tenth of its old count.
UPDATE turnover_analyses
    SET turnovers_tenths = turnovers_tenths * 10
    WHERE turnovers_tenths <= 922337203685477580;

-- +goose Down
-- Lossy for rows written after the Up with a fractional n (not a multiple of
-- ten): n is floored, as the old model floored Marx's 8½, while their stored
-- rates still reflect the fraction.
UPDATE turnover_analyses SET turnovers_tenths = turnovers_tenths DIV 10;
