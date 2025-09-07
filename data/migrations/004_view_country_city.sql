-- +goose Up
-- +goose StatementBegin
ALTER TABLE views
ADD COLUMN city TEXT,
ADD COLUMN country TEXT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE views
DROP COLUMN city,
DROP COLUMN country;
-- +goose StatementEnd 
     