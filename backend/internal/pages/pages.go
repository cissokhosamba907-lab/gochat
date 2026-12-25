package pages

import (
	"embed"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
)

//go:embed admin.html docs.html
var files embed.FS

type pageData struct {
	Title string
}

func NewAdminHandler() (http.Handler, error) {
	return newHandler("admin.html", "GoChat · Administration")
}

func NewDocsHandler() (http.Handler, error) {
	return newHandler("docs.html", "GoChat · Documentation API")
}

func newHandler(file, title string) (http.Handler, error) {
	page, err := template.ParseFS(files, file)
	if err != nil {
		return nil, fmt.Errorf("parse %s page template: %w", file, err)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(w, pageData{Title: title}); err != nil {
			slog.Error("render page", "page", file, "error", err)
		}
	}), nil
}
