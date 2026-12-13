-- +goose Up
-- #573 (R-fccdfe, R-9cf3d3). The 00046 own-capital seed booked interest as 0,
-- the merely quantitative division Vol. III Ch. 23 says is superseded: "The
-- capitalist operating on his own capital, like the one operating on borrowed
-- capital, divides the gross profit into interest due to himself as owner, as
-- his own lender, and into profit of enterprise"; "His profit splits into
-- interest and profit of enterprise even when he operates on his own capital."
-- The owner-operator books interest at the same 5% as the borrowed-capital
-- seed 2301, leaving 15% profit of enterprise.
--
-- Guarded on the 00046 values, so an edited row is left alone.
UPDATE profit_divisions
    SET interest_bp = 500, profit_of_enterprise_bp = 1500
    WHERE id = '5eed000000000000002302'
      AND total_profit_bp = 2000 AND interest_bp = 0 AND profit_of_enterprise_bp = 2000;

-- +goose Down
UPDATE profit_divisions
    SET interest_bp = 0, profit_of_enterprise_bp = 2000
    WHERE id = '5eed000000000000002302'
      AND total_profit_bp = 2000 AND interest_bp = 500 AND profit_of_enterprise_bp = 1500;
