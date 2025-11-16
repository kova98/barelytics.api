-- +goose Up
-- +goose StatementBegin
ALTER TABLE views RENAME TO events;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE events RENAME TO views;
-- +goose StatementEnd
