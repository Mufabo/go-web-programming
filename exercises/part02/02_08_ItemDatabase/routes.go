package main

import (
	"database/sql"
	"log"
	"net/http"
)

type application struct {
	items *itemRepository
}

func newApplication(db *sql.DB) *application {
	return &application{items: &itemRepository{db: db}}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", app.list)
	// Register a handler for POST requests to the root path here
	return mux
}

func (app *application) list(w http.ResponseWriter, r *http.Request) {
	items, err := app.items.FindAll()
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "index.html", items)
}

// serverError logs err and answers with 500 Internal Server Error.
func serverError(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
}
