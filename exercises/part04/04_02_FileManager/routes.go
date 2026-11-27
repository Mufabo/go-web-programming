package main

import (
	"database/sql"
	"net/http"
)

type application struct {
	// Add the repository for files here
}

func newApplication(db *sql.DB) *application {
	return &application{}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/files", http.StatusSeeOther)
	})

	// Register your handlers here

	return mux
}
