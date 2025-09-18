-- +goose Up
-- +goose StatementBegin
CREATE TABLE goals (
    id UUID PRIMARY KEY,
    client_id UUID NOT NULL,
    name TEXT NOT NULL,
    events TEXT[] NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS goals;
-- +goose StatementEnd 