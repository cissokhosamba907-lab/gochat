package testui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandlerServesAPITestPage(t *testing.T) {
	handler, err := NewHandler()
	if err != nil {
		t.Fatalf("create handler: %v", err)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q, want text/html; charset=utf-8", got)
	}
	for _, content := range []string{
		"<title>GoChat API tester</title>",
		"/auth/register",
		"/auth/login",
		"/ws",
		"/docs",
		"/admin",
	} {
		if !strings.Contains(recorder.Body.String(), content) {
			t.Errorf("response body does not contain %q", content)
		}
	}
}
