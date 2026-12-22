package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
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

func TestParseCents(t *testing.T) {
	for input, want := range map[string]Cents{"12": 1200, "12.3": 1230, "12.34": 1234, "0.05": 5, " 7 ": 700} {
		if got, err := parseCents(input); err != nil || got != want {
			t.Errorf("parseCents(%q) = %v, %v; want %v", input, got, err, want)
		}
	}
	if got, err := parseCents("1000000000000"); err != nil || got != maxCents {
		t.Errorf("parseCents of the limit = %v, %v; want %v", got, err, maxCents)
	}
	// "92233720368547759" times 100 overflows int64 and comes out negative.
	// strconv.ParseInt accepts a sign, so "1.+5" must not be read as 1.05.
	for _, input := range []string{"", "abc", "1.234", "-5", "1.-5", "1.+5", "+12", ".5", "12.", "1.5x", "1 2", "1000000000000.01", "92233720368547759", "9223372036854775807"} {
		if _, err := parseCents(input); err == nil {
			t.Errorf("parseCents(%q) should fail", input)
		}
	}
	if s := Cents(123456).String(); s != "1234.56" {
		t.Errorf("Cents(123456).String() = %q, want 1234.56", s)
	}
}

func TestBankSystem(t *testing.T) {
	db := testDatabase(t)
	handler := newApplication(db).routes()

	submit(t, handler, "/banks", url.Values{"name": {"Duckburg Savings"}}, "/banks")
	submit(t, handler, "/banks/1/branches", url.Values{"address": {"1313 Webfoot Walk"}}, "/banks/1")
	if body := page(t, handler, "/banks/1"); !strings.Contains(body, "1313 Webfoot Walk") {
		t.Error("the bank page should list its branch")
	}

	submit(t, handler, "/accounts", url.Values{"bankId": {"1"}}, "/accounts")
	submit(t, handler, "/accounts", url.Values{"bankId": {"1"}}, "/accounts")
	submit(t, handler, "/accounts/1/owners/1", url.Values{}, "/accounts/1")
	submit(t, handler, "/accounts/1/owners/2", url.Values{}, "/accounts/1")
	submit(t, handler, "/accounts/1/deposit", url.Values{"amount": {"100.50"}}, "/accounts/1")
	submit(t, handler, "/accounts/1/transfer", url.Values{"toId": {"2"}, "amount": {"40.25"}}, "/accounts/1")

	body := page(t, handler, "/accounts")
	for _, want := range []string{"balance 60.25, owners: 2", "balance 40.25, owners: 0"} {
		if !strings.Contains(body, want) {
			t.Errorf("the account list should contain %q", want)
		}
	}

	// Overdrawing fails and changes nothing.
	if code := send(handler, http.MethodPost, "/accounts/2/transfer", url.Values{"toId": {"1"}, "amount": {"1000"}}).Code; code != http.StatusBadRequest {
		t.Errorf("overdrawing should be answered with 400, was %d", code)
	}
	if body := page(t, handler, "/accounts/2"); !strings.Contains(body, "Balance: 40.25") {
		t.Error("a failed transfer should not change the balance")
	}
}

func TestMissingRowsAreNotServerErrors(t *testing.T) {
	db := testDatabase(t)
	handler := newApplication(db).routes()
	submit(t, handler, "/banks", url.Values{"name": {"Duckburg Savings"}}, "/banks")
	submit(t, handler, "/accounts", url.Values{"bankId": {"1"}}, "/accounts")
	submit(t, handler, "/accounts/1/deposit", url.Values{"amount": {"10"}}, "/accounts/1")

	for _, test := range []struct {
		target string
		form   url.Values
		want   int
	}{
		// An id in the path that matches nothing is 404 Not Found...
		{"/banks/999/branches", url.Values{"address": {"1313 Webfoot Walk"}}, http.StatusNotFound},
		{"/accounts/77/owners/1", url.Values{}, http.StatusNotFound},
		{"/accounts/1/owners/99", url.Values{}, http.StatusNotFound},
		{"/accounts/77/deposit", url.Values{"amount": {"1"}}, http.StatusNotFound},
		{"/accounts/77/transfer", url.Values{"toId": {"1"}, "amount": {"1"}}, http.StatusNotFound},
		// ...and a form that cannot be accepted is 400 Bad Request, also
		// when the id that matches nothing comes from the form.
		{"/accounts/1/transfer", url.Values{"toId": {"77"}, "amount": {"1"}}, http.StatusBadRequest},
		{"/accounts", url.Values{"bankId": {"999"}}, http.StatusBadRequest},
		{"/banks/1/branches", url.Values{"address": {"  "}}, http.StatusBadRequest},
	} {
		if code := send(handler, http.MethodPost, test.target, test.form).Code; code != test.want {
			t.Errorf("POST %s with %v: status should be %d, was %d", test.target, test.form, test.want, code)
		}
	}
	// The transfer to a missing account must have rolled back its withdrawal.
	if body := page(t, handler, "/accounts/1"); !strings.Contains(body, "Balance: 10.00") {
		t.Error("a transfer to an account that does not exist should not change the balance")
	}
}

func TestRepositoryRefusesAmountsThatAreNotPositive(t *testing.T) {
	db := testDatabase(t)
	handler := newApplication(db).routes()
	submit(t, handler, "/banks", url.Values{"name": {"Duckburg Savings"}}, "/banks")
	submit(t, handler, "/accounts", url.Values{"bankId": {"1"}}, "/accounts")
	submit(t, handler, "/accounts", url.Values{"bankId": {"1"}}, "/accounts")
	submit(t, handler, "/accounts/1/deposit", url.Values{"amount": {"10"}}, "/accounts/1")

	// The handlers refuse these amounts already; the repository must not
	// rely on that. A negative transfer would move money backwards.
	accounts := &accountRepository{db: db}
	for _, amount := range []Cents{0, -500} {
		if err := accounts.Transfer(context.Background(), 2, 1, amount); !errors.Is(err, errInvalidAmount) {
			t.Errorf("Transfer of %v: error should be errInvalidAmount, was %v", amount, err)
		}
		if err := accounts.Deposit(context.Background(), 1, amount); !errors.Is(err, errInvalidAmount) {
			t.Errorf("Deposit of %v: error should be errInvalidAmount, was %v", amount, err)
		}
	}
	if body := page(t, handler, "/accounts/1"); !strings.Contains(body, "Balance: 10.00") {
		t.Error("a refused amount should not change the balance")
	}
}

func TestHugePageNumberShowsFirstPage(t *testing.T) {
	db := testDatabase(t)
	handler := newApplication(db).routes()
	submit(t, handler, "/banks", url.Values{"name": {"Duckburg Savings"}}, "/banks")

	// page*banksPerPage would overflow; the application falls back to the
	// first page, which the address calls page 0 and the reader sees as "Page 1".
	body := page(t, handler, "/banks?page=9223372036854775807")
	if !strings.Contains(body, "Page 1") || !strings.Contains(body, "Duckburg Savings") {
		t.Error("a page number that is far too large should show the first page")
	}
	if strings.Contains(body, "page=-") {
		t.Error("the page links must not contain a negative page number")
	}
}

func TestBalanceLimit(t *testing.T) {
	db := testDatabase(t)
	handler := newApplication(db).routes()
	submit(t, handler, "/banks", url.Values{"name": {"Duckburg Savings"}}, "/banks")
	submit(t, handler, "/accounts", url.Values{"bankId": {"1"}}, "/accounts")
	submit(t, handler, "/accounts", url.Values{"bankId": {"1"}}, "/accounts")

	// An amount over the limit is refused before it reaches the database.
	if code := send(handler, http.MethodPost, "/accounts/1/deposit", url.Values{"amount": {"92233720368547759"}}).Code; code != http.StatusBadRequest {
		t.Errorf("an amount that overflows int64 should be answered with 400, was %d", code)
	}

	// Account 1 is filled to the limit; account 2 gets one cent.
	submit(t, handler, "/accounts/1/deposit", url.Values{"amount": {"1000000000000"}}, "/accounts/1")
	submit(t, handler, "/accounts/2/deposit", url.Values{"amount": {"0.01"}}, "/accounts/2")

	if code := send(handler, http.MethodPost, "/accounts/1/deposit", url.Values{"amount": {"0.01"}}).Code; code != http.StatusBadRequest {
		t.Errorf("a deposit past the balance limit should be answered with 400, was %d", code)
	}
	// The transfer's withdrawal succeeds, its deposit fails: both must be undone.
	if code := send(handler, http.MethodPost, "/accounts/2/transfer", url.Values{"toId": {"1"}, "amount": {"0.01"}}).Code; code != http.StatusBadRequest {
		t.Errorf("a transfer past the balance limit should be answered with 400, was %d", code)
	}
	if body := page(t, handler, "/accounts/1"); !strings.Contains(body, "Balance: 1000000000000.00") {
		t.Error("a refused deposit or transfer should not change the full account")
	}
	if body := page(t, handler, "/accounts/2"); !strings.Contains(body, "Balance: 0.01") {
		t.Error("a refused transfer should roll back its withdrawal")
	}
}

func TestOutdatedDatabaseIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "database.db")
	old, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	// The account table as the previous version of the example created it.
	_, err = old.Exec("CREATE TABLE account (id INTEGER PRIMARY KEY, balance INTEGER NOT NULL DEFAULT 0 CHECK (balance >= 0), bank_id INTEGER NOT NULL)")
	old.Close()
	if err != nil {
		t.Fatal(err)
	}
	if db, err := openDatabase(path); err == nil {
		db.Close()
		t.Error("openDatabase should refuse a database whose account table has the old balance check")
	}

	// The refused database must be left as it was: no new tables, no demo rows.
	old, err = sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	var tables int
	if err := old.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type = 'table'").Scan(&tables); err != nil {
		t.Fatal(err)
	}
	if tables != 1 {
		t.Errorf("refusing a database should not change it, but it now has %d tables instead of 1", tables)
	}

	// A database made by this version opens again without complaint.
	current := filepath.Join(t.TempDir(), "database.db")
	for range 2 {
		db, err := openDatabase(current)
		if err != nil {
			t.Fatalf("reopening a current database: %v", err)
		}
		db.Close()
	}
}

func TestLimitsAgree(t *testing.T) {
	if !strings.Contains(balanceCheck, fmt.Sprintf(" %d)", int64(maxCents))) {
		t.Errorf("balanceCheck %q should use maxCents, %d", balanceCheck, int64(maxCents))
	}
}
