-- +goose Up

-- #526 (R-a665bf, R-5c0c83): piece-wage prices have always been stored in
-- farthings (the Ch. 21 seed's 6 per piece is 1½d.), but the columns were
-- named *_pence, the name Ch. 19/20 use for whole pence. The values are
-- unchanged; only the names now say the unit.
ALTER TABLE piece_wages RENAME COLUMN price_pence TO price_farthings;
ALTER TABLE sub_contracts
    RENAME COLUMN piece_rate_pence TO piece_rate_farthings,
    RENAME COLUMN assistant_rate_pence TO assistant_rate_farthings;
ALTER TABLE piece_price_points RENAME COLUMN price_pence TO price_farthings;

-- +goose Down

ALTER TABLE piece_price_points RENAME COLUMN price_farthings TO price_pence;
ALTER TABLE sub_contracts
    RENAME COLUMN assistant_rate_farthings TO assistant_rate_pence,
    RENAME COLUMN piece_rate_farthings TO piece_rate_pence;
ALTER TABLE piece_wages RENAME COLUMN price_farthings TO price_pence;
