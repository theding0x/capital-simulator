-- +goose Up

-- #526 (R-0ff316): n is now derived once, by pkg/turnover.NumberBP, rounded
-- half-up like every scaled magnitude. The spinning mill's weekly turnover is
-- 525,600 / 10,080 = 52.1428571… turnovers, so 521,429 bp, not the truncated
-- 521,428 that 00036 seeded. The other two Ch. 7 rows (6,759 and 2,500) are
-- the same either way.
UPDATE turnover_numbers SET basis_points = 521429
    WHERE id = '5eed000000000000070401'
      AND turnover_time_minutes = 10080 AND basis_points = 521428;

-- +goose Down

UPDATE turnover_numbers SET basis_points = 521428
    WHERE id = '5eed000000000000070401'
      AND turnover_time_minutes = 10080 AND basis_points = 521429;
