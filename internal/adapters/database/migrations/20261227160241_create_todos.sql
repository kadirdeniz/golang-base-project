-- +goose Up
CREATE TABLE todos (
    id           uuid        PRIMARY KEY,
    title        text        NOT NULL,
    completed_at timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE todos;
