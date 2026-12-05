-- +goose Up
-- #526 (R-e254b1): rework the seeded German row on Redgrave's Oldenburg mill
-- (Ch. 22; Reports of Insp. of Fact., 31 Oct. 1866), the only comparison in
-- the chapter that carries magnitudes:
--   * the working day "lasted from 5:30 a.m. to 8 p.m." = 870 minutes,
--     against the English 10 hours (600 minutes, GB row unchanged);
--   * wages "in many cases 50%" lower: 24d. against England's 48d.
--     (nominal_pence unchanged);
--   * intensity is product per hand-minute. With 5 hands to England's 3, the
--     mill supplied "not quite so much product as the English in 10 hours"
--     under English overlookers (at most 12/29 of England's per hand-minute)
--     and "much less" under German overlookers. The relative price of labour
--     (wage over the day's product) inverts, Cowell's "virtually lower to the
--     capitalist", only below 10/29 of England's. England is seeded at 2.0 on
--     the international scale, so the threshold is 2.0 x 10/29 = 0.69; the
--     German-overlooker "much less" is taken as 0.3 of England's, i.e. 0.6.
--     That 0.3 is a stated reading of "much less", not a figure in the text.
-- Ratios (pence per intensity-weighted hour): GB 48x60/(600x2.0) = 2.4;
-- DE 24x60/(870x0.6) = 2.76.

-- Each step touches the row only while it still holds the seeded value, so a
-- DE row a user has since upserted is left alone (and on Down, too).
UPDATE day_wages SET working_day_minutes = 870 WHERE country_code = 'DE' AND working_day_minutes = 720;
UPDATE national_intensities SET factor = 0.6 WHERE country_code = 'DE' AND factor = 1.0;

-- +goose Down
UPDATE national_intensities SET factor = 1.0 WHERE country_code = 'DE' AND factor = 0.6;
UPDATE day_wages SET working_day_minutes = 720 WHERE country_code = 'DE' AND working_day_minutes = 870;
