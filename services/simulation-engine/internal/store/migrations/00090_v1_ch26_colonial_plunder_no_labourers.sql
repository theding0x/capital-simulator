-- +goose Up
-- R-44f336 (#582): the colonial plunder / slave-trade episode (Ch. 26) forms
-- capital but, as seeded, "expropriated" 5,000 labourers who are not shown
-- to be English pre-capitalist producers. Marx's colonial system dispossessed
-- no home labourers into the English market; the free-proletarian supply
-- comes from enclosure and church-property episodes. Set to 0 so the stage's
-- labourers_expropriated (55,000) counts only home dispossession.
UPDATE primitive_accumulations
   SET labourers_expropriated = 0
 WHERE id = '5eed000000000000002604';

-- +goose Down
UPDATE primitive_accumulations
   SET labourers_expropriated = 5000
 WHERE id = '5eed000000000000002604';
