-- +goose Up
-- Vol. I Ch. 3 / #579 R-9c2419 — seed fidelity. Guarded on the values left by
-- 00029 so that a row a user has edited is untouched.
--
-- Marx's only money fixture in Ch. 3 (§2.b, "The quantity of the circulating
-- medium") is £2 making four moves among four commodities at £2 each: the £2
-- "come to rest at last in the pocket of the distiller". Hoard ...301 is that
-- £2 (480d). Obligation ...311 is the price (£2) of a commodity sold on
-- credit (§3.b, money as means of payment); ...312 is its settled twin. The
-- debtor/creditor relation is Marx's; the parties and dates are illustrative.
--
-- Illustrative, NOT Marx: hoard ...302 (115,200d = £480) -- Ch. 3 §3.a gives
-- no hoard magnitude -- and the two world-money transfers ...321/322, whose
-- gold masses (gold_mg) are invented; Marx supplies none.
UPDATE hoards SET amount = 480
 WHERE id = '5eed000000000000000301' AND amount = 28800;
UPDATE payment_obligations SET amount = 480
 WHERE id = '5eed000000000000000311' AND amount = 57600;
UPDATE payment_obligations SET amount = 480
 WHERE id = '5eed000000000000000312' AND amount = 19200;

-- +goose Down
UPDATE payment_obligations SET amount = 19200
 WHERE id = '5eed000000000000000312' AND amount = 480;
UPDATE payment_obligations SET amount = 57600
 WHERE id = '5eed000000000000000311' AND amount = 480;
UPDATE hoards SET amount = 28800
 WHERE id = '5eed000000000000000301' AND amount = 480;
