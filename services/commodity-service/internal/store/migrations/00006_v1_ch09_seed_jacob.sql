-- +goose Up
-- Corrects the Jacob's wheat (1815) seed from 00003 so it traces to Vol. I
-- Ch. 9 §1. Scale: 1s = 120 labour-minutes.
--
--   * c: "The sum of £3 19s. 0d., paid for seed and manure, is constant
--     capital". £3 19s. = 79s = 9,480 min. Marx puts it at zero only to find
--     the rate; the account records the capital as it stands.
--   * v: wages £3 10s. = 70s = 8,400 min (00003 stored 84,000).
--   * s: £3 11s. = 71s = 8,520 min (00003 stored 85,200).
--
-- s/v stays 71/70; c + v + s = £11.
UPDATE production_accounts SET constant = 9480, variable = 8400, surplus = 8520
    WHERE id = '5eed0000000000000009a103';

-- +goose Down
UPDATE production_accounts SET constant = 0, variable = 84000, surplus = 85200
    WHERE id = '5eed0000000000000009a103';
