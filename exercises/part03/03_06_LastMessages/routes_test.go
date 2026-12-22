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
	"slices"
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

// insert stores a message with the given time directly in the database.
func insert(t *testing.T, db *sql.DB, id int, content string, created time.Time) {
	t.Helper()
	if _, err := db.Exec("INSERT INTO message (id, content, created_at) VALUES (?, ?, ?)", id, content, created.UTC()); err != nil {
		t.Fatal(err)
	}
}

func day(n int) time.Time {
	return time.Date(2026, time.March, n, 18, 21, 33, 0, time.UTC)
}

func TestOnlyFiveLatestMessagesAreShown(t *testing.T) {
	db := testDatabase(t)
	names := []string{"first", "second", "third", "fourth", "fifth", "sixth"}
	for i, name := range names {
		insert(t, db, i+1, name, day(i+1))
	}

	body := page(t, newApplication(db).routes(), "/messages")
	if strings.Contains(body, "first") {
		t.Error("the oldest of six messages should not be shown")
	}
	for _, name := range names[1:] {
		if !strings.Contains(body, name) {
			t.Errorf("the message %q is among the five latest and should be shown", name)
		}
	}
}

func TestMessagesAreOrderedByTimeNotByID(t *testing.T) {
	db := testDatabase(t)
	oldest := "oldest-" + rand.Text()
	// The ids run backwards: a higher id does not mean a newer message.
	insert(t, db, 13, oldest, day(7))
	insert(t, db, 12, "b-msg", day(8))
	insert(t, db, 11, "c-msg", day(9))
	insert(t, db, 10, "d-msg", day(10))
	insert(t, db, 9, "e-msg", day(11))
	insert(t, db, 8, "f-msg", day(12))

	body := page(t, newApplication(db).routes(), "/messages")
	if strings.Contains(body, oldest) {
		t.Error("the oldest message should not be shown, even though it has the highest id")
	}
	positions := []int{}
	for _, name := range []string{"f-msg", "e-msg", "d-msg", "c-msg", "b-msg"} {
		positions = append(positions, strings.Index(body, name))
	}
	if !slices.IsSorted(positions) || positions[0] < 0 {
		t.Error("the messages should be shown newest first")
	}
}

func TestNewMessagesAppear(t *testing.T) {
	db := testDatabase(t)
	handler := newApplication(db).routes()
	for i := range 3 {
		insert(t, db, i+1, "old-"+strconv.Itoa(i), day(i+1))
	}
	submit(t, handler, "/messages", url.Values{"content": {"brand new"}}, "/messages")
	if body := page(t, handler, "/messages"); !strings.Contains(body, "brand new") {
		t.Error("a message that was just sent is the newest and should be shown")
	}
}
