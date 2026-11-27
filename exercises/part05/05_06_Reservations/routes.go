package main

import (
	"database/sql"
	"log"
	"net/http"
)

type application struct {
	sessions *sessionManager
	users    *accountRepository
}

func newApplication(db *sql.DB) *application {
	app := &application{sessions: newSessionManager(), users: &accountRepository{db: db}}
	// Two accounts for trying out the application.
	for _, name := range []string{"user1", "user2"} {
		if err := app.users.Create(name, name); err != nil {
			log.Fatal(err)
		}
	}
	return app
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/reservations", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /login", app.loginForm)
	mux.HandleFunc("POST /login", app.login)
	mux.HandleFunc("POST /logout", app.logout)

	// Register the handlers for listing and adding reservations here

	return app.sessions.Middleware(mux)
}
