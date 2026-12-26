-- +goose Up
-- Vol. II Ch. 17: record Marx's own answer on the seeded puzzle (#611,
-- R-6e7c79). The chapter answers the question; it does not leave it to
-- Chs. 20-21.
UPDATE realisation_puzzles
    SET puzzle_statement = 'Where does the money come from to realise the surplus-value? Marx answers in Ch. 17: the money needed to circulate commodities does not depend on whether their value was produced capitalistically, so "The problem itself therefore does not exist"; and it is the capitalist class itself that throws into circulation the money which realises its surplus-value. Chs. 20-21 carry this into the reproduction schemes.',
        resolved_in_chapter = 17
    WHERE surplus_circulation_id = '5eed0000000000001701' AND resolved_in_chapter = 20;

-- +goose Down
UPDATE realisation_puzzles
    SET puzzle_statement = 'Where does the money come from to realise the aggregate surplus-value of all capitalists? Each individual capitalist can identify buyers for their own output, but at the social level the total money required to purchase C'' seems to exceed what was advanced as M. The puzzle dissolves only when we treat total social capital as a whole — formally resolved in the reproduction schemes of Chs. 20-21.',
        resolved_in_chapter = 20
    WHERE surplus_circulation_id = '5eed0000000000001701' AND resolved_in_chapter = 17;
