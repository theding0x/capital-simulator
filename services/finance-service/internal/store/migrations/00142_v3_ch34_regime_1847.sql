-- +goose Up
-- #582 (R-4af464). Vol. III Ch. 34. Marx (text l.344-347) records that the Bank
-- Act was suspended in 1847 as well as in 1857: seed 3401 (Crisis of 1847) was
-- seeded as regime 2 (Act in force) with a description claiming the Act
-- remained formally in force. It is regime 3 (suspended). The gold backing
-- stays illustrative. Guarded on the 00068/00139 values.
UPDATE `note_issue_constraints`
    SET `regime` = 3,
        `name` = 'Crisis of 1847 — Act suspended',
        `description` = 'Commercial crisis of 1847: the Bank Act 1844 was suspended by Treasury letter in 1847 as it was again in 1857 (Ch. 34). Gold drain accompanies high interest rates, not high commodity prices, empirically challenging the Currency Principle. The gold backing is illustrative.'
    WHERE `id` = '5eed000000000000003401'
      AND `regime` = 2;

-- +goose Down
UPDATE `note_issue_constraints`
    SET `regime` = 2,
        `name` = 'Crisis of 1847 — Act in force',
        `description` = 'Commercial crisis of 1847: Act remains formally in force but Treasury prepares suspension letter. Gold drain accompanies high interest rates, not high commodity prices, empirically challenging the Currency Principle. The gold backing is illustrative.'
    WHERE `id` = '5eed000000000000003401'
      AND `regime` = 3;
