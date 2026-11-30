-- name: CreateUpload :exec
INSERT INTO uploads (id, user_id, size_bytes)
VALUES (sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(size_bytes));

-- name: DeleteUpload :exec
DELETE FROM uploads
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id);

-- name: DeleteUploads :exec
DELETE FROM uploads
WHERE id = ANY(sqlc.arg(ids)::text[]);

-- name: ListOldUploads :many
-- The uploads started more than age_hours ago. The sweep frees the ones whose upload files are gone.
SELECT * FROM uploads
WHERE created_at < NOW() - make_interval(hours => sqlc.arg(age_hours)::int)
ORDER BY id;

-- name: SumUploadBytes :one
-- The bytes the user's uploads in progress hold.
SELECT COALESCE(SUM(size_bytes), 0)::bigint FROM uploads
WHERE user_id = sqlc.arg(user_id);
