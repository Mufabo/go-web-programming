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

func testApp(t *testing.T) (*sql.DB, http.Handler) {
	t.Helper()
	db, err := openDatabase(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db, newApplication(db).routes()
}

func stored(t *testing.T, db *sql.DB, name string) bool {
	t.Helper()
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM registration WHERE name = ?", name).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n > 0
}

func TestFormIsShownWithoutErrors(t *testing.T) {
	_, handler := testApp(t)
	if body := page(t, handler, "/registrations"); strings.Contains(body, `class="error"`) || !strings.Contains(body, "Sign up") {
		t.Error("GET /registrations should show the empty form without error messages")
	}
}

func TestValidRegistrationIsSaved(t *testing.T) {
	db, handler := testApp(t)
	submit(t, handler, "/registrations", url.Values{"name": {"Grace Hopper"}, "address": {"Arlington, Virginia"}, "email": {"grace@example.com"}}, "/success")
	if !stored(t, db, "Grace Hopper") {
		t.Error("a valid registration should be saved")
	}
}

func TestInvalidRegistrationShowsFormAgain(t *testing.T) {
	db, handler := testApp(t)
	form := url.Values{"name": {"Al"}, "address": {"Somewhere 1"}, "email": {"al-at-example.com"}}
	response := send(handler, http.MethodPost, "/registrations", form)
	if response.Code != http.StatusUnprocessableEntity {
		t.Errorf("an invalid registration should be answered with 422 Unprocessable Entity and the form, was %d", response.Code)
	}
	body := response.Body.String()
	for _, want := range []string{`id="name-error"`, `id="email-error"`, `value="Al"`, `value="Somewhere 1"`, `value="al-at-example.com"`} {
		if !strings.Contains(body, want) {
			t.Errorf("the form should be shown again with the entered values and the errors; it should contain %q", want)
		}
	}
	if strings.Contains(body, `id="address-error"`) {
		t.Error("the address is valid, so it should have no error message")
	}
	if stored(t, db, "Al") {
		t.Error("an invalid registration must not be saved")
	}
}
