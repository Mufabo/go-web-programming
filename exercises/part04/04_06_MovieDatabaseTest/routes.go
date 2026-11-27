package main

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

type application struct {
	actors *actorRepository
	movies *movieRepository
}

func newApplication(db *sql.DB) *application {
	return &application{actors: &actorRepository{db}, movies: &movieRepository{db}}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { render(w, "menu.html", nil) })
	mux.HandleFunc("GET /actors", app.listActors)
	mux.HandleFunc("POST /actors", app.createActor)
	mux.HandleFunc("GET /actors/{id}", app.showActor)
	mux.HandleFunc("POST /actors/{id}/delete", app.deleteActor)
	mux.HandleFunc("POST /actors/{id}/movies", app.addActorToMovie)
	mux.HandleFunc("GET /movies", app.listMovies)
	mux.HandleFunc("POST /movies", app.createMovie)
	mux.HandleFunc("POST /movies/{id}/delete", app.deleteMovie)
	return mux
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return 0, false
	}
	return id, true
}

func (app *application) listActors(w http.ResponseWriter, r *http.Request) {
	actors, err := app.actors.FindAll()
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "actors.html", actors)
}

func (app *application) createActor(w http.ResponseWriter, r *http.Request) {
	if err := app.actors.Save(strings.TrimSpace(r.FormValue("name"))); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/actors", http.StatusSeeOther)
}

func (app *application) showActor(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	actor, err := app.actors.FindByID(id)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	movies, err := app.movies.FindWithoutActor(id)
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "actor.html", struct {
		Actor  Actor
		Movies []Movie
	}{actor, movies})
}

func (app *application) deleteActor(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := app.actors.Delete(id); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/actors", http.StatusSeeOther)
}

func (app *application) addActorToMovie(w http.ResponseWriter, r *http.Request) {
	actorID, ok := pathID(w, r)
	if !ok {
		return
	}
	movieID, err := strconv.ParseInt(r.FormValue("movieId"), 10, 64)
	if err != nil {
		http.Error(w, "choose a movie", http.StatusBadRequest)
		return
	}
	if err := app.movies.AddActor(movieID, actorID); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/actors", http.StatusSeeOther)
}

func (app *application) listMovies(w http.ResponseWriter, r *http.Request) {
	movies, err := app.movies.FindAll()
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "movies.html", movies)
}

func (app *application) createMovie(w http.ResponseWriter, r *http.Request) {
	minutes, err := strconv.Atoi(r.FormValue("lengthInMinutes"))
	if err != nil || minutes <= 0 {
		http.Error(w, "the length must be a positive whole number", http.StatusBadRequest)
		return
	}
	if err := app.movies.Save(strings.TrimSpace(r.FormValue("name")), minutes); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/movies", http.StatusSeeOther)
}

func (app *application) deleteMovie(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := app.movies.Delete(id); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/movies", http.StatusSeeOther)
}
