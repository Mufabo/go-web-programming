package main

import (
	"fmt"
	"net/http"
)

type application struct {
	sessions *sessionManager
}

func newApplication() *application {
	return &application{sessions: newSessionManager()}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", app.hello)

	// The session middleware wraps the whole mux: every handler can use
	// app.sessions.Get and app.sessions.Put.
	return app.sessions.Middleware(mux)
}

func (app *application) hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hello there!")
}
