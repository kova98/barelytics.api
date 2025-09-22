-- +goose Up
-- +goose StatementBegin
CREATE TABLE replays (
    id SERIAL PRIMARY KEY,
    session_id UUID NOT NULL,
    client_id UUID NOT NULL,
    timestamp TIMESTAMPTZ NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE replays;
-- +goose StatementEnd 
     