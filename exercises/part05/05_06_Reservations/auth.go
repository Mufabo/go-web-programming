package main

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// The login machinery of Exercise 5.4, ready-made. app.users must have a
// method Authenticate(username, password string) error that returns
// errInvalidCredentials for a wrong username or password.

var errInvalidCredentials = errors.New("invalid username or password")

// sessionUserKey is the session key under which the name of the
// logged-in user is stored.
const sessionUserKey = "username"

type loginPage struct {
	Error string
	Next  string
}

func (app *application) loginForm(w http.ResponseWriter, r *http.Request) {
	render(w, "login.html", loginPage{Next: r.URL.Query().Get("next")})
}

func (app *application) login(w http.ResponseWriter, r *http.Request) {
	username := r.FormValue("username")
	next := r.FormValue("next")

	err := app.users.Authenticate(username, r.FormValue("password"))
	if errors.Is(err, errInvalidCredentials) {
		renderStatus(w, http.StatusUnauthorized, "login.html", loginPage{Error: "Wrong username or password.", Next: next})
		return
	} else if err != nil {
		serverError(w, err)
		return
	}

	app.sessions.Renew(w, r) // a new session id for the logged-in user
	app.sessions.Put(r, sessionUserKey, username)
	http.Redirect(w, r, safeNext(next), http.StatusSeeOther)
}

// safeNext accepts only paths within this application, so that a link to
// the login page cannot send the user to another site after logging in.
// Anything else is replaced with the front page.
func safeNext(next string) string {
	if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") {
		return "/" // not a path, or an address on another host
	}
	for _, c := range next {
		// Browsers treat a backslash like a slash, and remove tabs and line
		// breaks from an address before reading it: "/\t/evil.example"
		// would be read as "//evil.example".
		if c == '\\' || c < 0x20 || c == 0x7f {
			return "/"
		}
	}
	if u, err := url.Parse(next); err != nil || u.Scheme != "" || u.Host != "" {
		return "/"
	}
	return next
}

func (app *application) logout(w http.ResponseWriter, r *http.Request) {
	app.sessions.Destroy(w, r)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// currentUser returns the name of the logged-in user, or "" for an
// anonymous visitor.
func (app *application) currentUser(r *http.Request) string {
	name, _ := app.sessions.Get(r, sessionUserKey).(string)
	return name
}

// requireLogin lets only logged-in users through to next. Anonymous
// visitors are redirected to the login page, which sends them back
// afterwards.
func (app *application) requireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if app.currentUser(r) == "" {
			http.Redirect(w, r, "/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}
