package main

import (
	"database/sql"
	"net/http"
)

type application struct {
	messages *messageRepository
}

func newApplication(db *sql.DB) *application {
	return &application{messages: &messageRepository{db: db}}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/messages", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /messages", app.list)
	mux.HandleFunc("POST /messages", app.create)
	return mux
}

func (app *application) list(w http.ResponseWriter, r *http.Request) {
	messages, err := app.messages.FindAll()
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "messages.html", messages)
}

func (app *application) create(w http.ResponseWriter, r *http.Request) {
	if err := app.messages.Save(r.FormValue("content")); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/messages", http.StatusSeeOther)
}
