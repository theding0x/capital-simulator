-- +goose Up
-- #582: Marx (Ch. 27) names the clearing's beneficiary the Duchess of
-- Sutherland (Countess of Sutherland in her own right, wife of the Duke of
-- Sutherland, who held the estates); the seed said "Countess".
UPDATE enclosure_events
   SET beneficiary = 'Duchess of Sutherland'
 WHERE id = '5eed000000000000002703'
   AND beneficiary = 'Countess of Sutherland';

-- +goose Down
UPDATE enclosure_events
   SET beneficiary = 'Countess of Sutherland'
 WHERE id = '5eed000000000000002703'
   AND beneficiary = 'Duchess of Sutherland';
