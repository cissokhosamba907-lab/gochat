package app

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"exemple.com/internal/auth"
)

func TestAuthenticationPagesHaveSeparateRoutes(t *testing.T) {
	tokens, err := auth.NewTokenManager("test-secret-at-least-16-bytes", time.Hour)
	if err != nil {
		t.Fatalf("create token manager: %v", err)
	}
	application, err := New(nil, tokens, slog.New(slog.NewTextHandler(io.Discard, nil)), "")
	if err != nil {
		t.Fatalf("create app: %v", err)
	}
	defer application.Hub.Close()

	tests := []struct {
		path     string
		contains string
		excludes string
	}{
		{path: "/login", contains: `id="identifier"`, excludes: `id="username"`},
		{path: "/register", contains: `id="username"`, excludes: `id="identifier"`},
	}
	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			application.Router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, test.path, nil))
			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
			}
			if !strings.Contains(recorder.Body.String(), test.contains) {
				t.Errorf("response body does not contain %q", test.contains)
			}
			if strings.Contains(recorder.Body.String(), test.excludes) {
				t.Errorf("response body unexpectedly contains %q", test.excludes)
			}
		})
	}
}
