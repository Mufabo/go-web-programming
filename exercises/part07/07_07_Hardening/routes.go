package main

import (
	"net/http"
	"strings"
	"sync"
)

type application struct {
	mu    sync.Mutex
	notes []string
}

func newApplication() *application {
	return &application{notes: []string{"Welcome to the notice board!"}}
}

// routes returns the handler of the whole application.
//
// Part 1: wrap the mux with http.CrossOriginProtection, so that a POST that
// a browser sends from another site is answered with 403 Forbidden.
//
// Part 2: wrap the result with securityHeaders (in middleware.go), so that
// every response carries the security headers, the 403 included.
func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", app.list)
	mux.HandleFunc("POST /notes", app.add)
	return mux
}

func (app *application) list(w http.ResponseWriter, r *http.Request) {
	app.mu.Lock()
	notes := append([]string(nil), app.notes...)
	app.mu.Unlock()
	render(w, "notes.html", notes)
}

// add stores the note from the form and redirects back to the list.
func (app *application) add(w http.ResponseWriter, r *http.Request) {
	note := strings.TrimSpace(r.FormValue("note"))
	if note == "" {
		http.Error(w, "the note is empty", http.StatusBadRequest)
		return
	}
	app.mu.Lock()
	app.notes = append(app.notes, note)
	app.mu.Unlock()
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
