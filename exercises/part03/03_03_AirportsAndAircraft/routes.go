package main

import (
	"database/sql"
	"net/http"
	"strings"
)

type application struct {
	airports *airportRepository
	aircraft *aircraftRepository
}

func newApplication(db *sql.DB) *application {
	return &application{
		airports: &airportRepository{db: db},
		aircraft: &aircraftRepository{db: db},
	}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", app.menu)
	mux.HandleFunc("GET /aircraft", app.listAircraft)
	mux.HandleFunc("POST /aircraft", app.createAircraft)
	mux.HandleFunc("GET /airports", app.listAirports)
	mux.HandleFunc("POST /airports", app.createAirport)
	// Register the handler that assigns a home airport here
	return mux
}

func (app *application) menu(w http.ResponseWriter, r *http.Request) {
	render(w, "menu.html", nil)
}

func (app *application) listAircraft(w http.ResponseWriter, r *http.Request) {
	aircraft, err := app.aircraft.FindAll()
	if err != nil {
		serverError(w, err)
		return
	}
	airports, err := app.airports.FindAll()
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "aircraft.html", struct {
		Aircraft []Aircraft
		Airports []Airport
	}{aircraft, airports})
}

func (app *application) createAircraft(w http.ResponseWriter, r *http.Request) {
	if err := app.aircraft.Save(strings.TrimSpace(r.FormValue("name"))); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/aircraft", http.StatusSeeOther)
}

func (app *application) listAirports(w http.ResponseWriter, r *http.Request) {
	airports, err := app.airports.FindAll()
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "airports.html", airports)
}

func (app *application) createAirport(w http.ResponseWriter, r *http.Request) {
	identifier := strings.TrimSpace(r.FormValue("identifier"))
	name := strings.TrimSpace(r.FormValue("name"))
	if err := app.airports.Save(identifier, name); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/airports", http.StatusSeeOther)
}
