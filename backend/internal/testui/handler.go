package testui

import (
	"embed"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
)

//go:embed index.html auth.html
var files embed.FS

type pageData struct {
	Title    string
	Register bool
}

func NewHandler() (http.Handler, error) {
	page, err := template.ParseFS(files, "index.html")
	if err != nil {
		return nil, fmt.Errorf("parse API test page template: %w", err)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(w, pageData{Title: "GoChat API tester"}); err != nil {
			slog.Error("render API test page", "error", err)
		}
	}), nil
}

func NewLoginHandler() (http.Handler, error) {
	return newAuthHandler(false)
}

func NewRegisterHandler() (http.Handler, error) {
	return newAuthHandler(true)
}

func newAuthHandler(register bool) (http.Handler, error) {
	page, err := template.ParseFS(files, "auth.html")
	if err != nil {
		return nil, fmt.Errorf("parse authentication page template: %w", err)
	}

	title := "GoChat · Connexion"
	if register {
		title = "GoChat · Inscription"
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(w, pageData{Title: title, Register: register}); err != nil {
			slog.Error("render authentication page", "error", err)
		}
	}), nil
}
