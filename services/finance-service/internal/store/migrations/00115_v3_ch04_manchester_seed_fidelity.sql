-- +goose Up
-- #526 (R-889995): the §Manchester seed (00107) floored Marx's 8½ turnovers to
-- 8 because the model counted whole turnovers. With n in tenths it carries
-- 8½ (85), and the stored magnitudes become the ones the domain derives:
--   p'  = 15385 · 85 · 318 / (12500 · 10) = 3327 bp  (Marx: 33.27%)
--   S'  = 15385 · 85 / 10                 = 130773 bp (Marx: 1,307 9/13% =
--         130769 bp; the gap is s' rounded to 15385 bp, not n)
--   vn  = 318 · 85 / 10                   = 2703      (Marx's £2,704 is 52 × £52)
-- single-turnover p' (391 bp) does not depend on n. The row is updated only
-- while it still holds the floored values.
UPDATE turnover_analyses
    SET turnovers_tenths = 85, annual_profit_rate_bp = 3327,
        annual_surplus_value_rate_bp = 130773, annual_wages = 2703
    WHERE id = '5eed000000000000000404' AND turnovers_tenths = 80;

-- +goose Down
UPDATE turnover_analyses
    SET turnovers_tenths = 80, annual_profit_rate_bp = 3131,
        annual_surplus_value_rate_bp = 123080, annual_wages = 2544
    WHERE id = '5eed000000000000000404' AND turnovers_tenths = 85;
