package main

import (
	"database/sql"
	"net/http"
	"strings"
)

type Message struct {
	Author  string
	Content string
}

type application struct {
	sessions *sessionManager
	users    *accountRepository
	db       *sql.DB
}

func newApplication(db *sql.DB) *application {
	return &application{sessions: newSessionManager(), users: &accountRepository{db: db}, db: db}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/messages", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /login", app.loginForm)
	mux.HandleFunc("POST /login", app.login)
	mux.HandleFunc("POST /logout", app.logout)
	mux.HandleFunc("GET /accounts", app.listAccounts)
	mux.HandleFunc("POST /accounts", app.createAccount)
	mux.Handle("GET /messages", app.requireLogin(http.HandlerFunc(app.listMessages)))
	mux.Handle("POST /messages", app.requireLogin(http.HandlerFunc(app.addMessage)))
	return app.sessions.Middleware(mux)
}

func (app *application) listAccounts(w http.ResponseWriter, r *http.Request) {
	names, err := app.users.Usernames()
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "accounts.html", names)
}

func (app *application) createAccount(w http.ResponseWriter, r *http.Request) {
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")
	if username == "" || password == "" {
		http.Error(w, "the username and the password are required", http.StatusBadRequest)
		return
	}
	// bcrypt uses at most 72 bytes of a password, and refuses longer ones.
	if len(password) > 72 {
		http.Error(w, "the password may be at most 72 bytes long", http.StatusBadRequest)
		return
	}
	if err := app.users.Create(username, password); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/accounts", http.StatusSeeOther)
}

func (app *application) listMessages(w http.ResponseWriter, r *http.Request) {
	rows, err := app.db.Query("SELECT author, content FROM message ORDER BY id")
	if err != nil {
		serverError(w, err)
		return
	}
	defer rows.Close()
	var messages []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.Author, &m.Content); err != nil {
			serverError(w, err)
			return
		}
		messages = append(messages, m)
	}
	render(w, "messages.html", messages)
}

func (app *application) addMessage(w http.ResponseWriter, r *http.Request) {
	if content := strings.TrimSpace(r.FormValue("content")); content != "" {
		_, err := app.db.Exec("INSERT INTO message (author, content) VALUES (?, ?)", app.currentUser(r), content)
		if err != nil {
			serverError(w, err)
			return
		}
	}
	http.Redirect(w, r, "/messages", http.StatusSeeOther)
}
