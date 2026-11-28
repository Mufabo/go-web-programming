package main

import (
	"database/sql"
	"net/http"
)

type application struct {
	jokes jokeSource
	votes *voteRepository
}

func newApplication(db *sql.DB, jokes jokeSource) *application {
	return &application{
		jokes: jokes,
		votes: &voteRepository{db: db},
	}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/jokes", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /jokes", app.showJoke)
	mux.HandleFunc("POST /jokes/{id}/vote", app.vote)
	return mux
}

func (app *application) showJoke(w http.ResponseWriter, r *http.Request) {
	joke, err := app.jokes.RandomJoke(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	vote, err := app.votes.FindByJokeID(joke.ID)
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "jokes.html", struct {
		Joke Joke
		Vote Vote
	}{joke, vote})
}

func (app *application) vote(w http.ResponseWriter, r *http.Request) {
	var up, down int
	switch r.FormValue("value") {
	case "up":
		up = 1
	case "down":
		down = 1
	default:
		http.Error(w, "the vote must be up or down", http.StatusBadRequest)
		return
	}
	if err := app.votes.Add(r.PathValue("id"), up, down); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/jokes", http.StatusSeeOther)
}
