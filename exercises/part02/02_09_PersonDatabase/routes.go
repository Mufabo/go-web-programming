package main

import (
	"database/sql"
	"net/http"
)

type application struct {
	// Add the person repository here
}

func newApplication(db *sql.DB) *application {
	return &application{}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	// Register your handlers here

	return mux
}
