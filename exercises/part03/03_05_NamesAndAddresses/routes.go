package main

import (
	"net/http"
)

type application struct {
	persons *personRepository
}

func newApplication(db *queryLogger) *application {
	return &application{persons: &personRepository{db: db}}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", app.list)
	return mux
}

func (app *application) list(w http.ResponseWriter, r *http.Request) {
	persons, err := app.persons.FindAll()
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "index.html", persons)
}
