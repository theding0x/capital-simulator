-- +goose Up
-- Vol. III Ch. 7: variable capital before and after an organic change, so the
-- rate can rise with a relatively rising v. 0 and 0 mean v is unchanged.
ALTER TABLE magnitude_changes
    ADD COLUMN original_variable BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN new_variable      BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE magnitude_changes DROP COLUMN original_variable, DROP COLUMN new_variable;
