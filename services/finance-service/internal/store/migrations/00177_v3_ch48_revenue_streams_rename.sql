-- +goose Up
-- Vol. III Ch. 48 (#611): these columns hold magnitudes of value, not rates in
-- basis points. NOT safe for an older revision still serving: it names the old
-- columns and will fail on this table until traffic has moved.
ALTER TABLE revenue_streams
    RENAME COLUMN apparent_revenue_bp TO apparent_revenue,
    RENAME COLUMN actual_source_bp TO actual_source;

-- +goose Down
ALTER TABLE revenue_streams
    RENAME COLUMN apparent_revenue TO apparent_revenue_bp,
    RENAME COLUMN actual_source TO actual_source_bp;
