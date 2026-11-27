package main

import (
	"net/http"
	"slices"
	"strings"
	"sync"
)

type application struct {
	mu    sync.Mutex // guards items
	items []Item
}

func newApplication() *application {
	return &application{
		items: []Item{newItem("Wizard hat", "pointy")},
	}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", app.list)
	mux.HandleFunc("POST /{$}", app.add)
	// Register a handler for the page of a single item here
	return mux
}

func (app *application) list(w http.ResponseWriter, r *http.Request) {
	app.mu.Lock()
	items := slices.Clone(app.items)
	app.mu.Unlock()

	render(w, "index.html", items)
}

func (app *application) add(w http.ResponseWriter, r *http.Request) {
	item := newItem(strings.TrimSpace(r.FormValue("name")), strings.TrimSpace(r.FormValue("type")))

	app.mu.Lock()
	app.items = append(app.items, item)
	app.mu.Unlock()

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
