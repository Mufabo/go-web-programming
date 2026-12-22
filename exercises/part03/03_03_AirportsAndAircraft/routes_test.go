package main

import (
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

// send makes a request to handler and returns the recorded response.
// If form is not nil, it is sent as the body of the request, the way a
// browser sends a submitted HTML form.
//
// The handler gets five seconds to answer. A handler that never answers is
// almost always waiting for the one database connection; without the limit,
// go test would sit silent for ten minutes before giving up.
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
	done := make(chan struct{})
	go func() {
		defer close(done)
		handler.ServeHTTP(recorder, request)
	}()
	select {
	case <-done:
		return recorder
	case <-time.After(5 * time.Second):
		fmt.Fprintf(os.Stderr, hungMessage, method, target)
		os.Exit(1)
		return nil
	}
}

const hungMessage = `
FAIL: %s %s did not answer within 5 seconds.
The handler is probably waiting for the database connection, which something
else is still holding. There is only one connection. The two usual causes:
  - a query is run inside a "for rows.Next()" loop: read all the rows and
    close them first, then run the next query;
  - inside a transaction, a statement is run with repo.db instead of tx.
`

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

// setup creates an aircraft and an airport through the application and
// returns their ids.
func setup(t *testing.T, db *sql.DB, handler http.Handler) (aircraftID, airportID int64) {
	t.Helper()
	submit(t, handler, "/aircraft", url.Values{"name": {"HA-L0L"}}, "/aircraft")
	submit(t, handler, "/airports", url.Values{"identifier": {"BAT"}, "name": {"Batman Airport"}}, "/airports")
	if err := db.QueryRow("SELECT id FROM aircraft WHERE name = 'HA-L0L'").Scan(&aircraftID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("SELECT id FROM airport WHERE name = 'Batman Airport'").Scan(&airportID); err != nil {
		t.Fatal(err)
	}
	return aircraftID, airportID
}

func assign(t *testing.T, handler http.Handler, aircraftID, airportID int64) {
	t.Helper()
	target := fmt.Sprintf("/aircraft/%d/airport", aircraftID)
	submit(t, handler, target, url.Values{"airportId": {fmt.Sprint(airportID)}}, "/aircraft")
}

func TestUnassignedAircraftHasAssignForm(t *testing.T) {
	db := testDatabase(t)
	handler := newApplication(db).routes()
	aircraftID, _ := setup(t, db, handler)

	body := page(t, handler, "/aircraft")
	if !strings.Contains(body, fmt.Sprintf(`action="/aircraft/%d/airport"`, aircraftID)) {
		t.Error("an aircraft without a home airport should have a form for assigning one")
	}
}

func TestAssigningAirportIsSavedInDatabase(t *testing.T) {
	db := testDatabase(t)
	handler := newApplication(db).routes()
	aircraftID, airportID := setup(t, db, handler)
	assign(t, handler, aircraftID, airportID)

	var stored sql.NullInt64
	if err := db.QueryRow("SELECT airport_id FROM aircraft WHERE id = ?", aircraftID).Scan(&stored); err != nil {
		t.Fatalf("the aircraft table should have a column airport_id: %v", err)
	}
	if !stored.Valid || stored.Int64 != airportID {
		t.Errorf("aircraft.airport_id should be %d after assigning, was %v", airportID, stored)
	}
}

func TestAircraftPageShowsHomeAirport(t *testing.T) {
	db := testDatabase(t)
	handler := newApplication(db).routes()
	aircraftID, airportID := setup(t, db, handler)
	assign(t, handler, aircraftID, airportID)

	body := page(t, handler, "/aircraft")
	if !strings.Contains(body, `<span class="airport">Batman Airport</span>`) {
		t.Error("the aircraft page should show the home airport of HA-L0L")
	}
	if strings.Contains(body, fmt.Sprintf(`action="/aircraft/%d/airport"`, aircraftID)) {
		t.Error("an aircraft that has a home airport should not show the assign form")
	}
}

func TestAirportPageListsItsAircraft(t *testing.T) {
	db := testDatabase(t)
	handler := newApplication(db).routes()
	aircraftID, airportID := setup(t, db, handler)
	submit(t, handler, "/airports", url.Values{"identifier": {"GTM"}, "name": {"Gotham Airport"}}, "/airports")

	if body := page(t, handler, "/airports"); strings.Contains(body, "<li>HA-L0L</li>") {
		t.Error("an aircraft without a home airport should not be listed under any airport")
	}

	assign(t, handler, aircraftID, airportID)
	body := page(t, handler, "/airports")
	batman := strings.Index(body, "Batman Airport")
	gotham := strings.Index(body, "Gotham Airport")
	aircraft := strings.Index(body, "<li>HA-L0L</li>")
	if aircraft < 0 {
		t.Fatal("the airports page should list HA-L0L under its home airport")
	}
	// Airports are ordered by name: Batman before Gotham.
	if !(batman < aircraft && aircraft < gotham) {
		t.Error("HA-L0L should be listed under Batman Airport, not under Gotham Airport")
	}
}

func TestAircraftReferencesExistingAirport(t *testing.T) {
	db := testDatabase(t)

	// An aircraft at an airport that exists must be accepted. Without this
	// check, the INSERT below would "fail as it should" simply because the
	// column airport_id is missing.
	result, err := db.Exec("INSERT INTO airport (identifier, name) VALUES ('BAT', 'Batman Airport')")
	if err != nil {
		t.Fatal(err)
	}
	airportID, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO aircraft (name, airport_id) VALUES ('HA-L0L', ?)", airportID); err != nil {
		t.Fatalf("the aircraft table should have a column airport_id, and accept an aircraft at an existing airport: %v", err)
	}

	if _, err := db.Exec("INSERT INTO aircraft (name, airport_id) VALUES ('X', 12345)"); err == nil {
		t.Error("aircraft.airport_id should be a foreign key to airport")
	}
}

func TestAssigningWhatDoesNotExistIsRefused(t *testing.T) {
	db := testDatabase(t)
	handler := newApplication(db).routes()
	aircraftID, airportID := setup(t, db, handler)
	submit(t, handler, "/aircraft", url.Values{"name": {"OH-LOL"}}, "/aircraft")
	var otherID int64
	if err := db.QueryRow("SELECT id FROM aircraft WHERE name = 'OH-LOL'").Scan(&otherID); err != nil {
		t.Fatal(err)
	}
	assign(t, handler, aircraftID, airportID) // a valid assignment works

	for _, test := range []struct {
		why      string
		aircraft int64
		airport  string
		want     int
	}{
		{"an aircraft id in the path that matches no aircraft", 12345, fmt.Sprint(airportID), http.StatusNotFound},
		{"an airportId in the form that matches no airport", otherID, "12345", http.StatusBadRequest},
		{"an airportId in the form that is not a number", otherID, "Batman", http.StatusBadRequest},
	} {
		target := fmt.Sprintf("/aircraft/%d/airport", test.aircraft)
		if code := send(handler, http.MethodPost, target, url.Values{"airportId": {test.airport}}).Code; code != test.want {
			t.Errorf("%s should be answered with %d, was %d", test.why, test.want, code)
		}
	}

	var stored sql.NullInt64
	if err := db.QueryRow("SELECT airport_id FROM aircraft WHERE id = ?", otherID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored.Valid {
		t.Errorf("a refused assignment should leave the aircraft without a home airport, but airport_id is %d", stored.Int64)
	}
}
