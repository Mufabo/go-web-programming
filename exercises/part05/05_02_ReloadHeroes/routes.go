package main

import (
	"database/sql"
	"net/http"
)

type application struct {
	sessions *sessionManager
	reloads  *reloadRepository
}

func newApplication(db *sql.DB) *application {
	return &application{sessions: newSessionManager(), reloads: &reloadRepository{db: db}}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", app.reload)
	return app.sessions.Middleware(mux)
}

func (app *application) reload(w http.ResponseWriter, r *http.Request) {
	scores, err := app.reloads.FindAll()
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "index.html", struct {
		Status ReloadStatus
		Scores []ReloadStatus
	}{ReloadStatus{}, scores})
}
