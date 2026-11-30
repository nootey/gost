package apperr

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"
)

func TestResolveKindStatus(t *testing.T) {
	cases := []struct {
		kind       Kind
		wantStatus int
	}{
		{KindInternal, http.StatusInternalServerError},
		{KindInvalid, http.StatusBadRequest},
		{KindValidation, http.StatusBadRequest},
		{KindUnauthorized, http.StatusUnauthorized},
		{KindForbidden, http.StatusForbidden},
		{KindNotFound, http.StatusNotFound},
		{KindConflict, http.StatusConflict},
		{KindTooLarge, http.StatusRequestEntityTooLarge},
	}

	for _, c := range cases {
		status, _ := Resolve(New(c.kind, "boom"))
		if status != c.wantStatus {
			t.Errorf("Resolve(kind=%d) status = %d, want %d", c.kind, status, c.wantStatus)
		}
	}
}

func TestResolveHidesInternalMessage(t *testing.T) {
	status, msg := Resolve(New(KindInternal, "database exploded at host db:5432"))
	if status != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", status)
	}
	if msg != genericMessage {
		t.Errorf("msg = %q, want generic message %q", msg, genericMessage)
	}
}

func TestResolveKeepsClientMessage(t *testing.T) {
	_, msg := Resolve(New(KindInvalid, "email is required"))
	if msg != "email is required" {
		t.Errorf("msg = %q, want %q", msg, "email is required")
	}
}

func TestResolveUnknownError(t *testing.T) {
	status, msg := Resolve(errors.New("some raw error"))
	if status != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", status)
	}
	if msg != genericMessage {
		t.Errorf("msg = %q, want generic message %q", msg, genericMessage)
	}
}

func TestResolveWrappedAppError(t *testing.T) {
	base := New(KindNotFound, "user not found")
	wrapped := fmt.Errorf("loading profile: %w", base)

	status, msg := Resolve(wrapped)
	if status != http.StatusNotFound {
		t.Errorf("status = %d, want 404", status)
	}
	if msg != "user not found" {
		t.Errorf("msg = %q, want %q", msg, "user not found")
	}
}

func TestErrorUnwrapPreservesCause(t *testing.T) {
	cause := errors.New("pq: connection refused")
	err := Wrap(KindInternal, "failed to load user", cause)

	if !errors.Is(err, cause) {
		t.Error("errors.Is could not find the wrapped cause")
	}
}

// An admin view gets the real message of an internal error. Other errors answer as they do for everyone.
func TestAdminErrorKeepsInternalMessage(t *testing.T) {
	cases := []struct {
		err         error
		wantStatus  int
		wantMessage string
	}{
		{errors.New("database exploded at host db:5432"), http.StatusInternalServerError, "database exploded at host db:5432"},
		{New(KindNotFound, "user not found"), http.StatusNotFound, "user not found"},
	}

	for _, c := range cases {
		rec := httptest.NewRecorder()
		NewResponder(zap.NewNop()).AdminError(rec, httptest.NewRequest(http.MethodGet, "/", nil), c.err)

		var body ErrorResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if rec.Code != c.wantStatus || body.Message != c.wantMessage {
			t.Errorf("AdminError(%v) = %d %q, want %d %q", c.err, rec.Code, body.Message, c.wantStatus, c.wantMessage)
		}
	}
}
