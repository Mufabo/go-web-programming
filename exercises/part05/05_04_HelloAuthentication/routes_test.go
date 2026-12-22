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

func login(c *client, username, password string) (int, string) {
	return c.post("/login", url.Values{"username": {username}, "password": {password}, "next": {"/messages"}})
}

func TestMessagesRequireLogin(t *testing.T) {
	_, handler := testApp(t)
	response := newClient(t, handler).do(http.MethodGet, "/messages", nil)
	if strings.Contains(response.Body.String(), "Jeff Davis") {
		t.Fatal("the messages must not be shown without logging in")
	}
	if !isRedirect(response.Code) || !strings.HasPrefix(response.Header().Get("Location"), "/login") {
		t.Errorf("an anonymous visitor should be redirected to the login page, got %d %q", response.Code, response.Header().Get("Location"))
	}
}

func TestLoginPageHasForm(t *testing.T) {
	_, handler := testApp(t)
	code, body := newClient(t, handler).get("/login")
	if code != http.StatusOK || !strings.Contains(body, `name="username"`) || !strings.Contains(body, `name="password"`) {
		t.Error("GET /login should show a form with the fields username and password")
	}
}

func TestWrongPasswordIsRejected(t *testing.T) {
	_, handler := testApp(t)
	for _, attempt := range [][2]string{{"Onni", "v123"}, {"maxwell_smart", "wrong"}, {"maxwell_smart", ""}} {
		visitor := newClient(t, handler)
		if code, _ := login(visitor, attempt[0], attempt[1]); code != http.StatusUnauthorized {
			t.Errorf("a failed login (%s/%s) should be answered with 401 Unauthorized, was %d", attempt[0], attempt[1], code)
		}
		if _, body := visitor.get("/messages"); strings.Contains(body, "Jeff Davis") {
			t.Errorf("after a failed login (%s/%s) the messages must still be hidden", attempt[0], attempt[1])
		}
	}
}

func TestCorrectPasswordLogsIn(t *testing.T) {
	_, handler := testApp(t)
	maxwell := newClient(t, handler)
	maxwell.get("/login")
	before := maxwell.cookies["session_id"]

	code, location := login(maxwell, "maxwell_smart", "kenkapuhelin")
	if !isRedirect(code) || location != "/messages" {
		t.Fatalf("a successful login should redirect to the address in next, /messages; got %d %q", code, location)
	}
	if before != nil && maxwell.cookies["session_id"] != nil && maxwell.cookies["session_id"].Value == before.Value {
		t.Error("the session id should change when the user logs in (call sessions.Renew)")
	}
	if code, body := maxwell.get("/messages"); code != http.StatusOK || !strings.Contains(body, "Jeff Davis") {
		t.Error("after logging in, Maxwell should see the messages")
	}
}

func TestLoginPageRemembersWhereTheVisitorWasGoing(t *testing.T) {
	_, handler := testApp(t)
	visitor := newClient(t, handler)
	location := visitor.do(http.MethodGet, "/messages", nil).Header().Get("Location")
	if !strings.HasPrefix(location, "/login?next=") {
		t.Fatalf("an anonymous visitor to /messages should be redirected to /login?next=..., got %q", location)
	}
	if _, body := visitor.get(location); !strings.Contains(body, `name="next" value="/messages"`) {
		t.Errorf("GET %s should show the login form with /messages in its hidden field next: pass the query parameter next to the page", location)
	}
}

func TestLoginDoesNotRedirectToOtherSites(t *testing.T) {
	_, handler := testApp(t)
	for _, next := range []string{"https://evil.example", "//evil.example", "/\t/evil.example"} {
		form := url.Values{"username": {"maxwell_smart"}, "password": {"kenkapuhelin"}, "next": {next}}
		if code, location := newClient(t, handler).post("/login", form); !isRedirect(code) || location != "/" {
			t.Errorf("a login with next=%q should redirect to the front page, /; got %d %q (use safeNext)", next, code, location)
		}
	}
}

func TestPasswordIsStoredAsBcryptHash(t *testing.T) {
	db, _ := testApp(t)
	app := newApplication(db)
	if _, err := bcrypt.Cost(app.passwordHash); err != nil {
		t.Fatalf("newApplication should store the bcrypt hash of Maxwell's password in app.passwordHash: %v", err)
	}
	if bcrypt.CompareHashAndPassword(app.passwordHash, []byte("kenkapuhelin")) != nil {
		t.Fatal("app.passwordHash should be the hash of the password kenkapuhelin")
	}

	// The login handler must compare with the hash, not with the password
	// written in the code: when the hash changes, so does the password.
	hash, err := bcrypt.GenerateFromPassword([]byte("a new password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	app.passwordHash = hash
	handler := app.routes()
	if code, _ := login(newClient(t, handler), "maxwell_smart", "a new password"); !isRedirect(code) {
		t.Errorf("the login handler should check the password with bcrypt.CompareHashAndPassword and app.passwordHash; a login with the password of a changed hash got status %d", code)
	}
	if code, _ := login(newClient(t, handler), "maxwell_smart", "kenkapuhelin"); code != http.StatusUnauthorized {
		t.Errorf("after the hash has changed, the old password should be answered with 401, got %d", code)
	}
}

func TestAnonymousCannotPost(t *testing.T) {
	db, handler := testApp(t)
	newClient(t, handler).post("/messages", url.Values{"content": {"spam"}})
	var n int
	db.QueryRow("SELECT COUNT(*) FROM message WHERE content = 'spam'").Scan(&n)
	if n != 0 {
		t.Error("an anonymous visitor must not be able to add messages")
	}
}

func TestLogout(t *testing.T) {
	_, handler := testApp(t)
	maxwell := newClient(t, handler)
	login(maxwell, "maxwell_smart", "kenkapuhelin")
	if code, _ := maxwell.post("/logout", url.Values{}); !isRedirect(code) {
		t.Errorf("POST /logout should redirect, was %d", code)
	}
	if _, body := maxwell.get("/messages"); strings.Contains(body, "Jeff Davis") {
		t.Error("after logging out, the messages must be hidden again")
	}
}
