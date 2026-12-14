-- +goose Up
-- Vol. I Ch. 3 / #579 R-9a2754 — hoards and payment obligations were stored at
-- an inferred 100-to-the-pound scale (the legacy market.Pence), while the
-- Ch. 3 circuit prices and MoneyRequired's operands are canonical pre-decimal
-- pence (240 to the pound, ADR 0001). One chapter, one scale: rescale every
-- row, 100 -> 240, rounded half up. world_money_transfers.gold_mg is a mass of
-- gold, not a money magnitude, and is left alone.
UPDATE hoards SET amount = (amount * 240 + 50) DIV 100;
UPDATE payment_obligations SET amount = (amount * 240 + 50) DIV 100;

-- +goose Down
-- Lossy for non-seed rows: a canonical amount that is not a multiple of 12/5
-- rounds to the nearest legacy penny. Seed rows (multiples of 12) round-trip.
UPDATE payment_obligations SET amount = (amount * 100 + 120) DIV 240;
UPDATE hoards SET amount = (amount * 100 + 120) DIV 240;
