-- +goose Up
-- Ch. 51 names no commercial crises or dates (#611 R-883752). The crisis meant
-- is the one in which "the specific historical form is discarded and makes way
-- for a higher one", disclosed by the depth and breadth of the contradictions.
UPDATE `productive_force_contradictions`
    SET `crisis_signal` = 'the depth and breadth of the contradictions between the distribution relations, with their production relations, and the productive forces'
    WHERE `id` = '5eed000000000000005105' AND `crisis_signal` = 'commercial and industrial crises (1825, 1847, 1857)';

-- +goose Down
UPDATE `productive_force_contradictions`
    SET `crisis_signal` = 'commercial and industrial crises (1825, 1847, 1857)'
    WHERE `id` = '5eed000000000000005105' AND `crisis_signal` = 'the depth and breadth of the contradictions between the distribution relations, with their production relations, and the productive forces';
