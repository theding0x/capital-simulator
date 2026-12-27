-- +goose Up
-- #630 (R-1e3aed, R-ec6fc8). 00132 declared the £20m invented and moved the £8m
-- to the 1847 coffers, but £20m in circulation with a banking-department reserve
-- of £8m is the Ch. 29 example; the 1847 £8m was held in the issue department.
-- 00132 also denied that "£100 Scottish = £420 English" is Marx's: he quotes it
-- in Ch. 27, footnote 1. Only the £14m/£4m split is without a source.
UPDATE currency_observations
    SET name = 'Bank of issue (Ch. 29 reserve example)',
        reserve_description = 'banking department''s reserve of £8m: £28m of notes issuable less £20m in circulation (Ch. 29)',
        description = '£20m in circulation and the banking department''s £8m reserve are Marx''s Ch. 29 example (£14m fiduciary limit plus £14m of metal). The £14m coin / £4m capital-transfer split is ILLUSTRATIVE; Marx rejects the split itself as a distinction between currency and capital.'
    WHERE id = '5eed000000000000002800'
      AND name = 'Illustrative bank of issue (reserve after the 1847 evidence)';

UPDATE currency_observations
    SET description = 'ILLUSTRATIVE magnitudes, not Ch. 28: capital-transfer function exceeds the coin function. Ch. 28 gives no Scottish figures; the "£100 in Scotland, £420 in England" comparison is one Marx quotes in Ch. 27 (from The Currency Theory Reviewed) and refers only to the technical side of circulation. Marx cautions that the split between currency and capital is not a real distinction.'
    WHERE id = '5eed000000000000002801'
      AND description = 'ILLUSTRATIVE magnitudes, not Ch. 28: capital-transfer function exceeds the coin function. The chapter contains no Scottish figures; the former "£100 Scottish = £420 English" is not Marx''s. Marx cautions that the split between currency and capital is not a real distinction.';

-- +goose Down
UPDATE currency_observations
    SET name = 'Illustrative bank of issue (reserve after the 1847 evidence)',
        reserve_description = 'reserve of £8m: Marx''s "£8 million lying in the coffers of the Bank" (1847 evidence); the rest of the row is illustrative',
        description = 'ILLUSTRATIVE magnitudes, not Ch. 28: £20m outstanding, £14m coin function, £4m capital transfer. Marx rejects the split itself as a distinction between currency and capital; the same money is equally currency in both functions. Only the £8m reserve is his (1847 evidence).'
    WHERE id = '5eed000000000000002800'
      AND name = 'Bank of issue (Ch. 29 reserve example)';

UPDATE currency_observations
    SET description = 'ILLUSTRATIVE magnitudes, not Ch. 28: capital-transfer function exceeds the coin function. The chapter contains no Scottish figures; the former "£100 Scottish = £420 English" is not Marx''s. Marx cautions that the split between currency and capital is not a real distinction.'
    WHERE id = '5eed000000000000002801'
      AND description = 'ILLUSTRATIVE magnitudes, not Ch. 28: capital-transfer function exceeds the coin function. Ch. 28 gives no Scottish figures; the "£100 in Scotland, £420 in England" comparison is one Marx quotes in Ch. 27 (from The Currency Theory Reviewed) and refers only to the technical side of circulation. Marx cautions that the split between currency and capital is not a real distinction.';
