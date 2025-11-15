-- +goose Up
-- +goose StatementBegin
ALTER TABLE goals ADD COLUMN domain TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE goals DROP COLUMN domain;
-- +goose StatementEnd
