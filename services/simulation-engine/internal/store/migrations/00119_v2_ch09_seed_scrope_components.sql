-- +goose Up
-- Vol. II Ch. 9 §5 — Scrope's $50,000 as the text splits it: $25,000 turned once
-- in ten years, $12,500 once in two, $12,500 twice a year. (The quoted "6,500"
-- for the second is a slip for 6,250: the total given is $33,750.)
UPDATE component_turnover_contributions
   SET advanced_pence = 2500000, turnover_number_bp = 1000, annual_return_pence = 250000
 WHERE id = '5eed00000000000000090012' AND advanced_pence = 2000000 AND turnover_number_bp = 1000;
UPDATE component_turnover_contributions
   SET kind = 'fixed', advanced_pence = 1250000, turnover_number_bp = 5000, annual_return_pence = 625000
 WHERE id = '5eed00000000000000090013' AND advanced_pence = 2000000 AND turnover_number_bp = 10000;
UPDATE component_turnover_contributions
   SET advanced_pence = 1250000, turnover_number_bp = 20000, annual_return_pence = 2500000
 WHERE id = '5eed00000000000000090014' AND advanced_pence = 1000000 AND turnover_number_bp = 11750;

-- +goose Down
UPDATE component_turnover_contributions
   SET advanced_pence = 2000000, turnover_number_bp = 1000, annual_return_pence = 200000
 WHERE id = '5eed00000000000000090012' AND advanced_pence = 2500000 AND turnover_number_bp = 1000;
UPDATE component_turnover_contributions
   SET kind = 'circulating', advanced_pence = 2000000, turnover_number_bp = 10000, annual_return_pence = 2000000
 WHERE id = '5eed00000000000000090013' AND advanced_pence = 1250000 AND turnover_number_bp = 5000;
UPDATE component_turnover_contributions
   SET advanced_pence = 1000000, turnover_number_bp = 11750, annual_return_pence = 1175000
 WHERE id = '5eed00000000000000090014' AND advanced_pence = 1250000 AND turnover_number_bp = 20000;
