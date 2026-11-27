package main

import (
	"database/sql"
	"net/http"
	"strings"
)

type application struct {
	clients  *clientRepository
	accounts *accountRepository
}

func newApplication(db *sql.DB) *application {
	return &application{
		clients:  &clientRepository{db: db},
		accounts: &accountRepository{db: db},
	}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", app.list)
	mux.HandleFunc("POST /{$}", app.add)
	return mux
}

func (app *application) list(w http.ResponseWriter, r *http.Request) {
	rows, err := app.accounts.FindAllWithClients()
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "index.html", rows)
}

func (app *application) add(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.FormValue("name"))
	iban := strings.TrimSpace(r.FormValue("iban"))
	if name == "" || iban == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	client, err := app.clients.FindOrCreate(name)
	if err != nil {
		serverError(w, err)
		return
	}
	account, err := app.accounts.FindOrCreate(iban)
	if err != nil {
		serverError(w, err)
		return
	}

	// Connect the account to the client here
	_, _ = client, account

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
