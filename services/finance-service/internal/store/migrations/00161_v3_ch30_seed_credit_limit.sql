-- +goose Up
-- #596 (R-642772). The reserve of Ch. 30's first limit is that of the drawers
-- ("the wealth of the industrialists and merchants"), not the Bank of
-- England's, and the returns are the second limit. The return days are
-- ILLUSTRATIVE: the chapter states none. In the crisis the returns run late.
UPDATE real_capital_accumulations
    SET credit_limit_description = 'reserve capital of the drawing industrialists and merchants, and their returns',
        expected_return_days = 90, actual_return_days = 180
    WHERE id = '5eed000000000000003000'
      AND credit_limit_description = 'Bank of England banking reserve — the hard floor in a crisis';

UPDATE real_capital_accumulations SET expected_return_days = 90, actual_return_days = 90
    WHERE id = '5eed000000000000003001' AND expected_return_days = 0;

UPDATE real_capital_accumulations SET expected_return_days = 90, actual_return_days = 180
    WHERE id = '5eed000000000000003002' AND expected_return_days = 0;

-- +goose Down
UPDATE real_capital_accumulations
    SET credit_limit_description = 'Bank of England banking reserve — the hard floor in a crisis',
        expected_return_days = 0, actual_return_days = 0
    WHERE id = '5eed000000000000003000'
      AND credit_limit_description = 'reserve capital of the drawing industrialists and merchants, and their returns';

UPDATE real_capital_accumulations SET expected_return_days = 0, actual_return_days = 0
    WHERE id = '5eed000000000000003001' AND expected_return_days = 90 AND actual_return_days = 90;

UPDATE real_capital_accumulations SET expected_return_days = 0, actual_return_days = 0
    WHERE id = '5eed000000000000003002' AND expected_return_days = 90 AND actual_return_days = 180;
