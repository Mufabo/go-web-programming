package main

import (
	"database/sql"
	"fmt"
	"net/http"
)

type application struct {
	games  *gameRepository
	scores *scoreRepository
}

func newApplication(db *sql.DB) *application {
	return &application{games: &gameRepository{db}, scores: &scoreRepository{db}}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Score service: see /games")
	})

	// Register the handlers of the API here

	return mux
}
