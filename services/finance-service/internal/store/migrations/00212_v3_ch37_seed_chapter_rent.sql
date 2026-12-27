-- +goose Up
-- Vol. III Ch. 37 (#631). The seeded rent is now the chapter's own figure, "an
-- annual ground-rent of £200", at £1 = 2,400 labour-minutes. The chapter states
-- no capital advanced and names no landlord or farm: the £1,000 advance, the
-- landowner and the parcel are illustrative.
UPDATE `ground_rents` SET `amount_labour_minutes` = 480000
    WHERE `id` = '5eed000000000000003703' AND `amount_labour_minutes` = 2400;
UPDATE `agricultural_capitalists` SET `capital_advanced` = 2400000
    WHERE `id` = '5eed000000000000003702' AND `capital_advanced` = 4800;
UPDATE `landowners` SET `name` = 'Illustrative landowner'
    WHERE `id` = '5eed000000000000003701' AND `name` = 'Duke of Sutherland';
UPDATE `land_parcels` SET `location` = 'Illustrative capitalist tenant-farm (Grade D)'
    WHERE `id` = '5eed000000000000003700' AND `location` = 'Norfolk capitalist tenant-farm (Grade D)';

-- +goose Down
UPDATE `land_parcels` SET `location` = 'Norfolk capitalist tenant-farm (Grade D)'
    WHERE `id` = '5eed000000000000003700' AND `location` = 'Illustrative capitalist tenant-farm (Grade D)';
UPDATE `landowners` SET `name` = 'Duke of Sutherland'
    WHERE `id` = '5eed000000000000003701' AND `name` = 'Illustrative landowner';
UPDATE `agricultural_capitalists` SET `capital_advanced` = 4800
    WHERE `id` = '5eed000000000000003702' AND `capital_advanced` = 2400000;
UPDATE `ground_rents` SET `amount_labour_minutes` = 2400
    WHERE `id` = '5eed000000000000003703' AND `amount_labour_minutes` = 480000;
