-- +goose Up
-- Vol. II Ch. 13. The seeded natural-process periods state their production
-- span (the figure already in their production-labour gap), and the industry
-- benchmarks take the chapter spec's days. The day counts are illustrative:
-- Marx gives the natural spans, not these labour-day splits.
UPDATE working_periods SET production_days_count = 365   WHERE id = '5eed000000000000001301';
UPDATE working_periods SET production_days_count = 365   WHERE id = '5eed000000000000001302';
UPDATE working_periods SET production_days_count = 1095  WHERE id = '5eed000000000000001303';
UPDATE working_periods SET production_days_count = 18250 WHERE id = '5eed000000000000001304';
UPDATE working_periods SET production_days_count = 30    WHERE id = '5eed000000000000001305';
UPDATE working_periods SET production_days_count = 180   WHERE id = '5eed000000000000001306';

-- ratio_basis_points = 10000 * labour_days / production_days, rounded half-up.
UPDATE natural_process_industries SET typical_production_days_count = 280, typical_labour_days_count = 30, ratio_basis_points = 1071 WHERE id = '5eed000000000000001340';
UPDATE natural_process_industries SET typical_production_days_count = 60,  typical_labour_days_count = 5,  ratio_basis_points = 833  WHERE id = '5eed000000000000001342';
UPDATE natural_process_industries SET typical_production_days_count = 365, typical_labour_days_count = 5,  ratio_basis_points = 137  WHERE id = '5eed000000000000001343';
UPDATE natural_process_industries SET typical_production_days_count = 14,  typical_labour_days_count = 3,  ratio_basis_points = 2143 WHERE id = '5eed000000000000001344';

-- +goose Down
UPDATE working_periods SET production_days_count = 0 WHERE id IN ('5eed000000000000001301','5eed000000000000001302','5eed000000000000001303','5eed000000000000001304','5eed000000000000001305','5eed000000000000001306');
UPDATE natural_process_industries SET typical_production_days_count = 280, typical_labour_days_count = 10,  ratio_basis_points = 357  WHERE id = '5eed000000000000001340';
UPDATE natural_process_industries SET typical_production_days_count = 365, typical_labour_days_count = 120, ratio_basis_points = 3287 WHERE id = '5eed000000000000001342';
UPDATE natural_process_industries SET typical_production_days_count = 21,  typical_labour_days_count = 14,  ratio_basis_points = 6666 WHERE id = '5eed000000000000001343';
UPDATE natural_process_industries SET typical_production_days_count = 30,  typical_labour_days_count = 3,   ratio_basis_points = 1000 WHERE id = '5eed000000000000001344';
