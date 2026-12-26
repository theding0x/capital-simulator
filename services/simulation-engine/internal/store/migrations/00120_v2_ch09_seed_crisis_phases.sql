-- +goose Up
-- Vol. II Ch. 9 §4 — "depression, medium activity, precipitancy, crisis". The
-- text names no crisis years; the 00040 rows said it did, dated all four before
-- their own cycle began (1867) and had no depression. They now run the four
-- phases in order within the ten-year cycle, on dates that are illustrative.
UPDATE crisis_cycle_phase_records
   SET phase = 'depression', observed_at = '1867-01-01 00:00:00.000000', notes = 'illustrative date; Ch. 9 names the phase, not the year'
 WHERE id = '5eed00000000000000090005' AND phase = 'crisis' AND observed_at = '1847-10-01 00:00:00.000000';
UPDATE crisis_cycle_phase_records
   SET phase = 'medium_activity', observed_at = '1870-01-01 00:00:00.000000', notes = 'illustrative date; Ch. 9 names the phase, not the year'
 WHERE id = '5eed00000000000000090006' AND phase = 'medium_activity' AND observed_at = '1850-01-01 00:00:00.000000';
UPDATE crisis_cycle_phase_records
   SET phase = 'precipitancy', observed_at = '1873-01-01 00:00:00.000000', notes = 'illustrative date; Ch. 9 names the phase, not the year'
 WHERE id = '5eed00000000000000090007' AND phase = 'precipitancy' AND observed_at = '1856-01-01 00:00:00.000000';
UPDATE crisis_cycle_phase_records
   SET phase = 'crisis', observed_at = '1876-01-01 00:00:00.000000', notes = 'illustrative date; Ch. 9 names the phase, not the year'
 WHERE id = '5eed00000000000000090008' AND phase = 'crisis' AND observed_at = '1857-11-01 00:00:00.000000';

-- +goose Down
UPDATE crisis_cycle_phase_records
   SET phase = 'crisis', observed_at = '1847-10-01 00:00:00.000000', notes = '1847 commercial crisis — railway mania and credit collapse'
 WHERE id = '5eed00000000000000090005' AND phase = 'depression' AND observed_at = '1867-01-01 00:00:00.000000';
UPDATE crisis_cycle_phase_records
   SET phase = 'medium_activity', observed_at = '1850-01-01 00:00:00.000000', notes = 'post-1847 recovery, medium activity 1850–1856'
 WHERE id = '5eed00000000000000090006' AND phase = 'medium_activity' AND observed_at = '1870-01-01 00:00:00.000000';
UPDATE crisis_cycle_phase_records
   SET phase = 'precipitancy', observed_at = '1856-01-01 00:00:00.000000', notes = 'precipitancy phase preceding 1857 crisis'
 WHERE id = '5eed00000000000000090007' AND phase = 'precipitancy' AND observed_at = '1873-01-01 00:00:00.000000';
UPDATE crisis_cycle_phase_records
   SET phase = 'crisis', observed_at = '1857-11-01 00:00:00.000000', notes = '1857 world market crisis — beginning of a new cycle'
 WHERE id = '5eed00000000000000090008' AND phase = 'crisis' AND observed_at = '1876-01-01 00:00:00.000000';
