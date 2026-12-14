-- +goose Up
-- #579 (R-8ef33f, R-6cf2f9, R-9ea2ab). Vol. III Ch. 34 and Ch. 35.
--
-- R-8ef33f. Seed 3402 (Nov 1857, Act suspended) now carries the figures of
-- Ch. 35: "From November 13 to 30, 1857, a daily average of £488,830 above this
-- maximum was circulating ... The legal maximum was at that time £14,475,000,
-- plus the amount of metal reserve in the vaults of the Bank." unbacked_limit
-- becomes 1,447,500,000 decimal pence, so max_notes (= gold_backing +
-- unbacked_limit) becomes 2,847,500,000. notes_beyond_max (48,883,000 = £488,830)
-- was already right; the description misstated it as £48,883 and claimed the
-- crisis abated without the suspension being exercised in full, which the text
-- contradicts. gold_backing is the metal reserve, a variable; the text gives
-- none for November 1857, so the 1,400,000,000 held on rows 3400-3402 is
-- ILLUSTRATIVE and the descriptions say so. The £14m fiduciary limit of rows
-- 3400 and 3401 is in the text (Ch. 35: "the limitation of £14,000,000").
--
-- R-6cf2f9. Seeds 3500 (BoE Nov 1857, 800,000,000) and 3501 (the "1844 baseline"
-- 1,400,000,000, which is the fiduciary limit and not a gold stock) are
-- relabelled illustrative. Seeds 3502 and 3503 add the metal reserve of the
-- Bank of England from the text: £15,066,691 on 1 January 1847 and £11,595,535
-- on 5 March 1847. Seed 3510 (-150 bp, "October 1847") is replaced by Marx's
-- Hamburg quotations against the par of 13 marks banco 10.5 shillings: 13.10
-- on 1 January 1847 (seed 3512, -23 bp) and 13.9¼ on 5 March (seed 3510, -57
-- bp); a mark banco is taken as 16 shillings, which the text does not state.
--
-- R-9ea2ab. Seed 3511 inverted the direction of the East India tribute. It is
-- relabelled for 1855: the balance in India's favour (£2,250,000) was more than
-- liquidated by £3,250,000 of India House drafts, leaving £1,000,000 of
-- surplus, "a tribute levied on India"; tribute for which no equivalent is
-- returned does not affect the rates of exchange, so deviation_bp is 0.
--
-- Every UPDATE is guarded on the 00068/00070 values; an edited row is left alone.
UPDATE `note_issue_constraints`
    SET `unbacked_limit` = 1447500000,
        `max_notes` = 2847500000,
        `description` = 'Commercial crisis of 1857: Bank Act 1844 suspended by Treasury letter on 12 November. From 13 to 30 November a daily average of £488,830 above the legal maximum circulated; the maximum was £14,475,000 plus the metal reserve in the vaults of the Bank (Ch. 35). The gold backing of this row is illustrative.'
    WHERE `id` = '5eed000000000000003402'
      AND `unbacked_limit` = 1400000000
      AND `max_notes` = 2800000000;

UPDATE `note_issue_constraints`
    SET `description` = 'Bank Charter Act 1844 enacted: Issue Department limited to £14m fiduciary (unbacked) notes; additional notes require gold backing. The gold backing, and so the maximum of £28m, is illustrative: the metal reserve is a variable. Currency School doctrine institutionalised.'
    WHERE `id` = '5eed000000000000003400'
      AND `max_notes` = 2800000000;

UPDATE `note_issue_constraints`
    SET `description` = 'Commercial crisis of 1847: Act remains formally in force but Treasury prepares suspension letter. Gold drain accompanies high interest rates, not high commodity prices, empirically challenging the Currency Principle. The gold backing is illustrative.'
    WHERE `id` = '5eed000000000000003401'
      AND `max_notes` = 2800000000;

UPDATE `gold_reserves`
    SET `description` = 'Illustrative reserve: Ch. 35 gives no metal reserve for November 1857. Context: the crisis that led to suspension of the Bank Act 1844.'
    WHERE `id` = '5eed000000000000003500'
      AND `amount` = 800000000;

UPDATE `gold_reserves`
    SET `name` = 'Illustrative reserve at the 1844 Act baseline',
        `description` = 'Illustrative: the £14m of the 1844 Act is the fiduciary limit, not a gold stock.'
    WHERE `id` = '5eed000000000000003501'
      AND `name` = 'BoE Gold Reserve 1844 Act Baseline';

INSERT INTO `gold_reserves` (`id`, `name`, `amount`, `description`, `created_at`) VALUES
('5eed000000000000003502', 'BoE metal reserve 1 January 1847', 1506669100, 'The metal reserve of the Bank was £15,066,691; interest rate 3½%; Hamburg 13.10 (Ch. 35).', '1847-01-01 00:00:00.000000'),
('5eed000000000000003503', 'BoE metal reserve 5 March 1847', 1159553500, 'The metal reserve had fallen to £11,595,535; discount 4%; Hamburg 13.9¼ (Ch. 35). The drain of gold continued.', '1847-03-05 00:00:00.000000');

UPDATE `rates_of_exchange`
    SET `name` = 'London-Hamburg 5 March 1847 (13.9¼)',
        `deviation_bp` = -57,
        `description` = 'Hamburg three months'' exchange fell to 13.9¼ against a par of 13 marks banco 10.5 shillings (Ch. 35); about 0.57% below par, taking the mark banco as 16 shillings.',
        `created_at` = '1847-03-05 00:00:00.000000'
    WHERE `id` = '5eed000000000000003510'
      AND `deviation_bp` = -150;

INSERT INTO `rates_of_exchange` (`id`, `name`, `deviation_bp`, `description`, `created_at`) VALUES
('5eed000000000000003512', 'London-Hamburg 1 January 1847 (13.10)', -23, 'Hamburg three months'' exchange 13.10 against a par of 13 marks banco 10.5 shillings (Ch. 35); about 0.23% below par, taking the mark banco as 16 shillings.', '1847-01-01 00:00:00.000000');

UPDATE `rates_of_exchange`
    SET `name` = 'London-India 1855: tribute offsets India''s trade surplus',
        `deviation_bp` = 0,
        `description` = 'In 1855 the balance in India''s favour (£2,250,000) was more than liquidated by £3,250,000 of India House drafts, leaving £1,000,000 of surplus: a tribute levied on India, flowing to England without an equivalent return. Such tribute does not affect the rates of exchange (Ch. 35).',
        `created_at` = '1855-06-01 00:00:00.000000'
    WHERE `id` = '5eed000000000000003511'
      AND `deviation_bp` = -200;

-- +goose Down
UPDATE `rates_of_exchange`
    SET `name` = 'London-India 1850s Adverse Drain',
        `deviation_bp` = -200,
        `description` = 'London-India exchange rate in the 1850s: persistent adverse balance from unilateral tribute payments and commodity imports produced a sustained gold drain of -200 basis points below par.',
        `created_at` = '1857-06-01 00:00:00.000000'
    WHERE `id` = '5eed000000000000003511'
      AND `deviation_bp` = 0;

DELETE FROM `rates_of_exchange` WHERE `id` = '5eed000000000000003512';

UPDATE `rates_of_exchange`
    SET `name` = 'London-Hamburg 1847 Unfavourable',
        `deviation_bp` = -150,
        `description` = 'London-Hamburg exchange rate in October 1847: adverse balance of payments driven by corn imports and railway speculation produced an unfavourable rate of -150 basis points below par.',
        `created_at` = '1847-10-15 00:00:00.000000'
    WHERE `id` = '5eed000000000000003510'
      AND `deviation_bp` = -57;

DELETE FROM `gold_reserves` WHERE `id` IN ('5eed000000000000003502', '5eed000000000000003503');

UPDATE `gold_reserves`
    SET `name` = 'BoE Gold Reserve 1844 Act Baseline',
        `description` = 'Bank of England gold reserve at the time of the Bank Charter Act 1844, forming the baseline for the fiduciary issue calculation.'
    WHERE `id` = '5eed000000000000003501'
      AND `name` = 'Illustrative reserve at the 1844 Act baseline';

UPDATE `gold_reserves`
    SET `description` = 'Bank of England gold reserve in November 1857 during the crisis that led to suspension of the Bank Act 1844.'
    WHERE `id` = '5eed000000000000003500'
      AND `amount` = 800000000;

UPDATE `note_issue_constraints`
    SET `description` = 'Commercial crisis of 1847: Act remains formally in force but Treasury prepares suspension letter. Gold drain accompanies high interest rates, not high commodity prices — empirically challenging the Currency Principle.'
    WHERE `id` = '5eed000000000000003401';

UPDATE `note_issue_constraints`
    SET `description` = 'Bank Charter Act 1844 enacted: Issue Department limited to £14m fiduciary (unbacked) notes; additional notes require 100% gold backing. Total statutory maximum £28m. Currency School doctrine institutionalised.'
    WHERE `id` = '5eed000000000000003400';

UPDATE `note_issue_constraints`
    SET `unbacked_limit` = 1400000000,
        `max_notes` = 2800000000,
        `description` = 'Commercial crisis of 1857: Bank Act 1844 suspended by Treasury letter on 12 November. Bank authorised to issue notes beyond the £28m statutory maximum; £48,883 in excess notes actually issued before crisis abated without the suspension being exercised in full.'
    WHERE `id` = '5eed000000000000003402'
      AND `unbacked_limit` = 1447500000;
