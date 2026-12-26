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
		"/login",
		"/register",
		"/ws",
		"/docs",
		"/admin",
	} {
		if !strings.Contains(recorder.Body.String(), content) {
			t.Errorf("response body does not contain %q", content)
		}
	}
}

func TestAuthHandlersRenderSeparatePages(t *testing.T) {
	tests := []struct {
		name       string
		handler    func() (http.Handler, error)
		contains   string
		notContain string
		mode       string
	}{
		{
			name:       "login",
			handler:    NewLoginHandler,
			contains:   `id="identifier"`,
			notContain: `id="username"`,
			mode:       "const isRegister =  false ;",
		},
		{
			name:       "register",
			handler:    NewRegisterHandler,
			contains:   `id="username"`,
			notContain: `id="identifier"`,
			mode:       "const isRegister =  true ;",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler, err := test.handler()
			if err != nil {
				t.Fatalf("create handler: %v", err)
			}

			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
			}
			body := recorder.Body.String()
			if !strings.Contains(body, test.contains) {
				t.Errorf("response body does not contain %q", test.contains)
			}
			if strings.Contains(body, test.notContain) {
				t.Errorf("response body unexpectedly contains %q", test.notContain)
			}
			if !strings.Contains(body, `const form = document.querySelector("#auth-form");`) {
				t.Error("auth page does not retain a stable form reference")
			}
			if !strings.Contains(body, test.mode) {
				t.Errorf("response body does not contain %q", test.mode)
			}
		})
	}
}
