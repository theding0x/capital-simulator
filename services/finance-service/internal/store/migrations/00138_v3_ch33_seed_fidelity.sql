-- +goose Up
-- #579 (R-158ff7, R-e5fa4d). Vol. III Ch. 33.
--
-- R-158ff7. None of the clearing-house figures occurs in Ch. 33 (the text
-- speaks of the clearing house qualitatively: the economy in the medium of
-- circulation "most highly developed in the clearing house", and money as a
-- means of payment "for merely settling balances"). Seed 3300 keeps its
-- magnitudes but is renamed and relabelled illustrative, and no longer says
-- that Marx cites them. Seed 3301, a "Scotland velocity-9 note" that the text
-- does not contain (Monday, nine hands, back on Saturday), was stored as a
-- clearing-house settlement although it is a velocity example. It is renamed
-- and its description says so; the row is kept, not deleted.
--
-- R-e5fa4d. net_balance is the balance settled in money, so it equals
-- money_used; what was crossed out (total_claims - money_used) is derived by
-- CancelledClaims() and is not stored. The guard total_claims - money_used
-- matches only rows still on the old meaning.
--
-- Each UPDATE is guarded on the 00066 values, so an edited row is left alone.
UPDATE `clearing_house_settlements`
    SET `net_balance` = `money_used`
    WHERE `id` IN ('5eed000000000000003300', '5eed000000000000003301')
      AND `net_balance` = `total_claims` - `money_used`;

UPDATE `clearing_house_settlements`
    SET `name` = 'Clearing house (illustrative magnitudes)',
        `description` = 'Bills of exchange falling due are set off in the clearing house; only the balance is settled in money, "for merely settling balances". The claims and the money are illustrative: Ch. 33 states no clearing-house totals.'
    WHERE `id` = '5eed000000000000003300'
      AND `name` = 'London Clearing House 1840s';

UPDATE `clearing_house_settlements`
    SET `name` = 'Illustrative velocity example (not in Ch. 33)',
        `description` = 'An illustrative velocity example, not a clearing-house settlement and not in Ch. 33: a £1 note passes through nine hands in a week, so the effective supply is nine times the note stock. Stored in this table for lack of a velocity entity.'
    WHERE `id` = '5eed000000000000003301'
      AND `name` = 'Scotland velocity-9 note';

-- +goose Down
UPDATE `clearing_house_settlements`
    SET `name` = 'Scotland velocity-9 note',
        `description` = 'A £1 banknote issued on Monday by a Scottish country bank passes through nine hands — grain merchant, maltster, brewer, innkeeper, etc. — and returns to its issuing bank on Saturday. The same note performs nine payments; the effective supply is 9× the actual note stock.'
    WHERE `id` = '5eed000000000000003301'
      AND `name` = 'Illustrative velocity example (not in Ch. 33)';

UPDATE `clearing_house_settlements`
    SET `name` = 'London Clearing House 1840s',
        `description` = 'Bills of exchange circulate among bankers and merchants; mutual claims cancel in the clearing house; only the net balance requires actual coin. Marx cites this as proof that money functions merely as means of payment and measurement of value — the bulk of transactions require no actual currency.'
    WHERE `id` = '5eed000000000000003300'
      AND `name` = 'Clearing house (illustrative magnitudes)';

UPDATE `clearing_house_settlements`
    SET `net_balance` = `total_claims` - `money_used`
    WHERE `id` IN ('5eed000000000000003300', '5eed000000000000003301')
      AND `net_balance` = `money_used`;
