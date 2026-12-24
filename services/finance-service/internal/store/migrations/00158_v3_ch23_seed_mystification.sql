-- +goose Up
-- #596 (R-19bcf9). Vol. III Ch. 23: "The capitalist operating on his own
-- capital, like the one operating on borrowed capital, divides the gross profit
-- into interest ... and into profit of enterprise." The split, and the
-- appearance it produces, do not depend on who owns the capital, so the
-- owner-operator seed 2302 is not less mystified than the borrower seed 2301.
-- The index itself (5000 bp) is illustrative; Marx gives no measure of it.
--
-- Guarded on the 00046 value, so an edited row is left alone.
UPDATE profit_divisions SET mystification_index = 5000
    WHERE id = '5eed000000000000002302' AND mystification_index = 2000;

-- +goose Down
UPDATE profit_divisions SET mystification_index = 2000
    WHERE id = '5eed000000000000002302' AND mystification_index = 5000;
