-- +goose Up
-- #630 (R-93a5f5). Vol. III Ch. 25, quoting Bosanquet (1842): "upwards of
-- £3,000,000 is settled through the Clearing House" every day, with "little
-- more than £200,000" of money. face_value is decimal pence, 100 to the pound,
-- so £3,000,000 is 300000000; the row held £3,000.
UPDATE `bills_of_exchange`
   SET `face_value` = 300000000,
       `description` = 'Clearing House, one day (Bosanquet, 1842): upwards of £3,000,000 settled with little more than £200,000 of money; maturity is symbolic'
 WHERE `id` = '5eed000000000000002501'
   AND `face_value` = 300000;

-- +goose Down
UPDATE `bills_of_exchange`
   SET `face_value` = 300000,
       `description` = '1840s clearing-house settlement: £3m settled with £200k actual money (symbolic)'
 WHERE `id` = '5eed000000000000002501'
   AND `face_value` = 300000000;
