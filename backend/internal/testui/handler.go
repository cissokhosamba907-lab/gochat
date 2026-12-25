package testui

import (
	"embed"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
)

//go:embed index.html
var files embed.FS

type pageData struct {
	Title string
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
