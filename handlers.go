package main

import (
	"html/template"
	"io/fs"
	"log"
	"net/http"
)

func newHandler(cfg *Config, tmplFS fs.FS) http.HandlerFunc {
	funcMap := template.FuncMap{
		"safeCSS": func(s string) template.CSS {
			return template.CSS(s)
		},
		"safeHTMLAttr": func(s string) template.HTMLAttr {
			return template.HTMLAttr(s)
		},
	}

	tmpl := template.Must(
		template.New("index.html").Funcs(funcMap).ParseFS(tmplFS, "templates/index.html"),
	)

	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.Execute(w, cfg); err != nil {
			log.Printf("template error: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	}
}
