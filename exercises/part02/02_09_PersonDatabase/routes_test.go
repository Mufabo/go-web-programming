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

// send makes a request to handler and returns the recorded response.
// If form is not nil, it is sent as the body of the request, the way a
// browser sends a submitted HTML form.
func send(handler http.Handler, method, target string, form url.Values) *httptest.ResponseRecorder {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	request := httptest.NewRequest(method, target, body)
	if form != nil {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

// page fetches target with GET, checks that the status is 200 and returns the body.
func page(t *testing.T, handler http.Handler, target string) string {
	t.Helper()
	response := send(handler, http.MethodGet, target, nil)
	if response.Code != http.StatusOK {
		t.Fatalf("GET %s: status should be 200, was %d", target, response.Code)
	}
	return response.Body.String()
}

// submit posts form to target and checks that the server answers with a
// redirect to redirectTo, as the POST/Redirect/GET pattern requires.
func submit(t *testing.T, handler http.Handler, target string, form url.Values, redirectTo string) {
	t.Helper()
	response := send(handler, http.MethodPost, target, form)
	if response.Code != http.StatusSeeOther && response.Code != http.StatusFound {
		t.Fatalf("POST %s: status should be a redirect (303 See Other), was %d", target, response.Code)
	}
	if location := response.Header().Get("Location"); location != redirectTo {
		t.Fatalf("POST %s: should redirect to %q, redirected to %q", target, redirectTo, location)
	}
}

// testDatabase returns an empty in-memory database that is closed when the test ends.
func testDatabase(t *testing.T) *sql.DB {
	t.Helper()
	db, err := openDatabase(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestPersonsAreSavedAndListed(t *testing.T) {
	db := testDatabase(t)
	handler := newApplication(db).routes()

	names := []string{"Ada Lovelace", "Grace Hopper", "Rob Pike", "Ken Thompson"}
	for i, name := range names {
		submit(t, handler, "/", url.Values{"name": {name}}, "/")

		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM person WHERE name = ?", name).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("the person table should contain one row named %q, found %d", name, count)
		}

		body := page(t, handler, "/")
		for _, earlier := range names[:i+1] {
			if !strings.Contains(body, earlier) {
				t.Fatalf("the page should list %q", earlier)
			}
		}
	}
}

func TestPersonsSurviveRestart(t *testing.T) {
	db := testDatabase(t)
	submit(t, newApplication(db).routes(), "/", url.Values{"name": {"Barbara Liskov"}}, "/")

	// A new application value with the same database: the data must come
	// from the database, not from a slice in memory.
	if body := page(t, newApplication(db).routes(), "/"); !strings.Contains(body, "Barbara Liskov") {
		t.Error("the persons should be read from the database")
	}
}
