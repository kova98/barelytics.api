-- +goose Up
-- +goose StatementBegin
CREATE TABLE views (
   id UUID PRIMARY KEY,
   session_id TEXT NOT NULL,
   url TEXT NOT NULL,
   referrer TEXT,
   user_agent TEXT,
   timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW(),
   target TEXT
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE views;
-- +goose StatementEnd 