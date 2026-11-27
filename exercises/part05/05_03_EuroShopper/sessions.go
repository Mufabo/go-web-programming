package main

import (
	"context"
	"crypto/rand"
	"net/http"
	"sync"
	"time"
)

// sessionManager keeps a session for every browser that visits the
// application. The session data lives in the server's memory; the browser
// only gets a cookie with a long random session id.
//
// This is deliberately simple. It forgets all sessions when the program
// restarts, and it cannot be shared by several servers. Real applications
// keep sessions in a database or use a library such as
// github.com/alexedwards/scs.
type sessionManager struct {
	mu       sync.Mutex
	sessions map[string]*session
	lifetime time.Duration // how long an unused session stays alive
}

type session struct {
	id      string
	values  map[string]any
	expires time.Time
}

const sessionCookieName = "session_id"

type sessionContextKey struct{}

func newSessionManager() *sessionManager {
	return &sessionManager{sessions: map[string]*session{}, lifetime: 24 * time.Hour}
}

// Middleware finds the session of each request -- or starts a new one --
// before passing the request on to next. Handlers then use Get, Put,
// Remove, Renew and Destroy to work with the session.
func (m *sessionManager) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s := m.find(r)
		if s == nil {
			s = m.start(w)
		}
		ctx := context.WithValue(r.Context(), sessionContextKey{}, s)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// find returns the live session whose id is in the request's cookie, or nil.
func (m *sessionManager) find(r *http.Request) *session {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.sessions[cookie.Value]
	if s == nil || time.Now().After(s.expires) {
		delete(m.sessions, cookie.Value)
		return nil
	}
	s.expires = time.Now().Add(m.lifetime)
	return s
}

// start creates a new, empty session and sends its id to the browser.
func (m *sessionManager) start(w http.ResponseWriter) *session {
	s := &session{id: rand.Text(), values: map[string]any{}, expires: time.Now().Add(m.lifetime)}
	m.mu.Lock()
	m.sessions[s.id] = s
	m.mu.Unlock()
	setSessionCookie(w, s.id, int(m.lifetime.Seconds()))
	return s
}

func setSessionCookie(w http.ResponseWriter, id string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    id,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,                 // JavaScript cannot read the cookie
		SameSite: http.SameSiteLaxMode, // not sent with cross-site POST requests
	})
}

// current returns the session that Middleware attached to the request.
func current(r *http.Request) *session {
	s, ok := r.Context().Value(sessionContextKey{}).(*session)
	if !ok {
		panic("no session in the request: wrap the handler with sessionManager.Middleware")
	}
	return s
}

// Get returns the value stored under key in the session, or nil.
func (m *sessionManager) Get(r *http.Request, key string) any {
	m.mu.Lock()
	defer m.mu.Unlock()
	return current(r).values[key]
}

// Put stores value under key in the session.
func (m *sessionManager) Put(r *http.Request, key string, value any) {
	m.mu.Lock()
	defer m.mu.Unlock()
	current(r).values[key] = value
}

// Remove deletes key from the session.
func (m *sessionManager) Remove(r *http.Request, key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(current(r).values, key)
}

// Renew gives the session a new id, keeping its data. Call it when a user
// logs in, so that an id that someone else may have seen before the login
// becomes worthless.
func (m *sessionManager) Renew(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := current(r)
	delete(m.sessions, s.id)
	s.id = rand.Text()
	m.sessions[s.id] = s
	setSessionCookie(w, s.id, int(m.lifetime.Seconds()))
}

// Destroy ends the session and tells the browser to forget its cookie.
func (m *sessionManager) Destroy(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := current(r)
	delete(m.sessions, s.id)
	s.values = map[string]any{}
	setSessionCookie(w, "", -1)
}
