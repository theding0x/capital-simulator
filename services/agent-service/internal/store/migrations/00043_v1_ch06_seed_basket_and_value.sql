-- +goose Up
-- #526 (R-cef4a9, R-842658). Ch. 6 §5: "suppose that in this mass of
-- commodities requisite for the average day there are embodied 6 hours of
-- social labour, then there is incorporated daily in labour-power half a day's
-- average social labour". Mary (00007) already carries that value, 360
-- minutes; she now carries the basket it comes from. The item is Marx's own
-- aggregate, not an invented split.
UPDATE labour_workers
    SET subsistence_basket_json = '[{"name":"means of subsistence for the average day","snlt_minutes":360,"essential":true}]'
    WHERE id = '5eed00000000000000060001' AND labour_power_value_minutes = 360;

-- +goose Down
UPDATE labour_workers SET subsistence_basket_json = NULL
    WHERE id = '5eed00000000000000060001';
