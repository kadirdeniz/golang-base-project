-- +goose Up
ALTER TABLE todos ALTER COLUMN title TYPE text COLLATE "und-x-icu";
CREATE INDEX todos_created_at_id_idx ON todos (created_at, id);
CREATE INDEX todos_title_id_idx ON todos (title, id);

-- +goose Down
DROP INDEX todos_title_id_idx;
DROP INDEX todos_created_at_id_idx;
ALTER TABLE todos ALTER COLUMN title TYPE text COLLATE "default";
