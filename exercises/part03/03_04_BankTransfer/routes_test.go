package main

import (
	"database/sql"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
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

func balances(t *testing.T, db *sql.DB) map[string]int {
	t.Helper()
	rows, err := db.Query("SELECT iban, balance FROM account")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	result := map[string]int{}
	for rows.Next() {
		var iban string
		var balance int
		if err := rows.Scan(&iban, &balance); err != nil {
			t.Fatal(err)
		}
		result[iban] = balance
	}
	return result
}

func transfer(handler http.Handler, from, to string, amount int) int {
	form := url.Values{"from": {from}, "to": {to}, "amount": {strconv.Itoa(amount)}}
	return send(handler, http.MethodPost, "/", form).Code
}

func TestValidTransferMovesMoney(t *testing.T) {
	db := testDatabase(t)
	handler := newApplication(db).routes()
	submit(t, handler, "/", url.Values{"from": {"0000"}, "to": {"0001"}, "amount": {"100"}}, "/")

	b := balances(t, db)
	if b["0000"] != 900 || b["0001"] != 600 {
		t.Errorf("after moving 100 from 0000 to 0001 the balances should be 900 and 600, were %d and %d", b["0000"], b["0001"])
	}
}

func TestInvalidTransfersChangeNothing(t *testing.T) {
	cases := []struct {
		name     string
		from, to string
		amount   int
	}{
		{"more than the balance", "0002", "0000", 100},
		{"to an account that does not exist", "0000", "9999", 100},
		{"from an account that does not exist", "9999", "0000", 100},
		{"a negative amount", "0000", "0001", -50},
		{"zero", "0000", "0001", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := testDatabase(t)
			handler := newApplication(db).routes()
			before := balances(t, db)

			code := transfer(handler, c.from, c.to, c.amount)
			if code != http.StatusBadRequest {
				t.Errorf("a transfer of %s should be answered with 400 Bad Request, was %d", c.name, code)
			}
			if after := balances(t, db); !maps.Equal(before, after) {
				t.Errorf("a transfer of %s should not change any balance: before %v, after %v", c.name, before, after)
			}
		})
	}
}

func TestMoneyIsNeverCreatedOrLost(t *testing.T) {
	db := testDatabase(t)
	handler := newApplication(db).routes()
	for _, tr := range []struct {
		from, to string
		amount   int
	}{{"0000", "0001", 300}, {"0002", "0001", 60}, {"0001", "0002", 800}, {"0001", "9999", 1}, {"0002", "0000", 10}} {
		transfer(handler, tr.from, tr.to, tr.amount)
	}
	total := 0
	for _, balance := range balances(t, db) {
		total += balance
	}
	if total != 1550 {
		t.Errorf("the banks hold 1550 in total; after the transfers they hold %d", total)
	}
}

// A transfer from an account to itself moves nothing. The application may
// refuse it or accept it, but the balance must be what it was. A transfer
// that reads both balances, calculates in Go and writes the results back
// gets this wrong: its second write overwrites the first.
func TestTransferToTheSameAccountChangesNothing(t *testing.T) {
	db := testDatabase(t)
	handler := newApplication(db).routes()
	before := balances(t, db)

	code := transfer(handler, "0000", "0000", 100)
	if code != http.StatusBadRequest && code != http.StatusSeeOther && code != http.StatusFound {
		t.Errorf("a transfer from an account to itself should be refused with 400 or answered with a redirect, was %d", code)
	}
	if after := balances(t, db); !maps.Equal(before, after) {
		t.Errorf("a transfer from an account to itself should not change any balance: before %v, after %v", before, after)
	}
}
