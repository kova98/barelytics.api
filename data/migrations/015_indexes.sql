-- +goose Up
-- +goose StatementBegin

CREATE INDEX idx_events_type_timestamp
    ON events(type, timestamp, domain);

CREATE INDEX idx_events_client_session_ts_desc
    ON events (client_id, session_id, timestamp DESC);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX idx_events_type_timestamp;
DROP INDEX idx_events_client_session_ts_desc
-- +goose StatementEnd
