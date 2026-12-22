package main

import (
	"database/sql"
	"net/http"
	"strings"
)

// maxwell is the only user of the application.
const maxwell = "maxwell_smart"

type application struct {
	sessions *sessionManager
	db       *sql.DB

	// passwordHash is the bcrypt hash of Maxwell's password. Compute it in
	// newApplication; the login handler compares passwords with it.
	passwordHash []byte
}

func newApplication(db *sql.DB) *application {
	return &application{sessions: newSessionManager(), db: db}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/messages", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /messages", app.listMessages)
	mux.HandleFunc("POST /messages", app.addMessage)

	// Register the login and logout handlers here, and make the message
	// pages require a login.

	return app.sessions.Middleware(mux)
}

func (app *application) listMessages(w http.ResponseWriter, r *http.Request) {
	rows, err := app.db.Query("SELECT content FROM message ORDER BY id")
	if err != nil {
		serverError(w, err)
		return
	}
	defer rows.Close()
	var messages []string
	for rows.Next() {
		var content string
		if err := rows.Scan(&content); err != nil {
			serverError(w, err)
			return
		}
		messages = append(messages, content)
	}
	render(w, "messages.html", messages)
}

func (app *application) addMessage(w http.ResponseWriter, r *http.Request) {
	if content := strings.TrimSpace(r.FormValue("content")); content != "" {
		if _, err := app.db.Exec("INSERT INTO message (content) VALUES (?)", content); err != nil {
			serverError(w, err)
			return
		}
	}
	http.Redirect(w, r, "/messages", http.StatusSeeOther)
}
