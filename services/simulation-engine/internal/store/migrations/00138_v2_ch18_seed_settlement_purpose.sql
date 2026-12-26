-- +goose Up
-- Vol. II Ch. 18: record the purpose of each seeded flow between the
-- departments with InterDepartmentPurpose (#611, R-eb6358). I -> II buys
-- articles of consumption with I(v+s); II -> I buys means of production for IIc.
-- 00055 labelled both means of production.
UPDATE inter_department_settlements
    SET settlement_purpose = 'i_v_plus_s_to_ii_c'
    WHERE id = '5eed000000000000001807' AND settlement_purpose = 'means_of_production';

UPDATE inter_department_settlements
    SET settlement_purpose = 'ii_c_to_i_for_mp'
    WHERE id = '5eed000000000000001808' AND settlement_purpose = 'means_of_production';

-- +goose Down
UPDATE inter_department_settlements
    SET settlement_purpose = 'means_of_production'
    WHERE id = '5eed000000000000001807' AND settlement_purpose = 'i_v_plus_s_to_ii_c';

UPDATE inter_department_settlements
    SET settlement_purpose = 'means_of_production'
    WHERE id = '5eed000000000000001808' AND settlement_purpose = 'ii_c_to_i_for_mp';
