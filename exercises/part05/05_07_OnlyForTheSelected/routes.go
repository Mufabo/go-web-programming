package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
)

type application struct {
	sessions *sessionManager
	users    *accountRepository
}

func newApplication(db *sql.DB) *application {
	app := &application{sessions: newSessionManager(), users: &accountRepository{db: db}}
	accounts := []struct {
		name        string
		authorities []string
	}{
		{"larry", []string{"USER"}},
		{"moe", []string{"USER", "ADMIN"}},
		{"curly", []string{"ADMIN"}},
		{"shemp", []string{"GUEST"}},
	}
	for _, a := range accounts {
		if err := app.users.Create(a.name, a.name, a.authorities...); err != nil { // the password is the name
			log.Fatal(err)
		}
	}
	return app
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/happypath", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /login", app.loginForm)
	mux.HandleFunc("POST /login", app.login)
	mux.HandleFunc("POST /logout", app.logout)

	// Protect these paths as the exercise describes.
	mux.HandleFunc("GET /happypath", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "Happy!") })
	mux.HandleFunc("GET /secretpath", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "Secret!") })
	mux.HandleFunc("GET /adminpath", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "Admin!") })

	return app.sessions.Middleware(mux)
}
