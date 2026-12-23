-- +goose Up
-- Vol. III Ch. 15 (issue #610): a writedown w falls on constant capital alone,
-- p' = s / ((1 - w)c + v), so a crisis needs the c, v and s it strikes. All in
-- LabourMinutes. 00149 fills them for the rows that exist.
ALTER TABLE crises
    ADD COLUMN constant_capital BIGINT NOT NULL DEFAULT 0 AFTER constant_capital_writedown,
    ADD COLUMN variable_capital BIGINT NOT NULL DEFAULT 0 AFTER constant_capital,
    ADD COLUMN surplus_value    BIGINT NOT NULL DEFAULT 0 AFTER variable_capital;

-- +goose Down
ALTER TABLE crises
    DROP COLUMN surplus_value,
    DROP COLUMN variable_capital,
    DROP COLUMN constant_capital;
