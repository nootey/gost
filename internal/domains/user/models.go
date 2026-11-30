package user

import (
	"encoding/json"
	"gost/internal/apperr"
	"gost/internal/utils"
	"time"
)

type User struct {
	ID             int64      `json:"id"`
	Email          string     `json:"email"`
	Password       string     `json:"-"`
	DisplayName    string     `json:"display_name"`
	EmailConfirmed *time.Time `json:"email_confirmed,omitempty"`
	RoleID         int64      `json:"role_id"`
	Role           *Role      `json:"role,omitempty"`
	// Permissions are the names of the permissions the user's role has. Only the signed-in user's own data has them.
	Permissions []string `json:"permissions,omitempty"`
	// StorageLimitBytes caps the bytes of the user's files and trash together. Nil means no limit.
	StorageLimitBytes *int64 `json:"storage_limit_bytes"`
	// UsedBytes is what the user's files and trash take, as the limit counts it.
	UsedBytes int64      `json:"used_bytes"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"-"`
}

// Settings are the user's own choices for the file lists and how times show. The list routes take the order as
// params, so the client sends these along with each list request.
type Settings struct {
	// SortFavoritesFirst puts the favorites on top of the file list, before the folders-first split.
	SortFavoritesFirst bool `json:"sort_favorites_first"`
	SortFoldersFirst   bool `json:"sort_folders_first"`
	// ShowHidden is the default of the "Show hidden" switch above a list.
	ShowHidden bool `json:"show_hidden"`
	// ShowExtensions false shows file names without their last extension.
	ShowExtensions bool `json:"show_extensions"`
	// Use24HourClock false shows times on a 12-hour clock, such as 2:30 PM.
	Use24HourClock bool `json:"use_24_hour_clock"`
}

// defaultSettings are the settings of a user who never saved any. They match the lists before settings existed.
var defaultSettings = Settings{SortFoldersFirst: true, ShowExtensions: true, Use24HourClock: true}

// SettingsRequest sets every setting at once. A missing value is an error, not false.
type SettingsRequest struct {
	SortFavoritesFirst *bool `json:"sort_favorites_first"`
	SortFoldersFirst   *bool `json:"sort_folders_first"`
	ShowHidden         *bool `json:"show_hidden"`
	ShowExtensions     *bool `json:"show_extensions"`
	Use24HourClock     *bool `json:"use_24_hour_clock"`
}

// StorageLimitRequest sets or removes a user's storage limit. The value is required, so a missing one never removes a
// limit: null removes it, and a number must be at least 1.
type StorageLimitRequest struct {
	StorageLimitBytes json.RawMessage `json:"storage_limit_bytes"`
}

type StorageLimitResponse struct {
	apperr.SuccessResponse
	User *User `json:"user"`
}

// Storage is the disk that holds the upload dir and what the storage limits allow on it. A limit caps a user and holds
// no space back, so the limits can add up to more than the disk holds.
type Storage struct {
	DiskTotalBytes int64 `json:"disk_total_bytes"`
	// DiskFreeBytes counts only the space a normal user can take, like the dashboard.
	DiskFreeBytes int64 `json:"disk_free_bytes"`
	// LimitBytes adds up the limits of the users who have one.
	LimitBytes int64 `json:"limit_bytes"`
	// LimitLeftBytes is what those users can still add before they reach their limits. When it is more than the free
	// space, the disk can fill up before they reach them.
	LimitLeftBytes int64 `json:"limit_left_bytes"`
}

type sortField string

const sortByDate sortField = "date"

// userList lists the users that are not deleted. A root user, whose role has root_access, stays out: no admin manages
// it. SetStorageLimit in user.sql leaves it out the same way.
// Select * must match userFields.
var userList = utils.KeysetList[sortField]{
	Select: "*",
	From:   "users",
	Where: `deleted_at IS NULL AND NOT EXISTS (
		SELECT 1 FROM role_permissions rp
		JOIN permissions p ON p.id = rp.permission_id
		WHERE rp.role_id = users.role_id AND p.name = 'root_access'
	)`,
	Sorts: map[sortField][]string{
		sortByDate: {"created_at", "id"},
	},
}

type Role struct {
	ID          int64        `json:"id"`
	Name        string       `json:"name"`
	IsDefault   bool         `json:"is_default"`
	Description *string      `json:"description,omitempty"`
	Permissions []Permission `json:"permissions,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type Permission struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
