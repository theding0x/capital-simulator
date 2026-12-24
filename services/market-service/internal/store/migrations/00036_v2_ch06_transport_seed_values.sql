-- +goose Up
-- Ch. 6 §III: "Glass, which was formerly worth £11 per crate, is now worth only
-- £2" (240d to the pound).
UPDATE transport_legs SET origin_value_pence = 2640 WHERE id = '5eed000000000000060a01';
UPDATE transport_legs SET origin_value_pence = 480 WHERE id = '5eed000000000000060b01';

-- +goose Down
UPDATE transport_legs SET origin_value_pence = 0
    WHERE id IN ('5eed000000000000060a01', '5eed000000000000060b01');
