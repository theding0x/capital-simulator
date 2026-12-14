-- +goose Up
-- #579 (R-b0d64d, R-a3d7dc). Vol. III Ch. 30.
--
-- R-b0d64d. Seed 3000 "Crisis 1847" (phase 5) recorded money_capital_growth_bp
-- +800 with "loanable money piles up in banks". The text puts the plethora of
-- loan capital in the phase AFTER the crisis ("the situation after the crisis
-- of 1847 was characterised by 'a limitation of transaction and a great
-- superabundance of money'"); in the crisis itself "credit suddenly stops ...
-- a superabundance of idle industrial capital appears side by side with an
-- almost absolute absence of loan capital". The crisis row now carries a
-- NEGATIVE money-capital growth; the superabundance configuration moves to a
-- new stagnation row, seed 3002 (phase 1, PhaseInactivity).
--
-- R-a3d7dc. The only magnitude the chapter supplies is that production in the
-- English industrial districts "was reduced by one-third after the crisis of
-- 1847": seed 3002 takes real_capital_growth_bp = -3333 (10000/3). Every other
-- basis-point rate and every reserve_capital on seeds 3000-3002 (-800, -600,
-- +800, 400, 450; 50,000,000, 300,000,000) is ILLUSTRATIVE: Ch. 30 states no
-- such figures. The cotton chain of bills (broker, spinner, manufacturer,
-- exporter, importer) is a value type and is not persisted, so no column
-- changes here.
--
-- Guarded on the 00060 values, so an edited row is left alone.
UPDATE real_capital_accumulations
    SET money_capital_growth_bp = -800,
        correspondence_explanation = 'credit stops; idle industrial capital beside an almost absolute absence of loan capital (illustrative magnitudes)'
    WHERE id = '5eed000000000000003000'
      AND money_capital_growth_bp = 800;

INSERT INTO real_capital_accumulations
    (id, name, phase, money_capital_growth_bp, real_capital_growth_bp, corresponds, correspondence_explanation, reserve_capital, credit_limit_description, commercial_credit_contracts, cause_is_money_scarcity, description, created_at)
VALUES
    ('5eed000000000000003002',
     'Post-crisis stagnation 1847-48',
     1,
     800,
     -3333,
     0,
     'loan capital lies idle in great quantities while production is curtailed by one-third',
     50000000,
     'illustrative reserve of the stagnation phase',
     0,
     0,
     'after the crisis of 1847 "a limitation of transaction and a great superabundance of money"; production in the English industrial districts reduced by one-third (Ch. 30). The +800 bp and the reserve are illustrative',
     '2025-01-01 00:02:00.000000');

-- +goose Down
DELETE FROM real_capital_accumulations WHERE id = '5eed000000000000003002';
UPDATE real_capital_accumulations
    SET money_capital_growth_bp = 800,
        correspondence_explanation = 'loanable money piles up in banks while productive capital and saleable stocks contract'
    WHERE id = '5eed000000000000003000'
      AND money_capital_growth_bp = -800;
