package main

import (
	"net/url"
	"strings"
)

// sessionUserKey is the session key under which the name of the
// logged-in user is stored.
const sessionUserKey = "username"

// loginPage is the data of login.html: an error message to show (if any),
// and the address to return to after logging in.
type loginPage struct {
	Error string
	Next  string
}

// safeNext accepts only paths within this application, so that a link to
// the login page cannot send the user to another site after logging in.
// Anything else is replaced with the front page. Use it for the redirect
// after a successful login.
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

// Write these here, following the examples of the chapter:
//
//	loginForm     GET /login: shows login.html; the page gets the value of
//	              the query parameter next, so that the form can send it on
//	login         POST /login: checks the username and the password
//	logout        POST /logout: ends the session
//	currentUser   the name of the logged-in user, or ""
//	requireLogin  middleware that lets only logged-in users through
//
// renderStatus (templates.go) shows a page with another status than 200,
// and app.sessions has the methods Renew and Destroy.
