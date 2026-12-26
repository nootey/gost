-- name: GetUserByEmail :one
-- Ignores case. Old accounts can differ only in case, so an exact match comes first.
SELECT * FROM users
WHERE LOWER(email) = LOWER(sqlc.arg('email')::text) AND deleted_at IS NULL
ORDER BY (email = sqlc.arg('email')::text) DESC, id
    LIMIT 1;

-- name: CreateUser :one
INSERT INTO users (email, password, display_name, role_id)
VALUES ($1, $2, $3, $4)
    RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetDefaultRole :one
SELECT * FROM roles
WHERE is_default = true
    LIMIT 1;

-- name: ConfirmUserEmail :exec
UPDATE users SET email_confirmed = NOW(), updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: UpdateUserPassword :exec
UPDATE users SET password = $2, updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: SetStorageLimit :one
-- A null limit removes it. A root user, whose role has root_access, stays out, like in the users list: no admin
-- manages it.
UPDATE users SET storage_limit_bytes = sqlc.narg(storage_limit_bytes), updated_at = NOW()
WHERE users.id = sqlc.arg(id)
  AND users.deleted_at IS NULL
  AND NOT EXISTS (
    SELECT 1 FROM role_permissions rp
    JOIN permissions p ON p.id = rp.permission_id
    WHERE rp.role_id = users.role_id
      AND p.name = 'root_access'
  )
RETURNING *;

-- name: ListLimitedUsers :many
-- The users with a storage limit who are not deleted. Root never has one: SetStorageLimit leaves it out.
SELECT * FROM users
WHERE deleted_at IS NULL AND storage_limit_bytes IS NOT NULL;

-- name: GetUserSettings :one
SELECT * FROM user_settings
WHERE user_id = $1;

-- name: SaveUserSettings :one
INSERT INTO user_settings (user_id, sort_favorites_first, sort_folders_first, show_hidden, show_extensions, use_24_hour_clock)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (user_id) DO UPDATE SET
    sort_favorites_first = EXCLUDED.sort_favorites_first,
    sort_folders_first = EXCLUDED.sort_folders_first,
    show_hidden = EXCLUDED.show_hidden,
    show_extensions = EXCLUDED.show_extensions,
    use_24_hour_clock = EXCLUDED.use_24_hour_clock,
    updated_at = NOW()
RETURNING *;
