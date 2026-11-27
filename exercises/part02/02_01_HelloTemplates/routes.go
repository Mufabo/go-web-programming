package main

import (
	"net/http"
)

// routes returns the handler that answers every request to the application.
//
// Use render (in templates.go) to send a page from the templates folder:
//
//	render(w, "index.html", nil)
func routes() http.Handler {
	mux := http.NewServeMux()

	// Register your handlers here

	return mux
}
