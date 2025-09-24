-- +goose Up
-- +goose StatementBegin
ALTER TABLE replays
ADD COLUMN country TEXT NOT NULL DEFAULT '',
ADD COLUMN browser TEXT NOT NULL DEFAULT '',
ADD COLUMN os TEXT NOT NULL DEFAULT '',
ADD COLUMN device TEXT NOT NULL DEFAULT '',
ADD COLUMN user_id UUID;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE replays
DROP COLUMN country,
DROP COLUMN browser,
DROP COLUMN os,
DROP COLUMN device,
DROP COLUMN user_id;
-- +goose StatementEnd 
     