-- +goose Up
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_events_type_timestamp;

CREATE INDEX idx_events_type_timestamp
    ON events(client_id, type, timestamp, domain);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_events_type_timestamp;

CREATE INDEX idx_events_type_timestamp
    ON events(type, timestamp, domain);

-- +goose StatementEnd
