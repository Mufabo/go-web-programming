package main

import (
	"net/http"
)

// The Go code is ready. Your work in this exercise is templates/index.html.
func routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.FileServerFS(staticFiles))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { render(w, "index.html", nil) })
	return mux
}
