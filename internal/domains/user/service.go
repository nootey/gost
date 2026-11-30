package user

import (
	"context"
	"database/sql"
	"errors"
	"gost/config"
	"gost/internal/apperr"
	"gost/internal/database"
	"gost/internal/utils"
)

var errUserNotFound = apperr.New(apperr.KindNotFound, "user not found")

type UserServiceInterface interface {
	ListUsers(ctx context.Context, cursor string, pageSize int) (*utils.Page[*User], error)
	SetStorageLimit(ctx context.Context, userID int64, limit *int64) (*User, error)
	GetStorage(ctx context.Context) (*Storage, error)
	GetSettings(ctx context.Context, userID int64) (*Settings, error)
	SaveSettings(ctx context.Context, userID int64, settings Settings) (*Settings, error)
}

var _ UserServiceInterface = (*UserService)(nil)

type UserService struct {
	queries *database.Queries
	db      *sql.DB
	upload  config.UploadConfig
}

func NewUserService(queries *database.Queries, db *sql.DB, upload config.UploadConfig) *UserService {
	return &UserService{
		queries: queries,
		db:      db,
		upload:  upload,
	}
}

func toUserModel(dbUser database.User) *User {
	user := &User{
		ID:          dbUser.ID,
		Email:       dbUser.Email,
		DisplayName: dbUser.DisplayName,
		RoleID:      dbUser.RoleID,
		CreatedAt:   dbUser.CreatedAt,
		UpdatedAt:   dbUser.UpdatedAt,
	}

	if dbUser.EmailConfirmed.Valid {
		user.EmailConfirmed = &dbUser.EmailConfirmed.Time
	}
	if dbUser.DeletedAt.Valid {
		user.DeletedAt = &dbUser.DeletedAt.Time
	}
	if dbUser.StorageLimitBytes.Valid {
		user.StorageLimitBytes = &dbUser.StorageLimitBytes.Int64
	}

	return user
}

// userFields follows the column order of the users table, which SELECT * returns.
func userFields(u *database.User) []any {
	return []any{
		&u.ID, &u.Email, &u.Password, &u.DisplayName, &u.EmailConfirmed, &u.RoleID, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt,
		&u.StorageLimitBytes,
	}
}

func (s *UserService) ListUsers(ctx context.Context, cursor string, pageSize int) (*utils.Page[*User], error) {
	page, err := utils.FetchPage(ctx, s.db, userList, utils.PageQuery[sortField]{
		Sort:     sortByDate,
		Desc:     true,
		Cursor:   cursor,
		PageSize: pageSize,
	}, userFields)
	if err != nil {
		return nil, err
	}

	users := make([]*User, len(page.Data))
	for i, dbUser := range page.Data {
		users[i] = toUserModel(dbUser)
	}
	if err := s.addUsedBytes(ctx, users); err != nil {
		return nil, err
	}

	return &utils.Page[*User]{Data: users, NextCursor: page.NextCursor}, nil
}

// SetStorageLimit sets the most bytes the user's files and trash may take. A nil limit removes it. A limit below what
// the user takes now blocks new files, and keeps the ones they have. A root user is not found, as in the list.
func (s *UserService) SetStorageLimit(ctx context.Context, userID int64, limit *int64) (*User, error) {
	params := database.SetStorageLimitParams{ID: userID}
	if limit != nil {
		params.StorageLimitBytes = sql.NullInt64{Int64: *limit, Valid: true}
	}
	dbUser, err := s.queries.SetStorageLimit(ctx, params)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errUserNotFound
	}
	if err != nil {
		return nil, err
	}

	user := toUserModel(dbUser)
	if err := s.addUsedBytes(ctx, []*User{user}); err != nil {
		return nil, err
	}
	return user, nil
}

// GetStorage reads the disk and adds up the storage limits, so an admin sees when the limits allow more than the disk
// has free.
func (s *UserService) GetStorage(ctx context.Context) (*Storage, error) {
	total, free, err := utils.DiskSpace(s.upload.Dir)
	if err != nil {
		return nil, err
	}
	limited, err := s.queries.ListLimitedUsers(ctx)
	if err != nil {
		return nil, err
	}
	users := make([]*User, len(limited))
	for i, dbUser := range limited {
		users[i] = toUserModel(dbUser)
	}
	if err := s.addUsedBytes(ctx, users); err != nil {
		return nil, err
	}

	storage := &Storage{DiskTotalBytes: total, DiskFreeBytes: free}
	for _, u := range users {
		storage.LimitBytes += *u.StorageLimitBytes
		storage.LimitLeftBytes += max(*u.StorageLimitBytes-u.UsedBytes, 0)
	}
	return storage, nil
}

// addUsedBytes fills in what each user takes. A user without files takes 0.
func (s *UserService) addUsedBytes(ctx context.Context, users []*User) error {
	ids := make([]int64, len(users))
	for i, u := range users {
		ids[i] = u.ID
	}
	rows, err := s.queries.ListUsedBytes(ctx, ids)
	if err != nil {
		return err
	}

	used := make(map[int64]int64, len(rows))
	for _, row := range rows {
		used[row.UserID] = row.UsedBytes
	}
	for _, u := range users {
		u.UsedBytes = used[u.ID]
	}
	return nil
}

// GetSettings reads the user's settings. A user who never saved any gets the defaults.
func (s *UserService) GetSettings(ctx context.Context, userID int64) (*Settings, error) {
	row, err := s.queries.GetUserSettings(ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		settings := defaultSettings
		return &settings, nil
	}
	if err != nil {
		return nil, err
	}
	return toSettingsModel(row), nil
}

// SaveSettings stores every setting of the user at once. The first save makes the user's row.
func (s *UserService) SaveSettings(ctx context.Context, userID int64, settings Settings) (*Settings, error) {
	row, err := s.queries.SaveUserSettings(ctx, database.SaveUserSettingsParams{
		UserID:             userID,
		SortFavoritesFirst: settings.SortFavoritesFirst,
		SortFoldersFirst:   settings.SortFoldersFirst,
		ShowHidden:         settings.ShowHidden,
		ShowExtensions:     settings.ShowExtensions,
		Use24HourClock:     settings.Use24HourClock,
	})
	if err != nil {
		return nil, err
	}
	return toSettingsModel(row), nil
}

func toSettingsModel(row database.UserSetting) *Settings {
	return &Settings{
		SortFavoritesFirst: row.SortFavoritesFirst,
		SortFoldersFirst:   row.SortFoldersFirst,
		ShowHidden:         row.ShowHidden,
		ShowExtensions:     row.ShowExtensions,
		Use24HourClock:     row.Use24HourClock,
	}
}
