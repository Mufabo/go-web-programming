package main

import (
	"net/http"
)

type application struct {
	config config
}

func newApplication(cfg config) *application {
	return &application{config: cfg}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", app.home)
	// Register the handler for GET /environment here
	return mux
}

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	render(w, "index.html", app.config)
}
