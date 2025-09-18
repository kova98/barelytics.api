-- +goose Up
-- +goose StatementBegin
ALTER TABLE views
ADD COLUMN type text DEFAULT 'page_view',
ADD COLUMN name text,
ADD COLUMN client_id uuid;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE views
DROP COLUMN type,
DROP COLUMN name,
DROP COLUMN client_id;
-- +goose StatementEnd 
     