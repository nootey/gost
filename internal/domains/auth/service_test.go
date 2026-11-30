//go:build integration

package auth_test

import (
	"context"
	"gost/config"
	"gost/internal/apperr"
	"gost/internal/domains/auth"
	"gost/internal/store/seeders"
	"gost/tests/integration"
	"net/url"
	"testing"

	"github.com/stretchr/testify/suite"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type AuthServiceTestSuite struct {
	integration.ServiceIntegrationSuite
}

func TestIntegrationAuthServiceTestSuite(t *testing.T) {
	suite.Run(t, new(AuthServiceTestSuite))
}

func (s *AuthServiceTestSuite) tokenFrom(link string) string {
	u, err := url.Parse(link)
	s.Require().NoError(err)
	token := u.Query().Get("token")
	s.Require().NotEmpty(token, "expected a token in link %q", link)
	return token
}

func (s *AuthServiceTestSuite) TestRegister_UnconfirmedUserCannotLogin() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()

	err := svc.Register(ctx, "Jane", "jane@example.com", "supersecret")
	s.Require().NoError(err)

	link, err := url.Parse(s.TC.Mailer.ConfirmationLink)
	s.Require().NoError(err)
	s.Equal("localhost:5173", link.Host)

	// Unconfirmed account: login is blocked.
	_, err = svc.ValidateCredentials(ctx, "jane@example.com", "supersecret")
	s.ErrorIs(err, auth.ErrEmailNotConfirmed)
}

func (s *AuthServiceTestSuite) TestRegister_SignupOff() {
	svc := auth.NewAuthService(s.TC.Queries, nil, s.TC.Mailer, &config.Config{})
	ctx := context.Background()

	s.False(svc.SignupAllowed())
	err := svc.Register(ctx, "Jane", "jane@example.com", "supersecret")

	var appErr *apperr.Error
	s.Require().ErrorAs(err, &appErr)
	s.Equal(apperr.KindForbidden, appErr.Kind)
	s.Empty(s.TC.Mailer.ConfirmationLink)

	var users int
	s.Require().NoError(s.TC.DB.QueryRowContext(ctx, `SELECT count(*) FROM users`).Scan(&users))
	s.Zero(users)
}

func (s *AuthServiceTestSuite) TestConfirmEmail_UnlocksLogin() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()

	s.Require().NoError(svc.Register(ctx, "Jane", "jane@example.com", "supersecret"))

	token := s.tokenFrom(s.TC.Mailer.ConfirmationLink)
	s.Require().NoError(svc.ConfirmEmail(ctx, token))

	u, err := svc.ValidateCredentials(ctx, "jane@example.com", "supersecret")
	s.Require().NoError(err)
	s.Equal("jane@example.com", u.Email)
}

func (s *AuthServiceTestSuite) TestConfirmEmail_TokenIsSingleUse() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()

	s.Require().NoError(svc.Register(ctx, "Jane", "jane@example.com", "supersecret"))
	token := s.tokenFrom(s.TC.Mailer.ConfirmationLink)

	s.Require().NoError(svc.ConfirmEmail(ctx, token))
	s.Error(svc.ConfirmEmail(ctx, token))
}

func (s *AuthServiceTestSuite) TestResendConfirmation() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()

	s.Require().NoError(svc.Register(ctx, "Jane", "jane@example.com", "supersecret"))
	s.TC.Mailer.ConfirmationLink = "" // clear the register email

	// Unconfirmed user: a fresh link is issued.
	s.Require().NoError(svc.ResendConfirmation(ctx, "jane@example.com"))
	s.Require().NotEmpty(s.TC.Mailer.ConfirmationLink)
	confirmToken := s.tokenFrom(s.TC.Mailer.ConfirmationLink)

	// Unknown email: swallowed, no link.
	s.TC.Mailer.ConfirmationLink = ""
	s.Require().NoError(svc.ResendConfirmation(ctx, "nobody@example.com"))
	s.Empty(s.TC.Mailer.ConfirmationLink)

	// Once confirmed, resend is swallowed (no new link).
	s.Require().NoError(svc.ConfirmEmail(ctx, confirmToken))
	s.TC.Mailer.ConfirmationLink = ""
	s.Require().NoError(svc.ResendConfirmation(ctx, "jane@example.com"))
	s.Empty(s.TC.Mailer.ConfirmationLink)
}

func (s *AuthServiceTestSuite) TestRequestPasswordReset_UnknownEmailSwallowed() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()

	s.Require().NoError(svc.RequestPasswordReset(ctx, "nobody@example.com"))
	s.Empty(s.TC.Mailer.ResetLink)
}

func (s *AuthServiceTestSuite) TestResetPassword_ChangesPasswordAndReturnsUserID() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()

	// Register + confirm so the account can log in.
	s.Require().NoError(svc.Register(ctx, "Jane", "jane@example.com", "oldsecret1"))
	s.Require().NoError(svc.ConfirmEmail(ctx, s.tokenFrom(s.TC.Mailer.ConfirmationLink)))

	confirmed, err := svc.ValidateCredentials(ctx, "jane@example.com", "oldsecret1")
	s.Require().NoError(err)

	s.Require().NoError(svc.RequestPasswordReset(ctx, "jane@example.com"))
	resetToken := s.tokenFrom(s.TC.Mailer.ResetLink)

	userID, err := svc.ResetPassword(ctx, resetToken, "newsecret1", "newsecret1")
	s.Require().NoError(err)
	s.Equal(confirmed.ID, userID)

	// Old password no longer works, new one does.
	_, err = svc.ValidateCredentials(ctx, "jane@example.com", "oldsecret1")
	s.Require().Error(err)

	u, err := svc.ValidateCredentials(ctx, "jane@example.com", "newsecret1")
	s.Require().NoError(err)
	s.Equal(confirmed.ID, u.ID)
}

func (s *AuthServiceTestSuite) TestResetPassword_Rejections() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()

	s.Require().NoError(svc.Register(ctx, "Jane", "jane@example.com", "oldsecret1"))
	s.Require().NoError(svc.ConfirmEmail(ctx, s.tokenFrom(s.TC.Mailer.ConfirmationLink)))
	s.Require().NoError(svc.RequestPasswordReset(ctx, "jane@example.com"))
	resetToken := s.tokenFrom(s.TC.Mailer.ResetLink)

	// Mismatched confirmation is rejected without consuming the token.
	_, err := svc.ResetPassword(ctx, resetToken, "newsecret1", "different1")
	s.Require().Error(err)

	// Too-weak password is rejected.
	_, err = svc.ResetPassword(ctx, resetToken, "short", "short")
	s.Require().Error(err)

	// Unknown token is rejected.
	_, err = svc.ResetPassword(ctx, "bogus-token", "newsecret1", "newsecret1")
	s.Require().Error(err)
}

func (s *AuthServiceTestSuite) TestChangePassword_ChangesPassword() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()

	s.Require().NoError(svc.Register(ctx, "Jane", "jane@example.com", "oldsecret1"))
	s.Require().NoError(svc.ConfirmEmail(ctx, s.tokenFrom(s.TC.Mailer.ConfirmationLink)))
	u, err := svc.ValidateCredentials(ctx, "jane@example.com", "oldsecret1")
	s.Require().NoError(err)

	s.Require().NoError(svc.ChangePassword(ctx, u.ID, "oldsecret1", "newsecret1", "newsecret1"))

	_, err = svc.ValidateCredentials(ctx, "jane@example.com", "oldsecret1")
	s.Require().Error(err)
	_, err = svc.ValidateCredentials(ctx, "jane@example.com", "newsecret1")
	s.Require().NoError(err)
}

func (s *AuthServiceTestSuite) TestChangePassword_Rejections() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()

	u, err := svc.CreateUser(ctx, "Jane", "jane@example.com", "oldsecret1")
	s.Require().NoError(err)

	cases := []struct {
		label        string
		current      string
		password     string
		confirmation string
		kind         apperr.Kind
		message      string
	}{
		{"mismatch", "oldsecret1", "newsecret1", "different1", apperr.KindInvalid, "passwords do not match"},
		{"too short", "oldsecret1", "short", "short", apperr.KindValidation, "password must be at least 8 characters"},
		{"wrong current", "wrongsecret", "newsecret1", "newsecret1", apperr.KindInvalid, "current password is incorrect"},
	}
	for _, tc := range cases {
		err := svc.ChangePassword(ctx, u.ID, tc.current, tc.password, tc.confirmation)

		var appErr *apperr.Error
		s.Require().ErrorAs(err, &appErr, tc.label)
		s.Equal(tc.kind, appErr.Kind, tc.label)
		s.Equal(tc.message, appErr.Message, tc.label)
	}

	// Nothing changed: the old password still matches.
	dbUser, err := s.TC.Queries.GetUserByID(ctx, u.ID)
	s.Require().NoError(err)
	s.NoError(bcrypt.CompareHashAndPassword([]byte(dbUser.Password), []byte("oldsecret1")))
}

func (s *AuthServiceTestSuite) TestValidateCredentials_WrongPassword() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()

	s.Require().NoError(svc.Register(ctx, "Jane", "jane@example.com", "supersecret"))
	s.Require().NoError(svc.ConfirmEmail(ctx, s.tokenFrom(s.TC.Mailer.ConfirmationLink)))

	_, err := svc.ValidateCredentials(ctx, "jane@example.com", "wrongpassword")
	s.Require().Error(err)
	s.Equal("invalid credentials", err.Error())
}

// The seeded root user has the root permission, an admin manages users, and a new user has none.
func (s *AuthServiceTestSuite) TestGetUserByID_Permissions() {
	svc := s.TC.Services.AuthService
	ctx := context.Background()

	cfg := &config.Config{}
	cfg.Seed.RootUser = "root@example.com"
	cfg.Seed.RootPassword = "rootsecret"
	s.Require().NoError(seeders.SeedRootUser(ctx, s.TC.Queries, zap.NewNop(), cfg))
	root, err := s.TC.Queries.GetUserByEmail(ctx, "root@example.com")
	s.Require().NoError(err)

	admin, err := svc.CreateUser(ctx, "Admin", "admin@example.com", "supersecret")
	s.Require().NoError(err)
	_, err = s.TC.DB.ExecContext(ctx, `UPDATE users SET role_id = (SELECT id FROM roles WHERE name = 'admin') WHERE id = $1`, admin.ID)
	s.Require().NoError(err)

	member, err := svc.CreateUser(ctx, "Jane", "jane@example.com", "supersecret")
	s.Require().NoError(err)

	cases := []struct {
		label       string
		userID      int64
		permissions []string
	}{
		{"root", root.ID, []string{"root_access"}},
		{"admin", admin.ID, []string{"manage_users"}},
		{"user", member.ID, nil},
	}
	for _, tc := range cases {
		got, err := svc.GetUserByID(ctx, tc.userID)
		s.Require().NoError(err, tc.label)
		s.Equal(tc.permissions, got.Permissions, tc.label)
	}

	// The login answer carries them too.
	got, err := svc.ValidateCredentials(ctx, "root@example.com", "rootsecret")
	s.Require().NoError(err)
	s.Equal([]string{"root_access"}, got.Permissions)
}
