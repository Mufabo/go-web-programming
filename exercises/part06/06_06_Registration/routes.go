package main

import (
	"database/sql"
	"net/http"
)

// formPage is the data of form.html: the values the user has entered, and
// the error messages to show next to the fields.
type formPage struct {
	Values Registration
	Errors map[string]string
}

type application struct {
	registrations *registrationRepository
}

func newApplication(db *sql.DB) *application {
	return &application{registrations: &registrationRepository{db: db}}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/registrations", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /registrations", app.form)
	mux.HandleFunc("POST /registrations", app.register)
	mux.HandleFunc("GET /success", func(w http.ResponseWriter, r *http.Request) { render(w, "success.html", nil) })
	return mux
}

func (app *application) form(w http.ResponseWriter, r *http.Request) {
	render(w, "form.html", formPage{})
}

func (app *application) register(w http.ResponseWriter, r *http.Request) {
	var registration Registration
	if err := bindForm(r, &registration); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Validate the registration here

	if err := app.registrations.Save(registration); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/success", http.StatusSeeOther)
}
