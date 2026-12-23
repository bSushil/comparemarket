-- +goose Up
SELECT 'up SQL query';
ALTER TABLE users ADD COLUMN deleted_at TIMESTAMP NULL DEFAULT NULL after updated_at;

-- +goose Down
SELECT 'down SQL query';
ALTER TABLE users DROP COLUMN deleted_at;
