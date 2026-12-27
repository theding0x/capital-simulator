-- +goose Up
-- Ch. 33 (#614, R-2d470e, R-6f452b). The text gives 50,000 pounds and 300
-- persons for Peel and nothing else: every wage, price, acreage, labourer
-- count and number of years below is ILLUSTRATIVE.
UPDATE colonial_labour_markets
   SET colony = 'Swan River, 1829 (illustrative wage)'
 WHERE id = '5eed000000000000003301';
UPDATE colonial_labour_markets
   SET colony = 'Saint Domingo, 1700 (illustrative figures)'
 WHERE id = '5eed000000000000003302';

-- South Australia: price 2400d x 50 acres = 120000d, 50 years at 2400d saved
-- a year; replacements in 5 years; three land sales have funded three
-- replacements.
UPDATE colonial_labour_markets
   SET colony = 'South Australia, 1836 (illustrative figures)',
       price_per_acre_pence = 2400, desired_acres = 50, replacement_years = 5,
       land_sales_completed = 3, land_fund_pence = 360000, imported_labourers = 3
 WHERE id = '5eed000000000000003303';

-- Upper Canada: Ch. 33 quotes capitalists of Canada who could not begin long
-- operations "with labour which, we knew, would soon leave us". No sufficient
-- price is said to be in force there.
UPDATE colonial_labour_markets
   SET colony = 'Upper Canada, 1830s (illustrative figures)',
       wakefield_scheme_applied = 0, independence_years = 0, surplus_labour_extractable = 0
 WHERE id = '5eed000000000000003304';

-- +goose Down
UPDATE colonial_labour_markets
   SET colony = 'Upper Canada, 1830s',
       wakefield_scheme_applied = 1, independence_years = 8, surplus_labour_extractable = 1
 WHERE id = '5eed000000000000003304';
UPDATE colonial_labour_markets
   SET colony = 'South Australia, 1836',
       price_per_acre_pence = 0, desired_acres = 0, replacement_years = 0,
       land_sales_completed = 0, land_fund_pence = 0, imported_labourers = 0
 WHERE id = '5eed000000000000003303';
UPDATE colonial_labour_markets
   SET colony = 'Saint Domingo, 1700'
 WHERE id = '5eed000000000000003302';
UPDATE colonial_labour_markets
   SET colony = 'Swan River, 1829'
 WHERE id = '5eed000000000000003301';
