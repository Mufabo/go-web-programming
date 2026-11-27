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

func loggedIn(t *testing.T, handler http.Handler, username string) *client {
	t.Helper()
	c := newClient(t, handler)
	if code, _ := c.post("/login", url.Values{"username": {username}, "password": {username}}); !isRedirect(code) {
		t.Fatalf("logging in as %s failed with status %d", username, code)
	}
	return c
}

func reserve(c *client, start, end string) int {
	code, _ := c.post("/reservations", url.Values{"start": {start}, "end": {end}})
	return code
}

func count(t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM reservation").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestEveryoneSeesReservations(t *testing.T) {
	db, handler := testApp(t)
	code, body := newClient(t, handler).get("/reservations")
	if code != http.StatusOK || strings.Contains(body, "2016-01-01") {
		t.Fatalf("GET /reservations should show an empty list to anyone, got %d", code)
	}
	if _, err := db.Exec("INSERT INTO reservation (username, start_date, end_date) VALUES ('user1', '2016-01-01', '2016-02-01')"); err != nil {
		t.Fatal(err)
	}
	if _, body := newClient(t, handler).get("/reservations"); !strings.Contains(body, "2016-01-01 to 2016-02-01 by user1") {
		t.Error("the list should show the reservation: 2016-01-01 to 2016-02-01 by user1")
	}
}

func TestAnonymousCannotReserve(t *testing.T) {
	db, handler := testApp(t)
	response := newClient(t, handler).do(http.MethodPost, "/reservations", url.Values{"start": {"2016-03-01"}, "end": {"2016-03-03"}})
	if !isRedirect(response.Code) || !strings.HasPrefix(response.Header().Get("Location"), "/login") {
		t.Errorf("an anonymous reservation should be redirected to the login page, got %d %q", response.Code, response.Header().Get("Location"))
	}
	if count(t, db) != 0 {
		t.Error("an anonymous visitor must not be able to add reservations")
	}
}

func TestLoggedInUserCanReserve(t *testing.T) {
	db, handler := testApp(t)
	user := loggedIn(t, handler, "user1")
	if code := reserve(user, "2016-03-01", "2016-03-03"); !isRedirect(code) {
		t.Fatalf("a reservation should be answered with a redirect, was %d", code)
	}
	if count(t, db) != 1 {
		t.Fatal("the reservation should be stored")
	}
	if _, body := user.get("/reservations"); !strings.Contains(body, "2016-03-01 to 2016-03-03 by user1") {
		t.Error("the new reservation should be listed with the name of the user who made it")
	}
	for _, period := range [][2]string{{"2016-03-04", "2016-03-06"}, {"2016-03-07", "2016-03-07"}} {
		if code := reserve(user, period[0], period[1]); !isRedirect(code) {
			t.Errorf("the reservation %v does not overlap, and should be accepted; got %d", period, code)
		}
	}
	if count(t, db) != 3 {
		t.Errorf("three reservations should be stored, found %d", count(t, db))
	}
}

func TestOverlappingReservationsAreRejected(t *testing.T) {
	db, handler := testApp(t)
	reserve(loggedIn(t, handler, "user1"), "2016-03-02", "2016-03-05")
	other := loggedIn(t, handler, "user2")
	periods := [][2]string{
		{"2016-03-01", "2016-03-06"}, // covers the whole reservation
		{"2016-03-01", "2016-03-03"}, // overlaps the start
		{"2016-03-04", "2016-03-07"}, // overlaps the end
		{"2016-03-03", "2016-03-04"}, // inside it
		{"2016-03-05", "2016-03-05"}, // shares the last day
	}
	for _, period := range periods {
		if code := reserve(other, period[0], period[1]); code != http.StatusConflict {
			t.Errorf("the reservation %v overlaps 2016-03-02 to 2016-03-05 and should be answered with 409 Conflict, got %d", period, code)
		}
	}
	if count(t, db) != 1 {
		t.Errorf("only the first reservation should be stored, found %d", count(t, db))
	}
}

func TestInvalidDatesAreRejected(t *testing.T) {
	db, handler := testApp(t)
	user := loggedIn(t, handler, "user1")
	for _, period := range [][2]string{{"2016-03-05", "2016-03-01"}, {"tomorrow", "2016-03-01"}, {"2016-03-01", ""}} {
		if code := reserve(user, period[0], period[1]); code != http.StatusBadRequest {
			t.Errorf("the reservation %v should be answered with 400 Bad Request, got %d", period, code)
		}
	}
	if count(t, db) != 0 {
		t.Error("invalid reservations should not be stored")
	}
}
