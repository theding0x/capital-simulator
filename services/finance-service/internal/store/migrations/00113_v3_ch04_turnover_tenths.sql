-- +goose Up
-- #526 (R-889995): n, the number of turnovers a year, is now counted in tenths
-- of a turnover so the chapter's Manchester 8½ can be carried (85). This
-- migration only renames the column; 00114 converts the stored values. Each is
-- a single statement, so a failure leaves nothing half-applied (MySQL DDL
-- commits implicitly and cannot share goose's transaction).
ALTER TABLE turnover_analyses RENAME COLUMN turnovers TO turnovers_tenths;

-- +goose Down
ALTER TABLE turnover_analyses RENAME COLUMN turnovers_tenths TO turnovers;
