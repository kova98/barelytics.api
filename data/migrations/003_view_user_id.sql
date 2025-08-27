-- +goose Up
-- +goose StatementBegin
ALTER TABLE views
ADD COLUMN user_id UUID;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE views
DROP COLUMN user_id;
-- +goose StatementEnd 