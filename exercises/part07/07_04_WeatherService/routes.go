package main

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

type application struct {
	locations *locationService
}

func newApplication(db *sql.DB) *application {
	return &application{locations: &locationService{locations: &locationRepository{db: db}}}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/locations", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /locations", app.list)
	mux.HandleFunc("GET /locations/{id}", app.show)
	mux.HandleFunc("POST /locations", app.add)
	// Register the handler for POST /flushcaches here
	return mux
}

func (app *application) list(w http.ResponseWriter, r *http.Request) {
	locations, err := app.locations.List()
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "locations.html", locations)
}

func (app *application) show(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	location, err := app.locations.Get(id)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	render(w, "location.html", location)
}

func (app *application) add(w http.ResponseWriter, r *http.Request) {
	lat, err1 := strconv.ParseFloat(r.FormValue("latitude"), 64)
	lon, err2 := strconv.ParseFloat(r.FormValue("longitude"), 64)
	name := strings.TrimSpace(r.FormValue("name"))
	if err1 != nil || err2 != nil || name == "" {
		http.Error(w, "the name, latitude and longitude are required", http.StatusBadRequest)
		return
	}
	if err := app.locations.Add(Location{Name: name, Latitude: lat, Longitude: lon}); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/locations", http.StatusSeeOther)
}
