-- +goose Up
-- The most bytes the user's files and trash may take. NULL means no limit.
ALTER TABLE users ADD COLUMN storage_limit_bytes BIGINT CHECK (storage_limit_bytes > 0);

-- +goose Down
ALTER TABLE users DROP COLUMN storage_limit_bytes;
