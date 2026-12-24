-- +goose Up
UPDATE exchanges SET settled_at = created_at WHERE settled_at IS NULL;

-- +goose Down
UPDATE exchanges SET settled_at = NULL;
