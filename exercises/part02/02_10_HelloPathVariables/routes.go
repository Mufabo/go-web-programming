package main

import (
	"net/http"
)

type application struct {
	// items is only read after newApplication returns, never changed, so
	// it needs no mutex.
	items map[string]Item
}

func newApplication() *application {
	return &application{
		items: map[string]Item{
			"default":   {Name: "Hat", Type: "default"},
			"ascot":     {Name: "Ascot cap", Type: "hat"},
			"balaclava": {Name: "Balaclava", Type: "hat"},
			"bicorne":   {Name: "Bicorne", Type: "hat"},
			"busby":     {Name: "Busby", Type: "hat"},
			"capotain":  {Name: "Capotain", Type: "hat"},
			"homburg":   {Name: "Homburg", Type: "hat"},
			"montera":   {Name: "Montera", Type: "hat"},
		},
	}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", app.home)
	// Register a handler for the other paths here
	return mux
}

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	render(w, "index.html", app.items["default"])
}
