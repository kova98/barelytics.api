-- +goose Up
-- +goose StatementBegin
ALTER TABLE views
ADD COLUMN device_os TEXT,
ADD COLUMN device_type TEXT,
ADD COLUMN device_browser TEXT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE views
DROP COLUMN device_os,
DROP COLUMN device_type,
DROP COLUMN device_browser;
-- +goose StatementEnd 
     