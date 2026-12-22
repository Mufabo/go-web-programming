package main

import (
	"crypto/rand"
	"database/sql"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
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

// linkTo finds the address of the link whose text is name on the list page.
func linkTo(t *testing.T, handler http.Handler, name string) string {
	t.Helper()
	body := page(t, handler, "/")
	match := regexp.MustCompile(`<a href="(/\d+)">` + regexp.QuoteMeta(name) + `</a>`).FindStringSubmatch(body)
	if match == nil {
		t.Fatalf("the list page should contain a link to the task %q", name)
	}
	return match[1]
}

func addTasks(t *testing.T, handler http.Handler, count int) []string {
	t.Helper()
	var names []string
	for range count {
		name := "Task: " + rand.Text()
		submit(t, handler, "/", url.Values{"name": {name}}, "/")
		names = append(names, name)
	}
	return names
}

func TestTasksAreSavedAndListed(t *testing.T) {
	db := testDatabase(t)
	handler := newApplication(db).routes()
	names := addTasks(t, handler, 5)

	body := page(t, handler, "/")
	for _, name := range names {
		if !strings.Contains(body, name) {
			t.Errorf("the list should show the task %q", name)
		}
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM todo").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 5 {
		t.Errorf("the todo table should have 5 rows, has %d", count)
	}
}

func TestEachTaskHasItsOwnPage(t *testing.T) {
	handler := newApplication(testDatabase(t)).routes()
	names := addTasks(t, handler, 4)

	for _, name := range names {
		body := page(t, handler, linkTo(t, handler, name))
		if !strings.Contains(body, name) {
			t.Errorf("the page of the task should show its name %q", name)
		}
		for _, other := range names {
			if other != name && strings.Contains(body, other) {
				t.Errorf("the page of %q should not show %q", name, other)
			}
		}
	}
}

func TestViewingATaskIncreasesItsCounter(t *testing.T) {
	db := testDatabase(t)
	handler := newApplication(db).routes()
	names := addTasks(t, handler, 2)
	link := linkTo(t, handler, names[0])

	for want := 1; want <= 3; want++ {
		body := page(t, handler, link)
		if text := "checked a total of " + strconv.Itoa(want) + " times"; !strings.Contains(body, text) {
			t.Fatalf("view number %d of the task page should say %q", want, text)
		}
	}

	var checked int
	if err := db.QueryRow("SELECT checked FROM todo WHERE name = ?", names[0]).Scan(&checked); err != nil {
		t.Fatal(err)
	}
	if checked != 3 {
		t.Errorf("after three views, the column checked of the task should be 3 in the database, but it is %d: save the new value with an UPDATE", checked)
	}
	if err := db.QueryRow("SELECT checked FROM todo WHERE name = ?", names[1]).Scan(&checked); err != nil {
		t.Fatal(err)
	}
	if checked != 0 {
		t.Errorf("viewing one task should not change the counter of another, but it is %d", checked)
	}
}

func TestUnknownTaskIsNotFound(t *testing.T) {
	handler := newApplication(testDatabase(t)).routes()
	for _, target := range []string{"/12345", "/not-a-number"} {
		if code := send(handler, http.MethodGet, target, nil).Code; code != http.StatusNotFound {
			t.Errorf("GET %s: status should be 404, was %d", target, code)
		}
	}
}
