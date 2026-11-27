package main

import (
	"database/sql"
	"net/http"
	"strings"
)

type messagesPage struct {
	Username string
	CanPost  bool // whether the user may post messages
	Messages []string
}

type application struct {
	sessions *sessionManager
	users    *memoryUsers
	db       *sql.DB
}

func newApplication(db *sql.DB) *application {
	return &application{sessions: newSessionManager(), users: newMemoryUsers(), db: db}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/messages", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /login", app.loginForm)
	mux.HandleFunc("POST /login", app.login)
	mux.Handle("GET /messages", app.requireLogin(http.HandlerFunc(app.listMessages)))
	mux.Handle("POST /messages", app.requireLogin(http.HandlerFunc(app.addMessage)))
	return app.sessions.Middleware(mux)
}

func (app *application) listMessages(w http.ResponseWriter, r *http.Request) {
	rows, err := app.db.Query("SELECT content FROM message ORDER BY id")
	if err != nil {
		serverError(w, err)
		return
	}
	defer rows.Close()
	page := messagesPage{Username: app.currentUser(r)}
	for rows.Next() {
		var content string
		if err := rows.Scan(&content); err != nil {
			serverError(w, err)
			return
		}
		page.Messages = append(page.Messages, content)
	}
	render(w, "messages.html", page)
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
