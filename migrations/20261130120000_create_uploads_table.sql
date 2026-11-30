-- +goose Up
-- A chunked upload in progress. It holds its full length against the user's storage limit until it finishes, is
-- cancelled, or the upload sweep removes it. id is the tus upload id.
CREATE TABLE uploads (
    id VARCHAR(64) PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    size_bytes BIGINT NOT NULL CHECK (size_bytes > 0),
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- The space check adds up the user's uploads.
CREATE INDEX idx_uploads_user ON uploads(user_id);

-- +goose Down
DROP TABLE IF EXISTS uploads;
