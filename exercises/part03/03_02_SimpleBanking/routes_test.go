package main

import (
	"crypto/rand"
	"database/sql"
	"fmt"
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

func rowShown(body, client, iban string) bool {
	pattern := `<tr>\s*<td>` + regexp.QuoteMeta(client) + `</td>\s*<td>` + regexp.QuoteMeta(iban) + `</td>`
	return regexp.MustCompile(pattern).MatchString(body)
}

func TestAccountsAreShownWithTheirClients(t *testing.T) {
	handler := newApplication(testDatabase(t)).routes()
	type pair struct{ client, iban string }
	var pairs []pair
	for range 5 {
		p := pair{client: "Client " + rand.Text()[:6], iban: "FI" + rand.Text()[:10]}
		submit(t, handler, "/", url.Values{"name": {p.client}, "iban": {p.iban}}, "/")
		pairs = append(pairs, p)
	}

	body := page(t, handler, "/")
	for _, p := range pairs {
		if !rowShown(body, p.client, p.iban) {
			t.Errorf("the table should have a row with the client %q and the account %q", p.client, p.iban)
		}
	}
}

func TestClientCanHaveManyAccounts(t *testing.T) {
	db := testDatabase(t)
	handler := newApplication(db).routes()
	for _, iban := range []string{"FI01", "FI02", "FI03"} {
		submit(t, handler, "/", url.Values{"name": {"Scrooge"}, "iban": {iban}}, "/")
	}

	var clients int
	if err := db.QueryRow("SELECT COUNT(*) FROM client").Scan(&clients); err != nil {
		t.Fatal(err)
	}
	if clients != 1 {
		t.Errorf("a client with the same name should be stored only once, found %d clients", clients)
	}

	var owned int
	err := db.QueryRow("SELECT COUNT(*) FROM account JOIN client ON account.client_id = client.id WHERE client.name = 'Scrooge'").Scan(&owned)
	if err != nil {
		t.Fatalf("the account table should have a column client_id that refers to client.id: %v", err)
	}
	if owned != 3 {
		t.Errorf("Scrooge should own 3 accounts in the database, owns %d", owned)
	}

	body := page(t, handler, "/")
	for _, iban := range []string{"FI01", "FI02", "FI03"} {
		if !rowShown(body, "Scrooge", iban) {
			t.Errorf("the table should show the account %q of Scrooge", iban)
		}
	}
}

func TestAccountReferencesExistingClient(t *testing.T) {
	db := testDatabase(t)
	newApplication(db) // the tables exist after openDatabase

	// An account of a client that exists must be accepted. Without this
	// check, the INSERT below would "fail as it should" simply because the
	// column client_id is missing.
	result, err := db.Exec("INSERT INTO client (name) VALUES ('Scrooge')")
	if err != nil {
		t.Fatal(err)
	}
	clientID, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO account (iban, balance, client_id) VALUES ('FI98', 0, ?)", clientID); err != nil {
		t.Fatalf("the account table should have a column client_id, and accept an account of an existing client: %v", err)
	}

	if _, err := db.Exec("INSERT INTO account (iban, balance, client_id) VALUES ('FI99', 0, 12345)"); err == nil {
		t.Error("account.client_id should be a foreign key to client: an account for a client that does not exist should be rejected")
	}
}
