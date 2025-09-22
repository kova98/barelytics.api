-- +goose Up
-- +goose StatementBegin
CREATE TABLE replay (
    id SERIAL PRIMARY KEY,
    session_id UUID NOT NULL,
    client_id UUID NOT NULL,
    timestamp TIMESTAMP NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE replay;
-- +goose StatementEnd 
     