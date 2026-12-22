package main

import (
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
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

func TestPersonsAreOrderedByLastNameAndFirstName(t *testing.T) {
	db, handler := testApplication(t)
	rows, err := db.DB.Query("SELECT first_name || ' ' || last_name FROM person ORDER BY last_name, first_name, id")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var want []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		want = append(want, name)
	}
	rows.Close()

	var got []string
	for _, match := range regexp.MustCompile(`<li>(.*?): `).FindAllStringSubmatch(page(t, handler, "/"), -1) {
		got = append(got, html.UnescapeString(match[1]))
	}
	if len(got) != len(want) {
		t.Fatalf("the page should list %d persons, lists %d", len(want), len(got))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("the persons should be ordered by last name and then first name: number %d on the page is %q, should be %q", i+1, got[i], want[i])
		}
	}
}
