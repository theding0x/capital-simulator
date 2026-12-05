-- +goose Up

-- #526 (R-a665bf): before this fix, a piece wage derived from a wage form
-- stored daily_pence / normal_output, a price in whole pence, in a column
-- that every other row (and the Ch. 21 seed) fills with farthings. Read as
-- farthings it was 4x too small. Multiply those rows, and the reprice points
-- taken from them, by 4 so they hold the same money in farthings. Seeded
-- piece wages carry no wage_form_id and are untouched.
UPDATE piece_price_points ppp
    JOIN piece_wages pw ON pw.agent_id = ppp.agent_id
    SET ppp.price_farthings = ppp.price_farthings * 4
    WHERE pw.wage_form_id IS NOT NULL;
UPDATE piece_wages
    SET price_farthings = price_farthings * 4
    WHERE wage_form_id IS NOT NULL;

-- +goose Down

UPDATE piece_wages
    SET price_farthings = price_farthings DIV 4
    WHERE wage_form_id IS NOT NULL;
UPDATE piece_price_points ppp
    JOIN piece_wages pw ON pw.agent_id = ppp.agent_id
    SET ppp.price_farthings = ppp.price_farthings DIV 4
    WHERE pw.wage_form_id IS NOT NULL;
