-- +goose Up
-- Gost's permissions replace the template's examples. root_access passes every check, and manage_users opens the users
-- page. The seeder adds the roles and permissions, so on a fresh database these statements change nothing.
UPDATE permissions SET name = 'root_access', description = 'Root level access', updated_at = NOW()
WHERE name = 'system:superadmin';

DELETE FROM permissions
WHERE name IN ('users:read', 'users:write', 'users:delete', 'data:read', 'data:write', 'data:delete', 'admin:access');

INSERT INTO permissions (name, description)
SELECT 'manage_users', 'Manage users and their storage limits'
WHERE EXISTS (SELECT 1 FROM roles WHERE name = 'admin');

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
WHERE r.name = 'admin' AND p.name = 'manage_users';

-- +goose Down
DELETE FROM permissions WHERE name = 'manage_users';

UPDATE permissions SET name = 'system:superadmin', description = 'Bypass all permission checks (root access)',
    updated_at = NOW()
WHERE name = 'root_access';
