-- +goose Up
-- #630 (R-f09f82). Seed 3102, the Bank of England deposits of 12 November 1857,
-- was stored as source 2, which accompanies real accumulation, at the height of
-- the crisis. Ch. 31 cites it to show that the mass of loan capital is quite
-- different from the quantity of circulation: banking concentration, source 3.
UPDATE floating_capitals
    SET source = 3
    WHERE id = '5eed000000000000003102'
      AND source = 2;

-- +goose Down
UPDATE floating_capitals
    SET source = 2
    WHERE id = '5eed000000000000003102'
      AND source = 3;
