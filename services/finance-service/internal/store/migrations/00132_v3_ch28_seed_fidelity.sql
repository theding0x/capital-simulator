-- +goose Up
-- #579 (R-776baa). Vol. III Ch. 28 seeds (rows 2800, 2801).
--
-- The figures in the chapter text that bear on a currency observation are only
-- these: "the £8 million lying in the coffers of the Bank" (the 1847 evidence)
-- and Fullarton's returns in a footnote (circulation of £18,892,000 on 4 June
-- 1833; on 3 January 1837 advances of £17,022,000 against issues of £17,076,000).
-- The remaining magnitudes were invented, and the coin/capital split they carry
-- is exactly the currency-versus-capital dichotomy Marx rejects as "altogether
-- wrong": the same money is currency in both functions.
--   * Row 2800 was "Bank of England 1844": the £20m outstanding and the
--     £14m / £4m split are ILLUSTRATIVE and no longer attributed to Marx or to
--     1844. Its £8m reserve (800000000 decimal pence) stays: it is the 1847
--     evidence figure.
--   * Row 2801 attributed "£100 Scottish = £420 English" to Marx. No such
--     figure occurs in Ch. 28 (Scotland is named once, without figures); the
--     attribution is dropped and the row is relabelled illustrative.
-- Guarded on the 00056 names, so an edited row is left alone.
UPDATE currency_observations
    SET name = 'Illustrative bank of issue (reserve after the 1847 evidence)',
        reserve_description = 'reserve of £8m: Marx''s "£8 million lying in the coffers of the Bank" (1847 evidence); the rest of the row is illustrative',
        description = 'ILLUSTRATIVE magnitudes, not Ch. 28: £20m outstanding, £14m coin function, £4m capital transfer. Marx rejects the split itself as a distinction between currency and capital; the same money is equally currency in both functions. Only the £8m reserve is his (1847 evidence).'
    WHERE id = '5eed000000000000002800'
      AND name = 'Bank of England 1844';

UPDATE currency_observations
    SET name = 'Illustrative capital-transfer-dominant system (not in Ch. 28)',
        reserve_description = 'illustrative minimal metallic reserve',
        description = 'ILLUSTRATIVE magnitudes, not Ch. 28: capital-transfer function exceeds the coin function. The chapter contains no Scottish figures; the former "£100 Scottish = £420 English" is not Marx''s. Marx cautions that the split between currency and capital is not a real distinction.'
    WHERE id = '5eed000000000000002801'
      AND name = 'Scottish Banking System — Credit Velocity';

-- +goose Down
UPDATE currency_observations
    SET name = 'Bank of England 1844',
        reserve_description = 'Bank of England Banking Department reserve 1844',
        description = 'Bank Charter Act 1844: £20m notes outstanding; £8m reserve; coin function dominates (retail/wage payments); capital transfers handled via bills and book entries'
    WHERE id = '5eed000000000000002800'
      AND name = 'Illustrative bank of issue (reserve after the 1847 evidence)';

UPDATE currency_observations
    SET name = 'Scottish Banking System — Credit Velocity',
        reserve_description = 'Scottish bank metallic reserve, minimal due to credit velocity',
        description = 'Scottish credit system: high velocity reduces need for coin; £100 Scottish ≈ £420 English in circulation effect; capital-transfer function dominates'
    WHERE id = '5eed000000000000002801'
      AND name = 'Illustrative capital-transfer-dominant system (not in Ch. 28)';
