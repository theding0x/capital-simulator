-- +goose Up
-- R-a3d935 (#582): a metayer divides the product with the landlord "in
-- proportions determined by contract" (Ch. 29 l.19), so the tenure needs the
-- landlord's share (basis points of revenue). Capitalist farmers pay a fixed
-- money rent instead (share 0).
ALTER TABLE farm_tenures
    ADD COLUMN landlord_share_bp INT NOT NULL DEFAULT 0;

-- Metayer 5eed...2901: share 5000 bp (half) is ILLUSTRATIVE (Marx gives no
-- figure); revenue 1000 is illustrative; rent = round(1000 x 5000/10000) = 500.
UPDATE farm_tenures
   SET landlord_share_bp = 5000, revenue_pence = 1000, rent_pence = 500
 WHERE id = '5eed000000000000002901';

-- Capitalist farmer 5eed...2902: Harrison's "foure pounds of old rent" =
-- 960 pence (Ch. 29 fn [^1] l.27); capital advanced = six years' rent = 5760
-- pence. Revenue (3000) and wage costs (600) stay ILLUSTRATIVE.
UPDATE farm_tenures
   SET rent_pence = 960, capital_advanced_pence = 5760
 WHERE id = '5eed000000000000002902';

-- +goose Down
UPDATE farm_tenures
   SET rent_pence = 1200, capital_advanced_pence = 0
 WHERE id = '5eed000000000000002902';

UPDATE farm_tenures
   SET rent_pence = 0, revenue_pence = 1000, capital_advanced_pence = 500
 WHERE id = '5eed000000000000002901';

ALTER TABLE farm_tenures DROP COLUMN landlord_share_bp;
