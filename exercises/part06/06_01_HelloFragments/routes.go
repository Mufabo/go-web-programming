package main

import (
	"net/http"
)

// The Go code is ready. Your work in this exercise is in the templates folder.
func routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { render(w, "index.html", nil) })
	mux.HandleFunc("GET /list", func(w http.ResponseWriter, r *http.Request) { render(w, "list.html", nil) })
	mux.HandleFunc("GET /form", func(w http.ResponseWriter, r *http.Request) { render(w, "form.html", nil) })
	mux.HandleFunc("POST /form", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})
	return mux
}
