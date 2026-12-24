-- +goose Up
-- #596 (R-2c527e). The merchant's share of commercial profit (Vol. III Ch. 17)
-- and ground rent (Ch. 37) are deductions from the same realised surplus-value
-- as interest, so a record may name the money circuit it is drawn from.
-- Nullable: rows written without a circuit stay valid and unbounded.
ALTER TABLE `commercial_profits`
    ADD COLUMN `money_circuit_id` VARCHAR(24) NULL;
ALTER TABLE `ground_rents`
    ADD COLUMN `money_circuit_id` VARCHAR(24) NULL;

-- +goose Down
ALTER TABLE `ground_rents` DROP COLUMN `money_circuit_id`;
ALTER TABLE `commercial_profits` DROP COLUMN `money_circuit_id`;
