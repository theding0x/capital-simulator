-- +goose Up
-- #579 (R-760f93). Vol. III Ch. 19 contains no numerical example. Seeds 1901-1903
-- (500000 decimal pence at 1500 bp with operations [1,2,3]; 200000 with [4];
-- 300000 with [3,5]) are illustrative magnitudes, not Marx's figures, and the
-- Go tests, the panel presets and the specs now say so. The table has no label
-- column, so no data changes; this migration records the reading. All three
-- seeds carry non-empty operation kinds, so none is rejected by the new
-- ErrNoOperationKinds invariant (R-a17157).
SELECT 1;

-- +goose Down
SELECT 1;
