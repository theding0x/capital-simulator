-- +goose Up
-- Ch. 31 (#582, R-818496): reconcile the genesis seed with its stage.
--
-- Stage 5eed...2601 (Ch. 26) forms 80,000 + 30,000 + 90,000 = 200,000 pence,
-- of which the colonial-plunder-and-slave-trade episode (5eed...2604) forms
-- 90,000. The 00021 seed recorded 180,000 pence of colonial plunder on top of
-- 200,000 + 120,000 pence of origins, a genesis of 500,000 against a stage of
-- 200,000. The Americas transfer now equals the Ch. 26 episode, so genesis =
-- usury 40,000 + 90,000 = 130,000 <= 200,000.
-- Magnitudes are illustrative; Marx gives none for these episodes.
UPDATE colonial_transfers
   SET value_pence = 90000
 WHERE id = '5eed000000000000003111'
   AND value_pence = 180000;

-- +goose Down
UPDATE colonial_transfers
   SET value_pence = 180000
 WHERE id = '5eed000000000000003111'
   AND value_pence = 90000;
