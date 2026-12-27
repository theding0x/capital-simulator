-- +goose Up
-- #630 (R-d4bcff, R-ab62ea). Seed 2900 turned Scotland's national currency
-- (£3m) and deposits (£27m) into one bank's cash and capital, and seed 2901's
-- figures are not in Ch. 29. Both rows keep their amounts and are labelled
-- illustrative; the chapter's own figures live in credit.DepositBase and
-- credit.IssueAccount.
UPDATE bank_capitals
    SET name = 'Illustrative bank (not Ch. 29 figures)',
        description = 'ILLUSTRATIVE: cash £3m and securities £24m are not a bank''s balance in Ch. 29. The £3m and £27m there are Scotland''s currency and bank deposits.'
    WHERE id = '5eed000000000000002900'
      AND name = 'Scottish Bank';

UPDATE bank_capitals
    SET name = 'Illustrative national bank (not Ch. 29 figures)',
        description = 'ILLUSTRATIVE magnitudes, not Ch. 29. The chapter''s Bank of England figures are £14m fiduciary limit plus £14m metal, £20m of notes in circulation and an £8m banking reserve.'
    WHERE id = '5eed000000000000002901'
      AND name = 'Bank of England';

-- +goose Down
UPDATE bank_capitals
    SET name = 'Scottish Bank',
        description = 'Cash £3m against £24m of securities; the greater part of bank capital is fictitious'
    WHERE id = '5eed000000000000002900'
      AND name = 'Illustrative bank (not Ch. 29 figures)';

UPDATE bank_capitals
    SET name = 'Bank of England',
        description = 'National bank: deep holdings of public securities over a coin reserve'
    WHERE id = '5eed000000000000002901'
      AND name = 'Illustrative national bank (not Ch. 29 figures)';
