-- +goose Up
-- Points recorded before 00049 take the day-wage of the contract they were
-- repriced from (price x normal output of the immutable baseline).
UPDATE piece_price_points AS ppp
    JOIN piece_wages AS pw ON pw.agent_id = ppp.agent_id
    SET ppp.daily_wage_farthings = pw.price_farthings * pw.normal_output
    WHERE ppp.daily_wage_farthings = 0;

-- +goose Down
UPDATE piece_price_points SET daily_wage_farthings = 0;
