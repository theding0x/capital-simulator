-- +goose Up
-- #596 (R-35b3bc). One capitalist, one M. The money of every capitalist agent
-- moves to the Ch. 6 capitalist record of the same id, in labour-minutes
-- (24 to the decimal penny); agents.money_balance then holds nothing for them
-- and the balance in pence is read from that record. A balance too large to
-- express in minutes is capped at the largest that fits.
INSERT INTO labour_capitalists (id, kind, money_capital, created_at, updated_at)
SELECT a.id, 'capitalist', LEAST(a.money_balance, 384307168202282325) * 24, a.created_at, a.updated_at
  FROM agents a
 WHERE a.class = 'capitalist'
   AND NOT EXISTS (SELECT 1 FROM labour_capitalists c WHERE c.id = a.id);

UPDATE agents SET money_balance = 0 WHERE class = 'capitalist';

-- +goose Down
UPDATE agents a JOIN labour_capitalists c ON c.id = a.id
   SET a.money_balance = c.money_capital DIV 24
 WHERE a.class = 'capitalist';

DELETE c FROM labour_capitalists c JOIN agents a ON a.id = c.id
 WHERE a.class = 'capitalist';
