-- +goose Up
-- Vol. II Ch. 12 — premature delivery (spec invariant on natural constraints):
-- a working period below its natural floor is admissible only at a discount on
-- the realised price. 0 means the period is not premature. The CHECK mirrors
-- WorkingPeriod.Validate: a delivered commodity realises something, so < 10000.
ALTER TABLE working_periods
    ADD COLUMN premature_delivery_discount_basis_points BIGINT NOT NULL DEFAULT 0,
    ADD CONSTRAINT chk_wp_premature_discount_bp
        CHECK (premature_delivery_discount_basis_points >= 0 AND premature_delivery_discount_basis_points < 10000);

-- +goose Down
ALTER TABLE working_periods
    DROP CHECK chk_wp_premature_discount_bp,
    DROP COLUMN premature_delivery_discount_basis_points;
