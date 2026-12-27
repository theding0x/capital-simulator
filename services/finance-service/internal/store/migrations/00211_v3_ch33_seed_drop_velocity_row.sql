-- +goose Up
-- #630 (R-d149a0). Seed 3301 is an illustrative velocity example, not a
-- clearing-house settlement: Ch. 33 separates balancing claims from the velocity
-- of money passing through successive payments. Stored here it reported £8,000 of
-- claims crossed out where every payment was made with the note.
-- EffectiveMoneySupply models velocity. An edited row is left alone.
DELETE FROM clearing_house_settlements
    WHERE id = '5eed000000000000003301'
      AND name = 'Illustrative velocity example (not in Ch. 33)';

-- +goose Down
INSERT IGNORE INTO clearing_house_settlements
    (id, name, description, total_claims, money_used, net_balance, created_at)
VALUES
    ('5eed000000000000003301',
     'Illustrative velocity example (not in Ch. 33)',
     'An illustrative velocity example, not a clearing-house settlement and not in Ch. 33: a £1 note passes through nine hands in a week, so the effective supply is nine times the note stock. Stored in this table for lack of a velocity entity.',
     900000,
     100000,
     100000,
     '1845-01-02 00:00:00.000000');
