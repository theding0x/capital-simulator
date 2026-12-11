-- +goose Up
-- Vol. I Ch. 3 / #559 R-7ef4db — the 00012 seed circuits stored "£2 = 200
-- pence" in the labour-minute value columns. Move the money to the price
-- columns at the canonical scale (£2 = 480d) and put in the value columns the
-- labour-time £2 expresses at the project MELT (pkg/money: 1d = 10 labour-
-- minutes, from Ch. 17's 6s for a 12-hour day): 480d = 4,800 minutes. Marx
-- gives no labour-time for the linen in Ch. 3, so the value is read off the
-- price through the declared MELT. Guarded on the seeded magnitudes so a row
-- a user has edited is left alone.
UPDATE circuits
   SET sale_value = 4800, purchase_value = 4800,
       sale_price_pence = 480, purchase_price_pence = 480
 WHERE id IN ('5eed000000000000000331', '5eed000000000000000332')
   AND sale_value = 200 AND purchase_value = 200
   AND sale_price_pence = 0 AND purchase_price_pence = 0;

-- +goose Down
UPDATE circuits
   SET sale_value = 200, purchase_value = 200,
       sale_price_pence = 0, purchase_price_pence = 0
 WHERE id IN ('5eed000000000000000331', '5eed000000000000000332')
   AND sale_value = 4800 AND purchase_value = 4800
   AND sale_price_pence = 480 AND purchase_price_pence = 480;
