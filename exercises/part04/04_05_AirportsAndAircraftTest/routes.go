package main

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
)

type application struct {
	airports *airportService
	aircraft *aircraftRepository
}

func newApplication(db *sql.DB) *application {
	return &application{
		airports: &airportService{airports: &airportRepository{db: db}},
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
	mux.HandleFunc("POST /aircraft/{id}/airport", app.assignAirport)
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
	airports, err := app.airports.List()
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
	airports, err := app.airports.List()
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "airports.html", airports)
}

func (app *application) createAirport(w http.ResponseWriter, r *http.Request) {
	identifier := strings.TrimSpace(r.FormValue("identifier"))
	name := strings.TrimSpace(r.FormValue("name"))
	if err := app.airports.Create(identifier, name); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/airports", http.StatusSeeOther)
}

func (app *application) assignAirport(w http.ResponseWriter, r *http.Request) {
	aircraftID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	airportID, err := strconv.ParseInt(r.FormValue("airportId"), 10, 64)
	if err != nil {
		http.Error(w, "bad airport", http.StatusBadRequest)
		return
	}
	if err := app.aircraft.SetAirport(aircraftID, airportID); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/aircraft", http.StatusSeeOther)
}
