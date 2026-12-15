-- +goose Up
-- R-2279ba (#582): wage_statutes figures are halfpence (2 per penny), not
-- pence. Rename the columns to say so, and correct the two seeds:
--   * Statute of Labourers 1349: Marx records a tariff but quotes no figure,
--     so the ceiling is unstated (0), not the invented 24.
--   * 8 George II tailors: 2s. 7½d. = 31½d. = 63 halfpence (was 31 "pence").
ALTER TABLE wage_statutes RENAME COLUMN max_wage_pence TO max_wage_halfpence;
ALTER TABLE wage_statutes RENAME COLUMN min_wage_pence TO min_wage_halfpence;

UPDATE wage_statutes SET max_wage_halfpence = 0  WHERE id = '5eed000000000000002801';
UPDATE wage_statutes SET max_wage_halfpence = 63 WHERE id = '5eed000000000000002802';

-- +goose Down
UPDATE wage_statutes SET max_wage_halfpence = 24 WHERE id = '5eed000000000000002801';
UPDATE wage_statutes SET max_wage_halfpence = 31 WHERE id = '5eed000000000000002802';

ALTER TABLE wage_statutes RENAME COLUMN max_wage_halfpence TO max_wage_pence;
ALTER TABLE wage_statutes RENAME COLUMN min_wage_halfpence TO min_wage_pence;
