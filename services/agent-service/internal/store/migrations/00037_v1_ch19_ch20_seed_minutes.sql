-- +goose Up
-- Issue #526 (R-900e25, R-0e46bf): 00026 and 00027 renamed working_day_hours
-- to working_day_minutes without converting the seeded values, so the Ch. 19
-- wage form and the two Ch. 20 sessions held 12 and 15 "minutes". The Ch. 19
-- form then decomposed into 12 − 360 = −348 unpaid minutes, and the Ch. 20
-- sessions priced an hour at 180d. and 144d. Restate Marx's 12- and 15-hour
-- days in minutes, by seed id, only where the value is still in hours.

UPDATE wage_forms
SET working_day_minutes = working_day_minutes * 60
WHERE id = '5eed000000000000001900f1' AND working_day_minutes = 12;

UPDATE time_wage_sessions
SET working_day_minutes = working_day_minutes * 60
WHERE (id = '5eed000000000000002000f1' AND working_day_minutes = 12)
   OR (id = '5eed000000000000002000f2' AND working_day_minutes = 15);

-- +goose Down
UPDATE wage_forms
SET working_day_minutes = working_day_minutes / 60
WHERE id = '5eed000000000000001900f1' AND working_day_minutes = 720;

UPDATE time_wage_sessions
SET working_day_minutes = working_day_minutes / 60
WHERE (id = '5eed000000000000002000f1' AND working_day_minutes = 720)
   OR (id = '5eed000000000000002000f2' AND working_day_minutes = 900);
