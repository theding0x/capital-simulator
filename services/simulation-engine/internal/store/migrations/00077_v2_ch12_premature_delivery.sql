-- +goose Up
-- Vol. II Ch. 12 — premature delivery (spec invariant on natural constraints):
-- a working period below its natural floor is admissible only at a discount on
-- the realised price. 0 means the period is not premature.
ALTER TABLE working_periods
    ADD COLUMN premature_delivery_discount_basis_points BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE working_periods
    DROP COLUMN premature_delivery_discount_basis_points;
