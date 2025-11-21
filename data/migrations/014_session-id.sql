-- +goose Up
-- +goose StatementBegin

ALTER TABLE events ADD COLUMN session_id_uuid uuid;
UPDATE events SET session_id_uuid = session_id::uuid;
ALTER TABLE events ALTER COLUMN session_id_uuid SET NOT NULL;
ALTER TABLE events DROP COLUMN session_id;
ALTER TABLE events RENAME COLUMN session_id_uuid TO session_id;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE events ADD COLUMN session_id_text text;
UPDATE events SET session_id_text = session_id::text;
ALTER TABLE events ALTER COLUMN session_id_text SET NOT NULL;
ALTER TABLE events DROP COLUMN session_id;
ALTER TABLE events RENAME COLUMN session_id_text TO session_id;

-- +goose StatementEnd
