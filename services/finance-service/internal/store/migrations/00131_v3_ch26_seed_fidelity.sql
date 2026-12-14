-- +goose Up
-- #579 (R-8a5d85, R-c17046). Vol. III Ch. 26 seeds.
--
-- R-8a5d85. Row 2602 was labelled "Crisis Peak 1857" at 1000 bp. The rate in
-- Ch. 26 is the 1847 bank rate, month by month: "3 to 3 1/2% in January ...
-- November 7-10%. December 7 to 5%." The 10% is the upper bound of Marx's
-- November 1847 range; 1857 is mentioned in the chapter only in passing and
-- carries no rate there. Relabelled 1847, rate unchanged. The 100 bp ("post-1847")
-- and 300 bp ("1850s revival") rates and every loanable and idle amount
-- (5000000, 2000000, 4000000, 500000) trace to no figure in the chapter text;
-- they are ILLUSTRATIVE and the period labels now say so.
--
-- R-c17046. Backfills the growth rates added in 00130 so that the derived gap
-- (money_growth_bp - real_growth_bp) equals each row's stored gap_bp. Marx
-- gives directions, not figures: the sign pattern is the chapter's point
-- (money-capital piles up while production is contracted; both grow together in
-- revival; in the crisis loanable capital contracts while real capital still
-- stands extended), the magnitudes are ILLUSTRATIVE.
--
-- Guarded on the 00052 values (and, for the growths, on the 00130 defaults),
-- so a row edited since is left alone.
UPDATE money_capital_accumulations
    SET name = 'Crisis Peak 1847 (Bank rate November 7-10%)',
        period = '1847 crisis',
        description = 'acute demand for means of payment; rate reaches 10%, the top of the 7-10% of November 1847; loanable capital scarce',
        money_growth_bp = -500,
        real_growth_bp = 300
    WHERE id = '5eed000000000000002602'
      AND name = 'Crisis Peak 1857'
      AND money_growth_bp = 0 AND real_growth_bp = 0 AND gap_bp = -800;

UPDATE money_capital_accumulations
    SET period = 'post-1847 crisis (rate illustrative)',
        money_growth_bp = 300,
        real_growth_bp = -200
    WHERE id = '5eed000000000000002600'
      AND period = 'post-1847 crisis'
      AND money_growth_bp = 0 AND real_growth_bp = 0 AND gap_bp = 500;

UPDATE money_capital_accumulations
    SET period = '1850s revival (rate illustrative)',
        money_growth_bp = 400,
        real_growth_bp = 300
    WHERE id = '5eed000000000000002601'
      AND period = '1850s revival'
      AND money_growth_bp = 0 AND real_growth_bp = 0 AND gap_bp = 100;

-- +goose Down
UPDATE money_capital_accumulations
    SET name = 'Crisis Peak 1857',
        period = '1857 crisis',
        description = 'acute demand for means of payment; rate spikes to 10%; loanable capital scarce',
        money_growth_bp = 0,
        real_growth_bp = 0
    WHERE id = '5eed000000000000002602'
      AND name = 'Crisis Peak 1847 (Bank rate November 7-10%)';

UPDATE money_capital_accumulations
    SET period = 'post-1847 crisis',
        money_growth_bp = 0,
        real_growth_bp = 0
    WHERE id = '5eed000000000000002600'
      AND period = 'post-1847 crisis (rate illustrative)';

UPDATE money_capital_accumulations
    SET period = '1850s revival',
        money_growth_bp = 0,
        real_growth_bp = 0
    WHERE id = '5eed000000000000002601'
      AND period = '1850s revival (rate illustrative)';
