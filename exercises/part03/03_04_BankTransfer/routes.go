package main

import (
	"database/sql"
	"net/http"
	"strconv"
)

type application struct {
	accounts *accountRepository
}

func newApplication(db *sql.DB) *application {
	return &application{accounts: &accountRepository{db: db}}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", app.list)
	mux.HandleFunc("POST /{$}", app.transfer)
	return mux
}

func (app *application) list(w http.ResponseWriter, r *http.Request) {
	accounts, err := app.accounts.FindAll()
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "index.html", accounts)
}

// transfer moves money from one account to another. It has problems: find
// them and fix them.
func (app *application) transfer(w http.ResponseWriter, r *http.Request) {
	from := r.FormValue("from")
	to := r.FormValue("to")
	amount, err := strconv.Atoi(r.FormValue("amount"))
	if err != nil {
		http.Error(w, "the amount must be a whole number", http.StatusBadRequest)
		return
	}

	if err := app.accounts.AddToBalance(to, amount); err != nil {
		serverError(w, err)
		return
	}
	if err := app.accounts.AddToBalance(from, -amount); err != nil {
		serverError(w, err)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
