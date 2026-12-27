-- +goose Up
-- R-a4b388: the scenario series models attraction only (no repulsion), so
-- nobody is displaced by machinery in it. The seed name must not say so.
UPDATE general_law_scenarios
   SET name = '§2 Rising OC — demand for labour lags capital (no repulsion)'
 WHERE id = '5eed000000000000002502';

-- +goose Down
UPDATE general_law_scenarios
   SET name = '§2 Rising OC — reserve army swells as machinery displaces labour'
 WHERE id = '5eed000000000000002502';
