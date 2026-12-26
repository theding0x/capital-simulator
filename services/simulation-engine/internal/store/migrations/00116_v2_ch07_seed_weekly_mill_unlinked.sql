-- +goose Up
-- Vol. II Ch. 7 — one capital has one n. The weekly turnover of 00036 was
-- attached to the £5,000 Spinning Mill of Ch. 4, whose circulating part turns
-- over five times a year (00065). The weekly mill is a separate example, like
-- the locomotive-maker and the wine-maturer, and names no industrial capital.
UPDATE turnovers SET industrial_capital_id = ''
 WHERE id = '5eed000000000000070101'
   AND industrial_capital_id = '5eed000000000000000401';

-- +goose Down
UPDATE turnovers SET industrial_capital_id = '5eed000000000000000401'
 WHERE id = '5eed000000000000070101'
   AND industrial_capital_id = '';
