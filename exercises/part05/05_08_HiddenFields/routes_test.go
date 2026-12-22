package main

import (
	"database/sql"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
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
	db.Exec("INSERT INTO message (content) VALUES ('Jeff Davis')")
	return db, newApplication(db).routes()
}

func loggedIn(t *testing.T, handler http.Handler, username, password string) *client {
	t.Helper()
	c := newClient(t, handler)
	if code, _ := c.post("/login", url.Values{"username": {username}, "password": {password}}); !isRedirect(code) {
		t.Fatalf("logging in as %s/%s should succeed, got status %d", username, password, code)
	}
	return c
}

func TestMessagesRequireLogin(t *testing.T) {
	_, handler := testApp(t)
	response := newClient(t, handler).do(http.MethodGet, "/messages", nil)
	if strings.Contains(response.Body.String(), "Jeff Davis") || !isRedirect(response.Code) {
		t.Errorf("an anonymous visitor should be redirected to the login page, got %d", response.Code)
	}
}

func TestWrongPasswordIsRejected(t *testing.T) {
	_, handler := testApp(t)
	loggedIn(t, handler, "user", "password") // the right password is accepted
	for _, attempt := range [][2]string{{"Onni", "v123"}, {"user", "pat"}, {"postman", "password"}} {
		if code, _ := newClient(t, handler).post("/login", url.Values{"username": {attempt[0]}, "password": {attempt[1]}}); code != http.StatusUnauthorized {
			t.Errorf("logging in as %s/%s should fail with 401, got %d", attempt[0], attempt[1], code)
		}
	}
}

func TestPasswordsAreStoredAsBcryptHashes(t *testing.T) {
	users := newMemoryUsers()
	for name, password := range map[string]string{"user": "password", "postman": "pat"} {
		hash := users.hashes[name]
		if _, err := bcrypt.Cost(hash); err != nil {
			t.Errorf("users.hashes[%q] should be the bcrypt hash of the password of %s: %v", name, name, err)
		} else if bcrypt.CompareHashAndPassword(hash, []byte(password)) != nil {
			t.Errorf("users.hashes[%q] is not the hash of the password %q", name, password)
		}
	}
}

func TestUserSeesMessagesButNoForm(t *testing.T) {
	_, handler := testApp(t)
	code, body := loggedIn(t, handler, "user", "password").get("/messages")
	if code != http.StatusOK || !strings.Contains(body, "Jeff Davis") || !strings.Contains(body, `<span id="username">user</span>`) {
		t.Fatalf("user should see the messages and their own name, got %d", code)
	}
	if strings.Contains(body, "Pow!") || strings.Contains(body, `name="content"`) {
		t.Error("user does not have the POSTER authority and should not see the form")
	}
}

func TestPostmanSeesFormAndCanPost(t *testing.T) {
	_, handler := testApp(t)
	postman := loggedIn(t, handler, "postman", "pat")
	if _, body := postman.get("/messages"); !strings.Contains(body, "Pow!") {
		t.Fatal("postman has the POSTER authority and should see the form")
	}
	postman.post("/messages", url.Values{"content": {"Special delivery"}})
	if _, body := postman.get("/messages"); !strings.Contains(body, "Special delivery") {
		t.Error("postman should be able to post a message")
	}
}

func TestUserCannotPostEvenWithoutTheForm(t *testing.T) {
	db, handler := testApp(t)
	user := loggedIn(t, handler, "user", "password")
	// A request made by hand, without the form: hiding the form is not enough.
	if code, _ := user.post("/messages", url.Values{"content": {"trololo"}}); code != http.StatusForbidden {
		t.Errorf("a POST to /messages by a user without the POSTER authority should be answered with 403, got %d", code)
	}
	var n int
	db.QueryRow("SELECT COUNT(*) FROM message WHERE content = 'trololo'").Scan(&n)
	if n != 0 {
		t.Error("the message of a user without the POSTER authority must not be stored")
	}
}

func TestLogout(t *testing.T) {
	_, handler := testApp(t)
	user := loggedIn(t, handler, "user", "password")
	if code, location := user.post("/logout", url.Values{}); !isRedirect(code) || location != "/login" {
		t.Errorf("POST /logout should redirect to /login, got %d %q", code, location)
	}
	if _, body := user.get("/messages"); strings.Contains(body, "Jeff Davis") {
		t.Error("after logging out, the messages must be hidden")
	}
}
