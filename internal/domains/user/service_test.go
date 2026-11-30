//go:build integration

package user_test

import (
	"context"
	"database/sql"
	"encoding/base64"
	"fmt"
	"gost/internal/apperr"
	"gost/internal/database"
	"gost/internal/domains/user"
	"gost/tests/integration"
	"net/http"
	"testing"

	"github.com/stretchr/testify/suite"
)

type UserServiceTestSuite struct {
	integration.ServiceIntegrationSuite
}

func TestIntegrationUserServiceTestSuite(t *testing.T) {
	suite.Run(t, new(UserServiceTestSuite))
}

// A deleted user and a root user stay out. An admin who manages users is in.
func (s *UserServiceTestSuite) TestListUsers() {
	svc := s.TC.Services.UserService

	s.seedUser("test1@example.com", "Test User 1")
	s.seedUserWithRole("test2@example.com", "Test User 2", "admin")
	s.seedUserWithRole("root@example.com", "Root", "super-admin")
	deleted := s.seedUser("test3@example.com", "Test User 3")
	_, err := s.TC.DB.ExecContext(context.Background(), `UPDATE users SET deleted_at = NOW() WHERE id = $1`, deleted.ID)
	s.Require().NoError(err)

	result, err := svc.ListUsers(context.Background(), "", 10)

	s.Require().NoError(err)
	s.ElementsMatch([]string{"test1@example.com", "test2@example.com"}, userEmails(result.Data))
	s.Nil(result.NextCursor)
}

// Newest first. Users 2 to 5 tie on created_at, so a cursor inside the tie must keep the id too.
func (s *UserServiceTestSuite) TestListUsers_Pages() {
	for i := 1; i <= 5; i++ {
		s.seedUser(fmt.Sprintf("user%d@example.com", i), fmt.Sprintf("User %d", i))
	}
	_, err := s.TC.DB.ExecContext(context.Background(), `
		UPDATE users SET created_at = CASE WHEN email = 'user1@example.com'
			THEN TIMESTAMP '2026-03-01 10:00:00' ELSE TIMESTAMP '2026-01-01 10:00:00' END`)
	s.Require().NoError(err)

	pages := s.walkPages(2)

	s.Equal([][]string{
		{"user1@example.com", "user5@example.com"},
		{"user4@example.com", "user3@example.com"},
		{"user2@example.com"},
	}, pages)
}

func (s *UserServiceTestSuite) TestListUsers_BadCursor() {
	svc := s.TC.Services.UserService
	s.seedUser("test1@example.com", "Test User 1")

	cases := []struct {
		label  string
		cursor string
	}{
		{"not base64", "!!!"},
		{"not json", cursorOf("nope")},
		{"another sort", cursorOf(`{"s":"name","d":true,"v":["2026-01-01 10:00:00","1"]}`)},
		{"another order", cursorOf(`{"s":"date","v":["2026-01-01 10:00:00","1"]}`)},
		{"too few values", cursorOf(`{"s":"date","d":true,"v":["2026-01-01 10:00:00"]}`)},
		{"unknown part", cursorOf(`{"s":"date","d":true,"p":1,"v":["2026-01-01 10:00:00","1"]}`)},
		{"date not a time", cursorOf(`{"s":"date","d":true,"v":["not a time","1"]}`)},
		{"id not a number", cursorOf(`{"s":"date","d":true,"v":["2026-01-01 10:00:00","abc"]}`)},
	}
	for _, tc := range cases {
		_, err := svc.ListUsers(context.Background(), tc.cursor, 10)

		status, msg := apperr.Resolve(err)
		s.Equal(http.StatusBadRequest, status, tc.label)
		s.Equal("invalid cursor", msg, tc.label)
	}
}

// The list scans rows by hand, so a field it misses would only show here.
func (s *UserServiceTestSuite) TestListUsers_ReturnsEveryField() {
	created := s.seedUser("test1@example.com", "Test User 1")
	s.Require().NoError(s.TC.Queries.ConfirmUserEmail(context.Background(), created.ID))
	limit := int64(1000)
	_, err := s.TC.Services.UserService.SetStorageLimit(context.Background(), created.ID, &limit)
	s.Require().NoError(err)
	s.seedFile(created.ID, 42)
	dbUser, err := s.TC.Queries.GetUserByID(context.Background(), created.ID)
	s.Require().NoError(err)
	s.Require().True(dbUser.EmailConfirmed.Valid)

	result, err := s.TC.Services.UserService.ListUsers(context.Background(), "", 10)

	s.Require().NoError(err)
	s.Equal([]*user.User{{
		ID:                dbUser.ID,
		Email:             dbUser.Email,
		DisplayName:       dbUser.DisplayName,
		EmailConfirmed:    &dbUser.EmailConfirmed.Time,
		RoleID:            dbUser.RoleID,
		StorageLimitBytes: &limit,
		UsedBytes:         42,
		CreatedAt:         dbUser.CreatedAt,
		UpdatedAt:         dbUser.UpdatedAt,
	}}, result.Data)
}

// A user takes their live files and their trash. A trash group marked for a permanent delete is gone already, and a
// user without files takes 0.
func (s *UserServiceTestSuite) TestListUsers_UsedBytes() {
	ctx := context.Background()
	alice := s.seedUser("alice@example.com", "Alice")
	bob := s.seedUser("bob@example.com", "Bob")
	s.seedFile(alice.ID, 5)
	trashed := s.seedFile(alice.ID, 3)
	purged := s.seedFile(alice.ID, 7)
	_, err := s.TC.DB.ExecContext(ctx, `UPDATE files SET trashed_at = NOW(), trash_root_id = id WHERE id IN ($1, $2)`, trashed, purged)
	s.Require().NoError(err)
	_, err = s.TC.DB.ExecContext(ctx, `UPDATE files SET purge_requested_at = NOW() WHERE id = $1`, purged)
	s.Require().NoError(err)

	result, err := s.TC.Services.UserService.ListUsers(ctx, "", 10)

	s.Require().NoError(err)
	used := map[string]int64{}
	for _, u := range result.Data {
		used[u.Email] = u.UsedBytes
	}
	s.Equal(map[string]int64{alice.Email: 8, bob.Email: 0}, used)
}

// A limit can be set, changed and removed. The answer carries the user's used bytes.
func (s *UserServiceTestSuite) TestSetStorageLimit() {
	svc := s.TC.Services.UserService
	ctx := context.Background()
	u := s.seedUser("test1@example.com", "Test User 1")
	s.seedFile(u.ID, 42)

	for _, limit := range []*int64{new(int64(1000)), new(int64(2000)), nil} {
		got, err := svc.SetStorageLimit(ctx, u.ID, limit)
		s.Require().NoError(err)
		s.Equal(limit, got.StorageLimitBytes)
		s.Equal(int64(42), got.UsedBytes)

		dbUser, err := s.TC.Queries.GetUserByID(ctx, u.ID)
		s.Require().NoError(err)
		s.Equal(limit != nil, dbUser.StorageLimitBytes.Valid)
	}
}

// An unknown, deleted or root user is not found, and keeps no limit.
func (s *UserServiceTestSuite) TestSetStorageLimit_UnknownDeletedOrRootUser() {
	ctx := context.Background()
	deleted := s.seedUser("test1@example.com", "Test User 1")
	_, err := s.TC.DB.ExecContext(ctx, `UPDATE users SET deleted_at = NOW() WHERE id = $1`, deleted.ID)
	s.Require().NoError(err)
	root := s.seedUserWithRole("root@example.com", "Root", "super-admin")

	for _, id := range []int64{deleted.ID, root.ID, root.ID + 100} {
		_, err := s.TC.Services.UserService.SetStorageLimit(ctx, id, new(int64(1000)))

		status, msg := apperr.Resolve(err)
		s.Equal(http.StatusNotFound, status, id)
		s.Equal("user not found", msg, id)
	}

	var limited int
	s.Require().NoError(s.TC.DB.QueryRowContext(ctx, `SELECT count(*) FROM users WHERE storage_limit_bytes IS NOT NULL`).Scan(&limited))
	s.Zero(limited)
}

// The totals count only users with a limit who are not deleted, and their used bytes count like in the users list. A
// user over their limit adds nothing to what is left. The disk numbers come from the upload dir.
func (s *UserServiceTestSuite) TestGetStorage() {
	ctx := context.Background()
	partly := s.seedUser("partly@example.com", "Partly")
	over := s.seedUser("over@example.com", "Over")
	unlimited := s.seedUser("unlimited@example.com", "Unlimited")
	deleted := s.seedUser("deleted@example.com", "Deleted")
	s.seedFile(partly.ID, 30)
	purged := s.seedFile(partly.ID, 50)
	s.seedFile(over.ID, 300)
	s.seedFile(unlimited.ID, 5000)
	_, err := s.TC.DB.ExecContext(ctx, `UPDATE files SET trashed_at = NOW(), trash_root_id = id, purge_requested_at = NOW()
		WHERE id = $1`, purged)
	s.Require().NoError(err)
	_, err = s.TC.DB.ExecContext(ctx, `UPDATE users SET storage_limit_bytes = CASE id
		WHEN $1::bigint THEN 100 WHEN $2::bigint THEN 200 WHEN $3::bigint THEN 400 END,
		deleted_at = CASE WHEN id = $3::bigint THEN NOW() END
		WHERE id IN ($1, $2, $3)`, partly.ID, over.ID, deleted.ID)
	s.Require().NoError(err)

	got, err := s.TC.Services.UserService.GetStorage(ctx)

	s.Require().NoError(err)
	s.Equal(int64(300), got.LimitBytes)
	s.Equal(int64(70), got.LimitLeftBytes)
	s.Positive(got.DiskTotalBytes)
	s.Positive(got.DiskFreeBytes)
	s.LessOrEqual(got.DiskFreeBytes, got.DiskTotalBytes)
}

// With no limits set, both sums are 0.
func (s *UserServiceTestSuite) TestGetStorage_NoLimits() {
	u := s.seedUser("test1@example.com", "Test User 1")
	s.seedFile(u.ID, 42)

	got, err := s.TC.Services.UserService.GetStorage(context.Background())

	s.Require().NoError(err)
	s.Zero(got.LimitBytes)
	s.Zero(got.LimitLeftBytes)
}

// A user who never saved settings gets the defaults: the lists as they were before settings existed.
func (s *UserServiceTestSuite) TestGetSettings_Defaults() {
	u := s.seedUser("test1@example.com", "Test User 1")

	settings, err := s.TC.Services.UserService.GetSettings(context.Background(), u.ID)

	s.Require().NoError(err)
	s.Equal(&user.Settings{SortFoldersFirst: true, ShowExtensions: true, Use24HourClock: true}, settings)
}

// The first save makes the row, a later save changes it, and each user keeps their own settings.
func (s *UserServiceTestSuite) TestSaveSettings() {
	svc := s.TC.Services.UserService
	ctx := context.Background()
	u := s.seedUser("test1@example.com", "Test User 1")
	other := s.seedUser("test2@example.com", "Test User 2")

	first := user.Settings{
		SortFavoritesFirst: true, SortFoldersFirst: false, ShowHidden: true, ShowExtensions: false, Use24HourClock: false,
	}
	saved, err := svc.SaveSettings(ctx, u.ID, first)
	s.Require().NoError(err)
	s.Equal(&first, saved)

	second := user.Settings{
		SortFavoritesFirst: false, SortFoldersFirst: true, ShowHidden: true, ShowExtensions: true, Use24HourClock: true,
	}
	saved, err = svc.SaveSettings(ctx, u.ID, second)
	s.Require().NoError(err)
	s.Equal(&second, saved)

	got, err := svc.GetSettings(ctx, u.ID)
	s.Require().NoError(err)
	s.Equal(&second, got)

	got, err = svc.GetSettings(ctx, other.ID)
	s.Require().NoError(err)
	s.Equal(&user.Settings{SortFoldersFirst: true, ShowExtensions: true, Use24HourClock: true}, got)

	var rows int
	s.Require().NoError(s.TC.DB.QueryRowContext(ctx, `SELECT count(*) FROM user_settings`).Scan(&rows))
	s.Equal(1, rows)
}

func (s *UserServiceTestSuite) seedUser(email, displayName string) database.User {
	return s.seedUserWithRole(email, displayName, "user")
}

func (s *UserServiceTestSuite) seedUserWithRole(email, displayName, roleName string) database.User {
	role, err := s.TC.Queries.GetRoleByName(context.Background(), roleName)
	s.Require().NoError(err)

	u, err := s.TC.Queries.CreateUser(context.Background(), database.CreateUserParams{
		Email:       email,
		Password:    "hashed",
		DisplayName: displayName,
		RoleID:      role.ID,
	})
	s.Require().NoError(err)
	return u
}

// seedFile adds a file row of size bytes. The tests here read only its size.
func (s *UserServiceTestSuite) seedFile(userID, size int64) int64 {
	f, err := s.TC.Queries.CreateFile(context.Background(), database.CreateFileParams{
		UserID:      userID,
		Name:        fmt.Sprintf("file-%d.bin", size),
		StorageKey:  sql.NullString{String: fmt.Sprintf("%d-%d", userID, size), Valid: true},
		ContentType: "application/octet-stream",
		SizeBytes:   size,
	})
	s.Require().NoError(err)
	return f.ID
}

func (s *UserServiceTestSuite) walkPages(pageSize int) [][]string {
	var pages [][]string
	cursor := ""
	for range 50 {
		result, err := s.TC.Services.UserService.ListUsers(context.Background(), cursor, pageSize)
		s.Require().NoError(err)

		pages = append(pages, userEmails(result.Data))
		if result.NextCursor == nil {
			return pages
		}
		cursor = *result.NextCursor
	}
	s.FailNow("the pages never end")
	return nil
}

func cursorOf(raw string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func userEmails(users []*user.User) []string {
	emails := make([]string, len(users))
	for i, u := range users {
		emails[i] = u.Email
	}
	return emails
}
