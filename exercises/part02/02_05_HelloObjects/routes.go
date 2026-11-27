package main

import (
	"net/http"
	"strings"
	"sync"
)

type application struct {
	mu    sync.Mutex // guards items
	items []Item
}

func newApplication() *application {
	return &application{
		items: []Item{{Name: "Wizard hat", Type: "pointy"}},
	}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	// Register a handler for GET requests to the root path here
	mux.HandleFunc("POST /{$}", app.addItem)
	return mux
}

// addItem adds an item. Do not change it yet: forms are the topic of
// Section 2.2.
func (app *application) addItem(w http.ResponseWriter, r *http.Request) {
	item := Item{
		Name: strings.TrimSpace(r.FormValue("name")),
		Type: strings.TrimSpace(r.FormValue("type")),
	}

	app.mu.Lock()
	app.items = append(app.items, item)
	app.mu.Unlock()

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
