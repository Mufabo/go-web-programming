package main

import (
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

func testApplication(t *testing.T) (*queryLogger, http.Handler) {
	t.Helper()
	sqlDB, err := openDatabase(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	db := &queryLogger{DB: sqlDB} // no logger: the test output stays readable
	return db, newApplication(db).routes()
}

func TestAllPersonsAreShownWithTheirAddresses(t *testing.T) {
	_, handler := testApplication(t)
	body := page(t, handler, "/")
	if n := strings.Count(body, "<li>"); n != 1000 {
		t.Errorf("the page should list 1000 persons, lists %d", n)
	}
	for _, want := range []string{"<li>Drona La Grange: 33531 Portage Point</li>", "<li>Teodoor Lawrey: 06 Dennis Pass</li>"} {
		if !strings.Contains(body, want) {
			t.Errorf("the page should contain %q", want)
		}
	}
}

func TestPageIsBuiltWithOneQuery(t *testing.T) {
	db, handler := testApplication(t)
	before := db.Count()
	page(t, handler, "/")
	if queries := db.Count() - before; queries != 1 {
		t.Errorf("showing the page should take exactly one SQL query, it took %d", queries)
	}
}
