-- +goose Up
-- #579 (R-4a1fcc). Interest and the money-dealer's profit are deductions from
-- surplus-value produced in P (Vol. III Ch. 21, Ch. 19), so a record may name
-- the simulation-engine money-circuit (Vol. II Ch. 1) whose C' carries that
-- surplus. Nullable: rows written without a circuit stay valid and unbounded.
ALTER TABLE `interest_bearing_capitals`
    ADD COLUMN `money_circuit_id` VARCHAR(24) NULL;
ALTER TABLE `money_dealing_capitals`
    ADD COLUMN `money_circuit_id` VARCHAR(24) NULL;

-- +goose Down
ALTER TABLE `money_dealing_capitals` DROP COLUMN `money_circuit_id`;
ALTER TABLE `interest_bearing_capitals` DROP COLUMN `money_circuit_id`;
