-- +goose Up
-- +goose StatementBegin
ALTER TABLE events ADD COLUMN domain TEXT NOT NULL DEFAULT '';

-- Populate domain from existing URLs
UPDATE events
SET domain = split_part(split_part(url, '://', 2), '/', 1)
WHERE url IS NOT NULL AND url != '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE events DROP COLUMN domain;
-- +goose StatementEnd
