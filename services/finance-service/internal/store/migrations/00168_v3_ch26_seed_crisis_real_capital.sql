-- +goose Up
-- #601 (R-8bdd76). Vol. III Ch. 26: in the crisis "this enhanced value of
-- money-capital corresponded directly on the other hand to the depreciated
-- money-value of real capital (commodity-capital and productive capital)", and
-- the spec fixture for the 1847 crisis peak has real capital not expanding.
-- Row 2602 (00131) gave real growth +300. Marx gives the direction, not the
-- figure: -300 is ILLUSTRATIVE. gap_bp follows as money - real = -200.
-- Guarded on the 00131 values, so a row edited since is left alone.
UPDATE money_capital_accumulations
    SET real_growth_bp = -300,
        gap_bp = -200,
        gap_description = 'loanable money-capital contracts and real capital is depreciated'
    WHERE id = '5eed000000000000002602'
      AND money_growth_bp = -500 AND real_growth_bp = 300 AND gap_bp = -800;

-- +goose Down
UPDATE money_capital_accumulations
    SET real_growth_bp = 300,
        gap_bp = -800,
        gap_description = 'productive capital outpaces loanable supply'
    WHERE id = '5eed000000000000002602'
      AND money_growth_bp = -500 AND real_growth_bp = -300 AND gap_bp = -200;
