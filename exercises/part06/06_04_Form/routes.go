package main

import (
	"net/http"
)

// The Go code is ready. Your work in this exercise is templates/form2.html.
func routes() http.Handler {
	mux := http.NewServeMux()
	for _, page := range []string{"table1", "table2", "form1", "form2"} {
		mux.HandleFunc("GET /"+page, func(w http.ResponseWriter, r *http.Request) { render(w, page+".html", nil) })
	}
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { render(w, "index.html", nil) })
	mux.HandleFunc("POST /form", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})
	return mux
}
