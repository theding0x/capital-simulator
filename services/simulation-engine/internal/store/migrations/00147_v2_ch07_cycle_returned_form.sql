-- +goose Up
-- Vol. II Ch. 7: a cycle closes only when the capital-value is back in the form
-- it was advanced in, so every cycle now states that form. Cycles recorded
-- before this were accepted as returned in their turnover's lens.
ALTER TABLE turnover_cycles ADD COLUMN returned_form VARCHAR(16) NOT NULL DEFAULT '';

UPDATE turnover_cycles c
  JOIN turnovers t ON t.id = c.turnover_id
   SET c.returned_form = t.lens
 WHERE c.returned_form = '';

-- +goose Down
ALTER TABLE turnover_cycles DROP COLUMN returned_form;
