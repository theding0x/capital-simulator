-- +goose Up
-- R-f901cd (#582): two Ch. 27 enclosure seeds carried invented figures.
--   * ...2701 (1450-1540, 500,000 acres, 40,000 displaced) has no counterpart
--     in Marx's text: removed.
--   * ...2702 (1760-1820, 3,000,000 acres, 150,000 displaced) is replaced by
--     Marx's own 3,511,770 acres of common land stolen 1801-1831 (Ch. 27
--     l.43); the displaced population is unstated, so 0.
-- Sutherland (...2703) is already Marx's: 794,000 acres, 15,000 inhabitants.
DELETE FROM enclosure_events WHERE id = '5eed000000000000002701';

UPDATE enclosure_events
   SET period = '1801–1831',
       acres_enclosed = 3511770,
       population_displaced = 0
 WHERE id = '5eed000000000000002702';

-- +goose Down
UPDATE enclosure_events
   SET period = '1760–1820',
       acres_enclosed = 3000000,
       population_displaced = 150000
 WHERE id = '5eed000000000000002702';

INSERT INTO enclosure_events
    (id, period, acres_enclosed, population_displaced, beneficiary, created_at)
VALUES
    ('5eed000000000000002701', '1450–1540', 500000, 40000, 'landed gentry', NOW(6));
