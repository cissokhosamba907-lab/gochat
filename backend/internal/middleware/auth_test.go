package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"exemple.com/internal/auth"
	"exemple.com/internal/domain"
)

type fakeUserLookup struct {
	user domain.User
	err  error
}

func (f fakeUserLookup) GetByID(context.Context, string) (domain.User, error) {
	return f.user, f.err
}

func TestAdminMiddlewareRequiresAdministrator(t *testing.T) {
	tokens, err := auth.NewTokenManager("test-secret", time.Hour)
	if err != nil {
		t.Fatalf("create token manager: %v", err)
	}
	token, err := tokens.Generate("user-id", "alice")
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	tests := []struct {
		name       string
		authorized bool
		isAdmin    bool
		wantStatus int
	}{
		{name: "missing token", wantStatus: http.StatusUnauthorized},
		{name: "regular user", authorized: true, wantStatus: http.StatusForbidden},
		{name: "administrator", authorized: true, isAdmin: true, wantStatus: http.StatusNoContent},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			nextCalled := false
			handler := Auth(tokens)(Admin(fakeUserLookup{
				user: domain.User{ID: "user-id", IsAdmin: test.isAdmin},
			})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				nextCalled = true
				w.WriteHeader(http.StatusNoContent)
			})))
			request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/dashboard", nil)
			if test.authorized {
				request.Header.Set("Authorization", "Bearer "+token)
			}
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}
			if nextCalled != test.isAdmin {
				t.Errorf("next called = %t, want %t", nextCalled, test.isAdmin)
			}
		})
	}
}
