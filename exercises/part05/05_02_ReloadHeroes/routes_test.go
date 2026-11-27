package main

import (
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

// client is a test client that remembers cookies between requests, like a
// browser does. Each client is a different "user" with a session of its own.
type client struct {
	t       *testing.T
	handler http.Handler
	cookies map[string]*http.Cookie
}

func newClient(t *testing.T, handler http.Handler) *client {
	return &client{t: t, handler: handler, cookies: map[string]*http.Cookie{}}
}

// do sends a request with the client's cookies and stores the cookies the
// server sets. If form is not nil, it is sent as a submitted HTML form.
func (c *client) do(method, target string, form url.Values) *httptest.ResponseRecorder {
	c.t.Helper()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	request := httptest.NewRequest(method, target, body)
	if form != nil {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for _, cookie := range c.cookies {
		request.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	c.handler.ServeHTTP(recorder, request)
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.MaxAge < 0 {
			delete(c.cookies, cookie.Name)
		} else {
			c.cookies[cookie.Name] = cookie
		}
	}
	return recorder
}

// get fetches target and returns the status code and the body.
func (c *client) get(target string) (int, string) {
	c.t.Helper()
	response := c.do(http.MethodGet, target, nil)
	return response.Code, response.Body.String()
}

// post sends form to target and returns the status code and the Location
// header of the response.
func (c *client) post(target string, form url.Values) (int, string) {
	c.t.Helper()
	response := c.do(http.MethodPost, target, form)
	return response.Code, response.Header().Get("Location")
}

func isRedirect(code int) bool {
	return code == http.StatusSeeOther || code == http.StatusFound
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

// status reads the name and the number of reloads from the page.
func status(t *testing.T, c *client) (string, int) {
	t.Helper()
	code, body := c.get("/")
	if code != http.StatusOK {
		t.Fatalf("GET /: status should be 200, was %d", code)
	}
	name := regexp.MustCompile(`<span id="name">([^<]*)</span>`).FindStringSubmatch(body)
	reloads := regexp.MustCompile(`<span id="reloads">(\d+)</span>`).FindStringSubmatch(body)
	if name == nil || reloads == nil || name[1] == "" {
		t.Fatalf("the page should show the name and the reloads of the visitor:\n%s", body)
	}
	var n int
	fmt.Sscan(reloads[1], &n)
	return name[1], n
}

func TestReloadsIncrease(t *testing.T) {
	db, handler := testApp(t)
	visitor := newClient(t, handler)

	name, reloads := status(t, visitor)
	if reloads != 1 {
		t.Fatalf("the first visit should show 1 reload, showed %d", reloads)
	}
	name2, reloads := status(t, visitor)
	if name2 != name || reloads != 2 {
		t.Fatalf("the second visit should show the same name %q with 2 reloads, showed %q with %d", name, name2, reloads)
	}

	var stored int
	if err := db.QueryRow("SELECT reloads FROM reload_status WHERE name = ?", name).Scan(&stored); err != nil || stored != 2 {
		t.Errorf("the database should store 2 reloads for %q, stores %d (%v)", name, stored, err)
	}
}

func TestReloadsComeFromDatabase(t *testing.T) {
	db, handler := testApp(t)
	visitor := newClient(t, handler)
	name, _ := status(t, visitor)

	if _, err := db.Exec("UPDATE reload_status SET reloads = 41 WHERE name = ?", name); err != nil {
		t.Fatal(err)
	}
	if _, reloads := status(t, visitor); reloads != 42 {
		t.Errorf("after the database says 41, the next visit should show 42, showed %d", reloads)
	}
}

func TestEveryVisitorGetsOwnName(t *testing.T) {
	_, handler := testApp(t)
	first, _ := status(t, newClient(t, handler))
	second, _ := status(t, newClient(t, handler))
	if first == second {
		t.Error("two different visitors should get different names")
	}
}

func TestScoreboardShowsTopFive(t *testing.T) {
	db, handler := testApp(t)
	for i, reloads := range []int{5, 50, 7, 30, 1, 90, 12} {
		if _, err := db.Exec("INSERT INTO reload_status (name, reloads) VALUES (?, ?)", fmt.Sprintf("hero%d", i), reloads); err != nil {
			t.Fatal(err)
		}
	}
	_, body := newClient(t, handler).get("/")
	items := regexp.MustCompile(`<li>(\w+), (\d+) reloads</li>`).FindAllStringSubmatch(body, -1)
	var got []string
	for _, item := range items {
		got = append(got, item[2])
	}
	if want := []string{"90", "50", "30", "12", "7"}; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("the scoreboard should show the five largest reload counts in order %v, showed %v", want, got)
	}
}
