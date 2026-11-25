-- +goose Up
CREATE INDEX idx_replays_client_session_timestamp
    ON replays (client_id, session_id, timestamp);

-- +goose Down
DROP INDEX idx_replays_client_session_timestamp;
