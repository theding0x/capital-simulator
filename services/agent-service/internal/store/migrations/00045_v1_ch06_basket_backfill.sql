-- +goose Up
-- #526 (R-486fd9): from here on every worker carries the subsistence basket
-- its value of labour-power comes from (Worker.Validate refuses one without).
-- Workers created before that carry only the bare number, so each gets a
-- one-item basket equal to its stored value; no value changes.
--
-- The Ch. 19 seed worker (00015) holds Marx's own figure, 360 minutes, so it
-- gets the same item as Mary (00043): "6 hours of social labour" for the
-- average day [Ch. 6 §5]. Guarded on the seeded value.
UPDATE labour_workers
    SET subsistence_basket_json = JSON_ARRAY(JSON_OBJECT(
        'name', 'means of subsistence for the average day',
        'snlt_minutes', labour_power_value_minutes,
        'essential', CAST('true' AS JSON)))
    WHERE id = '5eed000000000000001900ff'
      AND labour_power_value_minutes = 360
      AND (subsistence_basket_json IS NULL OR JSON_LENGTH(subsistence_basket_json) = 0);

-- Every other worker without a basket (Tom in 00007, and any created through
-- the API before 00041) keeps its value as an unitemised item, named so that
-- it reads as carried over rather than as a figure from the text.
UPDATE labour_workers
    SET subsistence_basket_json = JSON_ARRAY(JSON_OBJECT(
        'name', 'means of subsistence (carried over, not itemised)',
        'snlt_minutes', labour_power_value_minutes,
        'essential', CAST('true' AS JSON)))
    WHERE subsistence_basket_json IS NULL OR JSON_LENGTH(subsistence_basket_json) = 0;

-- +goose Down
UPDATE labour_workers SET subsistence_basket_json = NULL
    WHERE id = '5eed000000000000001900ff'
      AND JSON_LENGTH(subsistence_basket_json) = 1
      AND JSON_UNQUOTE(JSON_EXTRACT(subsistence_basket_json, '$[0].name')) = 'means of subsistence for the average day';
UPDATE labour_workers SET subsistence_basket_json = NULL
    WHERE JSON_LENGTH(subsistence_basket_json) = 1
      AND JSON_UNQUOTE(JSON_EXTRACT(subsistence_basket_json, '$[0].name')) = 'means of subsistence (carried over, not itemised)';
