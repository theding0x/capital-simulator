-- +goose Up
-- #597 (R-dab4bf): Ch. 22 gives no day-wage or intensity for France, Russia,
-- Austria, Belgium or Switzerland. The seeded figures were invented, and ranked
-- France second only to Britain although Redgrave's table puts it last (one
-- person to 14 spindles). They are withdrawn; the spindle table, which is in
-- the text, stays. Britain and the Oldenburg mill keep their rows. Each delete
-- touches a row only while it still holds the seeded value.
DELETE FROM national_intensities
    WHERE (country_code = 'FR' AND factor = 1.2)
       OR (country_code = 'RU' AND factor = 0.8)
       OR (country_code = 'AT' AND factor = 0.9)
       OR (country_code IN ('BE', 'CH') AND factor = 1.1);

DELETE FROM day_wages
    WHERE (country_code = 'FR' AND nominal_pence = 36 AND working_day_minutes = 720)
       OR (country_code = 'RU' AND nominal_pence = 12 AND working_day_minutes = 780)
       OR (country_code = 'AT' AND nominal_pence = 18 AND working_day_minutes = 720)
       OR (country_code = 'BE' AND nominal_pence = 26 AND working_day_minutes = 720)
       OR (country_code = 'CH' AND nominal_pence = 30 AND working_day_minutes = 600);

-- +goose Down
INSERT IGNORE INTO national_intensities (country_code, factor) VALUES
    ('FR', 1.2), ('RU', 0.8), ('AT', 0.9), ('BE', 1.1), ('CH', 1.1);
INSERT IGNORE INTO day_wages (country_code, nominal_pence, working_day_minutes) VALUES
    ('FR', 36, 720), ('RU', 12, 780), ('AT', 18, 720), ('BE', 26, 720), ('CH', 30, 600);
