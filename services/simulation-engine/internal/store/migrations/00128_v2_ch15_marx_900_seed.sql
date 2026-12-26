-- Vol. II Ch. 15 §V: Marx's own figures, £900 of circulating capital (£720
-- materials, £180 wages), in pence at 100 to the pound. Each variant has its
-- own capital id because they are alternatives, not successive events. The
-- chapter gives no date; 1871 is illustrative. "Materials and wages" halving
-- is filed under means_of_production, the only column there is for one event.
--
-- Also adds the money-capital 00049's first fixture set free. The quotation
-- marks in 00049's comments are not Marx's words; applied migrations are not
-- edited.

-- +goose Up
-- §V: materials alone fall by one half: £900 to £540, £360 released.
INSERT INTO value_revolution_events
    (id, industrial_capital_id, affecting, direction_pence, occurred_at,
     basis_points_change, revalued_capital_pence)
VALUES ('5eed0000000000001521', '5eed0000000000001520', 'means_of_production', -36000, '1871-01-01 00:00:00.000000', -5000, 54000);
INSERT INTO revalued_capitals
    (id, value_revolution_event_id, industrial_capital_id, old_advance_pence, new_advance_pence, delta_pence)
VALUES ('5eed0000000000001522', '5eed0000000000001521', '5eed0000000000001520', 90000, 54000, -36000);
INSERT INTO money_capital_set_free (id, value_revolution_event_id, industrial_capital_id, amount_pence)
VALUES ('5eed0000000000001523', '5eed0000000000001521', '5eed0000000000001520', 36000);
INSERT INTO price_case_records (value_revolution_event_id, fall_case, rise_case)
VALUES ('5eed0000000000001521', 'same_scale', NULL);

-- §V: materials and wages fall by one half: £900 to £450.
INSERT INTO value_revolution_events
    (id, industrial_capital_id, affecting, direction_pence, occurred_at,
     basis_points_change, revalued_capital_pence)
VALUES ('5eed0000000000001531', '5eed0000000000001530', 'means_of_production', -45000, '1871-01-01 00:00:00.000000', -5000, 45000);
INSERT INTO revalued_capitals
    (id, value_revolution_event_id, industrial_capital_id, old_advance_pence, new_advance_pence, delta_pence)
VALUES ('5eed0000000000001532', '5eed0000000000001531', '5eed0000000000001530', 90000, 45000, -45000);
INSERT INTO money_capital_set_free (id, value_revolution_event_id, industrial_capital_id, amount_pence)
VALUES ('5eed0000000000001533', '5eed0000000000001531', '5eed0000000000001530', 45000);
INSERT INTO price_case_records (value_revolution_event_id, fall_case, rise_case)
VALUES ('5eed0000000000001531', 'same_scale', NULL);

-- §V: prices rise by one half: £900 to £1,350.
INSERT INTO value_revolution_events
    (id, industrial_capital_id, affecting, direction_pence, occurred_at,
     basis_points_change, revalued_capital_pence)
VALUES ('5eed0000000000001541', '5eed0000000000001540', 'means_of_production', 45000, '1871-01-01 00:00:00.000000', 5000, 135000);
INSERT INTO revalued_capitals
    (id, value_revolution_event_id, industrial_capital_id, old_advance_pence, new_advance_pence, delta_pence)
VALUES ('5eed0000000000001542', '5eed0000000000001541', '5eed0000000000001540', 90000, 135000, 45000);
INSERT INTO money_capital_tied_up (id, value_revolution_event_id, industrial_capital_id, amount_pence)
VALUES ('5eed0000000000001543', '5eed0000000000001541', '5eed0000000000001540', 45000);
INSERT INTO price_case_records (value_revolution_event_id, fall_case, rise_case)
VALUES ('5eed0000000000001541', NULL, 'additional_capital');

INSERT INTO money_capital_set_free (id, value_revolution_event_id, industrial_capital_id, amount_pence)
SELECT '5eed0000000000001511', value_revolution_event_id, industrial_capital_id, -delta_pence
FROM revalued_capitals
WHERE id = '5eed0000000000001503' AND delta_pence = -7200;

-- +goose Down
DELETE FROM money_capital_set_free WHERE id IN ('5eed0000000000001511', '5eed0000000000001523', '5eed0000000000001533');
DELETE FROM money_capital_tied_up WHERE id IN ('5eed0000000000001543');
DELETE FROM price_case_records WHERE value_revolution_event_id IN ('5eed0000000000001521', '5eed0000000000001531', '5eed0000000000001541');
DELETE FROM revalued_capitals WHERE id IN ('5eed0000000000001522', '5eed0000000000001532', '5eed0000000000001542');
DELETE FROM value_revolution_events WHERE id IN ('5eed0000000000001521', '5eed0000000000001531', '5eed0000000000001541');
