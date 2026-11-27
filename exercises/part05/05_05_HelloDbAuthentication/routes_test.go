package main

import (
	"database/sql"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// client is a test client that remembers cookies between requests, like a
// browser does. Each client is a different "user" with a session of its own.
type client struct {
	t       *testing.T
	handler http.Handler
	cookies map[string]*http.Cookie
}

func newClient(t *testing.T, handler http.Handler) *client {
	return &client{t: t, handler: handler, cookies: map[string]*http.Cookie{}}
}

// do sends a request with the client's cookies and stores the cookies the
// server sets. If form is not nil, it is sent as a submitted HTML form.
func (c *client) do(method, target string, form url.Values) *httptest.ResponseRecorder {
	c.t.Helper()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	request := httptest.NewRequest(method, target, body)
	if form != nil {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for _, cookie := range c.cookies {
		request.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	c.handler.ServeHTTP(recorder, request)
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.MaxAge < 0 {
			delete(c.cookies, cookie.Name)
		} else {
			c.cookies[cookie.Name] = cookie
		}
	}
	return recorder
}

// get fetches target and returns the status code and the body.
func (c *client) get(target string) (int, string) {
	c.t.Helper()
	response := c.do(http.MethodGet, target, nil)
	return response.Code, response.Body.String()
}

// post sends form to target and returns the status code and the Location
// header of the response.
func (c *client) post(target string, form url.Values) (int, string) {
	c.t.Helper()
	response := c.do(http.MethodPost, target, form)
	return response.Code, response.Header().Get("Location")
}

func isRedirect(code int) bool {
	return code == http.StatusSeeOther || code == http.StatusFound
}

func testApp(t *testing.T) (*sql.DB, http.Handler) {
	t.Helper()
	db, err := openDatabase(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db, newApplication(db).routes()
}

func createAccount(t *testing.T, c *client, username, password string) {
	t.Helper()
	if code, _ := c.post("/accounts", url.Values{"username": {username}, "password": {password}}); !isRedirect(code) {
		t.Fatalf("creating an account should redirect, was %d", code)
	}
}

func storedHash(t *testing.T, db *sql.DB, username string) string {
	t.Helper()
	var hash string
	if err := db.QueryRow("SELECT password_hash FROM account WHERE username = ?", username).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	return hash
}

func TestPasswordsAreHashed(t *testing.T) {
	db, handler := testApp(t)
	createAccount(t, newClient(t, handler), "ada", "lovelace")
	hash := storedHash(t, db, "ada")
	if hash == "lovelace" || strings.Contains(hash, "lovelace") {
		t.Fatal("the password must not be stored in plain text")
	}
	if !strings.HasPrefix(hash, "$2a$") {
		t.Errorf("the password should be stored as a bcrypt hash, which starts with $2a$; stored %q", hash)
	}
}

func TestSamePasswordGivesDifferentHashes(t *testing.T) {
	db, handler := testApp(t)
	c := newClient(t, handler)
	createAccount(t, c, "huey", "same password")
	createAccount(t, c, "dewey", "same password")
	if storedHash(t, db, "huey") == storedHash(t, db, "dewey") {
		t.Error("two accounts with the same password should get different hashes: bcrypt adds a random salt")
	}
}

func TestLoginWithStoredAccount(t *testing.T) {
	_, handler := testApp(t)
	createAccount(t, newClient(t, handler), "grace", "hopper")

	if code, _ := newClient(t, handler).post("/login", url.Values{"username": {"grace"}, "password": {"wrong"}}); code != http.StatusUnauthorized {
		t.Errorf("a wrong password should be answered with 401, was %d", code)
	}

	grace := newClient(t, handler)
	if code, _ := grace.post("/login", url.Values{"username": {"grace"}, "password": {"hopper"}, "next": {"/messages"}}); !isRedirect(code) {
		t.Fatalf("logging in with the right password should redirect, was %d", code)
	}
	grace.post("/messages", url.Values{"content": {"Hello, world"}})
	if _, body := grace.get("/messages"); !strings.Contains(body, "grace: Hello, world") {
		t.Error("a logged-in user should be able to post a message, shown with her name")
	}
}
