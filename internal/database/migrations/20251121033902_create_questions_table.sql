-- +goose Up
-- +goose StatementBegin
CREATE TABLE questions (
  id INT PRIMARY KEY,
  text TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE questions;
-- +goose StatementEnd
