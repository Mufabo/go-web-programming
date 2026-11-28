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
// restarts, it cannot be shared by several servers, and it starts a session
// for every visitor -- also for a program that never sends the cookie back,
// whose sessions take up memory until they expire. Real applications keep
// sessions in a database or use a library such as
// github.com/alexedwards/scs.
type sessionManager struct {
	mu        sync.Mutex
	sessions  map[string]*session
	lifetime  time.Duration // how long a session lives after it was started or renewed
	lastSweep time.Time     // when the expired sessions were last removed

	// secure adds the Secure attribute to the session cookie, so that the
	// browser sends it only over HTTPS. Set it to true in production. It is
	// false by default, because the exercises are run over plain HTTP.
	secure bool
}

// sweepInterval is how often the expired sessions are removed from memory.
const sweepInterval = time.Minute

type session struct {
	id      string
	values  map[string]any
	expires time.Time
}

const sessionCookieName = "session_id"

type sessionContextKey struct{}

func newSessionManager() *sessionManager {
	return &sessionManager{sessions: map[string]*session{}, lifetime: 24 * time.Hour, lastSweep: time.Now()}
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
	return s
}

// start creates a new, empty session and sends its id to the browser.
func (m *sessionManager) start(w http.ResponseWriter) *session {
	s := &session{id: rand.Text(), values: map[string]any{}, expires: time.Now().Add(m.lifetime)}
	m.mu.Lock()
	m.sweep()
	m.sessions[s.id] = s
	m.mu.Unlock()
	m.setSessionCookie(w, s.id, int(m.lifetime.Seconds()))
	return s
}

// sweep removes the expired sessions, at most once in sweepInterval.
// Without it, the session of a browser that never returns would stay in
// memory forever. The caller must hold m.mu.
func (m *sessionManager) sweep() {
	now := time.Now()
	if now.Sub(m.lastSweep) < sweepInterval {
		return
	}
	m.lastSweep = now
	for id, s := range m.sessions {
		if now.After(s.expires) {
			delete(m.sessions, id)
		}
	}
}

func (m *sessionManager) setSessionCookie(w http.ResponseWriter, id string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    id,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,                 // JavaScript cannot read the cookie
		SameSite: http.SameSiteLaxMode, // not sent with cross-site POST requests
		Secure:   m.secure,             // sent only over HTTPS, when switched on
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
	s.expires = time.Now().Add(m.lifetime)
	m.sessions[s.id] = s
	m.setSessionCookie(w, s.id, int(m.lifetime.Seconds()))
}

// Destroy ends the session and tells the browser to forget its cookie.
func (m *sessionManager) Destroy(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := current(r)
	delete(m.sessions, s.id)
	s.values = map[string]any{}
	m.setSessionCookie(w, "", -1)
}
