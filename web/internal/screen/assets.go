package screen

import (
	"bytes"
	"embed"
	"html/template"
	"io/fs"
	"net/http"
)

// assets holds the templates and the static files the binary serves.
//
//go:embed templates/*.html static/*
var assets embed.FS

// pages is the set of page templates. Each one is a whole page; htmx selects #view out of
// it for an in-place update.
var pages = template.Must(template.New("pages").Funcs(template.FuncMap{
	"statusName":    statusName,
	"priorityName":  priorityName,
	"statusPill":    statusPill,
	"priorityLabel": priorityLabel,
	"ago":           relativeTime,
	"initials":      initials,
}).ParseFS(assets, "templates/*.html"))

// staticFiles is the embedded static folder, served under /static/.
var staticFiles fs.FS = mustSub(assets, "static")

func mustSub(fsys fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		panic(err)
	}
	return sub
}

// render writes one page template. A template that fails is a bug, so the caller gets a
// plain 500 and the cause goes to the log.
func (s *server) render(w http.ResponseWriter, status int, name string, data any) {
	var body bytes.Buffer
	if err := pages.ExecuteTemplate(&body, name, data); err != nil {
		s.log.Error("render failed", "template", name, "err", err)
		http.Error(w, "Cannot render the page.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = body.WriteTo(w)
}
