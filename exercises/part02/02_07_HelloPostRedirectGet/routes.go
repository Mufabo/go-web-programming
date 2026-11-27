package main

import (
	"net/http"
	"slices"
	"sync"
)

type application struct {
	mu    sync.Mutex // guards notes
	notes []string
}

func newApplication() *application {
	return &application{}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", app.list)
	// Register a handler for POST requests to the root path here
	return mux
}

func (app *application) list(w http.ResponseWriter, r *http.Request) {
	app.mu.Lock()
	notes := slices.Clone(app.notes)
	app.mu.Unlock()

	render(w, "index.html", notes)
}
