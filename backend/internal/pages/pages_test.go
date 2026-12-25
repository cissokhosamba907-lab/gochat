package pages

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPagesRenderTemplates(t *testing.T) {
	tests := []struct {
		name     string
		handler  func() (http.Handler, error)
		contains []string
	}{
		{
			name:    "admin dashboard",
			handler: NewAdminHandler,
			contains: []string{
				"<title>GoChat · Administration</title>",
				"/api/v1/admin/dashboard",
				"Connexion administrateur",
			},
		},
		{
			name:    "API documentation",
			handler: NewDocsHandler,
			contains: []string{
				"<title>GoChat · Documentation API</title>",
				"/api/v1/auth/register",
				"/api/v1/admin/dashboard",
				"WebSocket",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler, err := test.handler()
			if err != nil {
				t.Fatalf("create page handler: %v", err)
			}
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
			}
			if got := recorder.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
				t.Errorf("Content-Type = %q, want text/html; charset=utf-8", got)
			}
			for _, content := range test.contains {
				if !strings.Contains(recorder.Body.String(), content) {
					t.Errorf("response body does not contain %q", content)
				}
			}
		})
	}
}
