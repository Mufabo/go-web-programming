package main

import (
	"database/sql"
	"net/http"
)

// gifPage is the data of gifs.html. An id of 0 means "there is none".
type gifPage struct {
	Count    int
	Current  int64
	Previous int64
	Next     int64
}

type application struct {
	// Add the repository for the images here
}

func newApplication(db *sql.DB) *application {
	return &application{}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/gifs", http.StatusSeeOther)
	})

	// Register your handlers here

	return mux
}
