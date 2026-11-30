package seeders

import (
	"context"
	"database/sql"
	"errors"
	"gost/internal/database"

	"go.uber.org/zap"
)

// defaultPermissions follow Wealth Warden. root_access passes every check. Owners reach their own files without a
// permission, so only the admin features have one.
var defaultPermissions = []struct {
	name        string
	description string
}{
	{"root_access", "Root level access"},
	{"manage_users", "Manage users and their storage limits"},
}

var defaultRoles = []struct {
	name        string
	isDefault   bool
	description string
	permissions []string
}{
	{
		name:        "super-admin",
		isDefault:   false,
		description: "Super administrator with unrestricted access",
		permissions: []string{
			"root_access",
		},
	},
	{
		name:        "admin",
		isDefault:   false,
		description: "Administrator who manages users",
		permissions: []string{
			"manage_users",
		},
	},
	{
		name:        "user",
		isDefault:   true,
		description: "Regular user",
		permissions: []string{},
	},
}

func SeedRolesAndPermissions(ctx context.Context, q *database.Queries, logger *zap.Logger) error {
	logger.Info("seeding roles and permissions")

	permissionIDs := make(map[string]int64)
	for _, p := range defaultPermissions {
		existing, err := q.GetPermissionByName(ctx, p.name)
		if err == nil {
			permissionIDs[p.name] = existing.ID
			logger.Debug("permission already exists", zap.String("name", p.name))
			continue
		}

		if errors.Is(err, sql.ErrNoRows) {
			created, err := q.CreatePermission(ctx, database.CreatePermissionParams{
				Name:        p.name,
				Description: sql.NullString{String: p.description, Valid: true},
			})
			if err != nil {
				return err
			}
			permissionIDs[p.name] = created.ID
			logger.Info("created permission", zap.String("name", p.name))
		} else {
			return err
		}
	}

	for _, r := range defaultRoles {
		existing, err := q.GetRoleByName(ctx, r.name)
		var roleID int64

		switch {
		case err == nil:
			roleID = existing.ID
			logger.Debug("role already exists", zap.String("name", r.name))
		case errors.Is(err, sql.ErrNoRows):
			desc := sql.NullString{String: r.description, Valid: true}
			created, err := q.CreateRole(ctx, database.CreateRoleParams{
				Name:        r.name,
				IsDefault:   r.isDefault,
				Description: desc,
			})
			if err != nil {
				return err
			}
			roleID = created.ID
			logger.Info("created role", zap.String("name", r.name))
		default:
			return err
		}

		// Assign permissions to role
		for _, permName := range r.permissions {
			permID := permissionIDs[permName]
			err := q.AssignPermissionToRole(ctx, database.AssignPermissionToRoleParams{
				RoleID:       roleID,
				PermissionID: permID,
			})
			if err != nil {
				return err
			}
		}
	}

	logger.Info("roles and permissions seeded successfully")
	return nil
}
