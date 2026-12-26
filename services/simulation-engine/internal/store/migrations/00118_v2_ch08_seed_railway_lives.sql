-- +goose Up
-- Vol. II Ch. 8 §II — the seeded railway takes the lifetimes Marx reports:
-- iron rails "did not exceed an average of 20 years"; steel rails "cost about
-- twice as much as iron rails but which last more than twice as long";
-- wooden sleepers 12 to 15 years (all renewed in 12½ on the Belgian lines); the
-- locomotive about 10 to 12. Earthworks take the century first supposed for the
-- road. 42 years and 11 years are points chosen within those ranges, and the
-- pence are illustrative apart from the 2 : 1 of steel to iron.
-- One year = 525,600 minutes.
UPDATE fixed_capital_subcomponents SET name = 'Iron rails', service_life_minutes = 10512000
 WHERE id = '5eed00000000000008u1' AND name = 'Rails' AND service_life_minutes = 1051200;
UPDATE fixed_capital_subcomponents SET service_life_minutes = 6570000
 WHERE id = '5eed00000000000008u2' AND service_life_minutes = 4204800;
UPDATE fixed_capital_subcomponents SET service_life_minutes = 52560000
 WHERE id = '5eed00000000000008u3' AND service_life_minutes = 42048000;

INSERT INTO fixed_capital_subcomponents (id, fixed_capital_item_id, name, pence, service_life_minutes, wear_model, last_replaced_at) VALUES
('5eed00000000000008u4', '5eed00000000000008f2', 'Steel rails', 200000, 22075200, 'linear', '1867-01-01 00:00:00.000'),
('5eed00000000000008u5', '5eed00000000000008f2', 'Locomotive',  100000, 5781600,  'linear', '1867-01-01 00:00:00.000');

UPDATE fixed_capital_items
   SET description = 'British railway, mid-1860s', pence_purchased = 700000, service_life_minutes = 52560000
 WHERE id = '5eed00000000000008f2' AND pence_purchased = 400000 AND service_life_minutes = 4204800;
UPDATE sinking_funds_for_items SET target_pence = 700000
 WHERE id = '5eed00000000000008s2' AND target_pence = 400000;
UPDATE capital_components SET pence = 700000
 WHERE id = '5eed00000000000008c4' AND pence = 400000;

-- +goose Down
UPDATE capital_components SET pence = 400000
 WHERE id = '5eed00000000000008c4' AND pence = 700000;
UPDATE sinking_funds_for_items SET target_pence = 400000
 WHERE id = '5eed00000000000008s2' AND target_pence = 700000;
UPDATE fixed_capital_items
   SET description = 'Railway rolling stock — British railway fixture', pence_purchased = 400000, service_life_minutes = 4204800
 WHERE id = '5eed00000000000008f2' AND pence_purchased = 700000 AND service_life_minutes = 52560000;
DELETE FROM fixed_capital_subcomponents WHERE id IN ('5eed00000000000008u4', '5eed00000000000008u5');
UPDATE fixed_capital_subcomponents SET name = 'Rails', service_life_minutes = 1051200
 WHERE id = '5eed00000000000008u1' AND name = 'Iron rails' AND service_life_minutes = 10512000;
UPDATE fixed_capital_subcomponents SET service_life_minutes = 4204800
 WHERE id = '5eed00000000000008u2' AND service_life_minutes = 6570000;
UPDATE fixed_capital_subcomponents SET service_life_minutes = 42048000
 WHERE id = '5eed00000000000008u3' AND service_life_minutes = 52560000;
