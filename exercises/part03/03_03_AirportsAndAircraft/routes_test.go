package main

import (
	"database/sql"
	"fmt"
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
