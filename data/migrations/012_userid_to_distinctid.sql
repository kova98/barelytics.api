-- +goose Up
-- +goose StatementBegin
ALTER TABLE events RENAME COLUMN user_id TO distinct_id;
ALTER TABLE replays RENAME COLUMN user_id TO distinct_id;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE events RENAME COLUMN distinct_id TO user_id;
ALTER TABLE replays RENAME COLUMN distinct_id TO user_id;
-- +goose StatementEnd
