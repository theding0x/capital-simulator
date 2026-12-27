-- Vol. II Ch. 7: cycles recorded before returned_form existed were accepted as
-- returned in their turnover's lens. Kept apart from the ALTER in 00147, which
-- MySQL commits at once, so that an interrupted start can be re-run.

-- +goose Up
UPDATE turnover_cycles c
  JOIN turnovers t ON t.id = c.turnover_id
   SET c.returned_form = t.lens
 WHERE c.returned_form = '';

-- +goose Down
SELECT 1;
